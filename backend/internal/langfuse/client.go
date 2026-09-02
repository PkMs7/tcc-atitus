package langfuse

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/patrickmarques/go-chat-connect-models-ai/internal/config"
	"github.com/patrickmarques/go-chat-connect-models-ai/internal/providers"
)

type Client struct {
	cfg    config.LangfuseConfig
	http   *http.Client
	ready  bool
}

func New(cfg config.LangfuseConfig, ready bool) *Client {
	return &Client{
		cfg:   cfg,
		http:  &http.Client{Timeout: 15 * time.Second},
		ready: ready,
	}
}

func (c *Client) Enabled() bool { return c.ready }

func (c *Client) TraceChat(provider, sessionID string, req providers.ChatRequest, result providers.ChatResult) string {
	if !c.ready {
		return ""
	}
	traceID := newID()
	genID := newID()
	now := time.Now().UTC().Format(time.RFC3339Nano)
	start := result.Started.UTC().Format(time.RFC3339Nano)
	end := result.Ended.UTC().Format(time.RFC3339Nano)

	batch := map[string]any{
		"batch": []map[string]any{
			{
				"id":        newID(),
				"type":      "trace-create",
				"timestamp": now,
				"body": map[string]any{
					"id":        traceID,
					"name":      c.cfg.TraceName,
					"sessionId": sessionID,
					"input":     req.Messages,
					"output":    result.Content,
					"metadata": map[string]any{
						"provider": provider,
						"model":    result.Model,
					},
				},
			},
			{
				"id":        newID(),
				"type":      "generation-create",
				"timestamp": now,
				"body": map[string]any{
					"id":        genID,
					"traceId":   traceID,
					"name":      provider + "-generation",
					"model":     result.Model,
					"input":     req.Messages,
					"output":    result.Content,
					"startTime": start,
					"endTime":   end,
					"usage": map[string]any{
						"input":  result.Usage.PromptTokens,
						"output": result.Usage.CompletionTokens,
						"total":  result.Usage.TotalTokens,
					},
					"metadata": map[string]any{
						"provider":   provider,
						"latencyMs":  result.Ended.Sub(result.Started).Milliseconds(),
						"sessionId":  sessionID,
					},
				},
			},
		},
	}

	raw, err := json.Marshal(batch)
	if err != nil {
		fmt.Println("langfuse: marshal:", err)
		return traceID
	}
	httpReq, err := http.NewRequest(http.MethodPost, c.cfg.Host+"/api/public/ingestion", bytes.NewReader(raw))
	if err != nil {
		fmt.Println("langfuse: request:", err)
		return traceID
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.SetBasicAuth(c.cfg.PublicKey, c.cfg.SecretKey)
	resp, err := c.http.Do(httpReq)
	if err != nil {
		fmt.Println("langfuse: send:", err)
		return traceID
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		fmt.Println("langfuse: status", resp.StatusCode)
	}
	return traceID
}

func newID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

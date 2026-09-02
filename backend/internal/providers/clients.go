package providers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/patrickmarques/go-chat-connect-models-ai/internal/config"
)

type OpenAI struct {
	cfg    config.ProviderConfig
	client *http.Client
}

func NewOpenAI(cfg config.ProviderConfig) *OpenAI {
	return &OpenAI{cfg: cfg, client: &http.Client{Timeout: 120 * time.Second}}
}

func (o *OpenAI) Name() string { return "openai" }

func (o *OpenAI) Chat(req ChatRequest) (ChatResult, error) {
	model := firstNonEmpty(req.Model, o.cfg.Model)
	payload := map[string]any{
		"model":    model,
		"messages": req.Messages,
	}
	started := time.Now()
	body, err := postJSON(o.client, o.cfg.BaseURL+"/chat/completions", payload, map[string]string{
		"Authorization": "Bearer " + o.cfg.APIKey,
	})
	ended := time.Now()
	if err != nil {
		return ChatResult{}, err
	}

	var parsed struct {
		Model   string `json:"model"`
		Choices []struct {
			Message Message `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
			TotalTokens      int `json:"total_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return ChatResult{}, fmt.Errorf("openai: parse response: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return ChatResult{}, fmt.Errorf("openai: empty choices")
	}
	return ChatResult{
		Content: parsed.Choices[0].Message.Content,
		Model:   firstNonEmpty(parsed.Model, model),
		Usage: Usage{
			PromptTokens:     parsed.Usage.PromptTokens,
			CompletionTokens: parsed.Usage.CompletionTokens,
			TotalTokens:      parsed.Usage.TotalTokens,
		},
		Started: started,
		Ended:   ended,
	}, nil
}

type Gemini struct {
	cfg    config.ProviderConfig
	client *http.Client
}

func NewGemini(cfg config.ProviderConfig) *Gemini {
	return &Gemini{cfg: cfg, client: &http.Client{Timeout: 120 * time.Second}}
}

func (g *Gemini) Name() string { return "gemini" }

func (g *Gemini) Chat(req ChatRequest) (ChatResult, error) {
	model := firstNonEmpty(req.Model, g.cfg.Model)
	contents := make([]map[string]any, 0, len(req.Messages))
	var system string
	for _, m := range req.Messages {
		switch strings.ToLower(m.Role) {
		case "system":
			if system != "" {
				system += "\n"
			}
			system += m.Content
		case "assistant":
			contents = append(contents, map[string]any{
				"role":  "model",
				"parts": []map[string]string{{"text": m.Content}},
			})
		default:
			contents = append(contents, map[string]any{
				"role":  "user",
				"parts": []map[string]string{{"text": m.Content}},
			})
		}
	}
	payload := map[string]any{"contents": contents}
	if system != "" {
		payload["systemInstruction"] = map[string]any{
			"parts": []map[string]string{{"text": system}},
		}
	}

	url := fmt.Sprintf("%s/models/%s:generateContent?key=%s", g.cfg.BaseURL, model, g.cfg.APIKey)
	started := time.Now()
	body, err := postJSON(g.client, url, payload, nil)
	ended := time.Now()
	if err != nil {
		return ChatResult{}, err
	}

	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
		UsageMetadata struct {
			PromptTokenCount     int `json:"promptTokenCount"`
			CandidatesTokenCount int `json:"candidatesTokenCount"`
			TotalTokenCount      int `json:"totalTokenCount"`
		} `json:"usageMetadata"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return ChatResult{}, fmt.Errorf("gemini: parse response: %w", err)
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return ChatResult{}, fmt.Errorf("gemini: empty candidates")
	}
	var text strings.Builder
	for _, p := range parsed.Candidates[0].Content.Parts {
		text.WriteString(p.Text)
	}
	return ChatResult{
		Content: text.String(),
		Model:   model,
		Usage: Usage{
			PromptTokens:     parsed.UsageMetadata.PromptTokenCount,
			CompletionTokens: parsed.UsageMetadata.CandidatesTokenCount,
			TotalTokens:      parsed.UsageMetadata.TotalTokenCount,
		},
		Started: started,
		Ended:   ended,
	}, nil
}

type Anthropic struct {
	cfg    config.AnthropicConfig
	client *http.Client
}

func NewAnthropic(cfg config.AnthropicConfig) *Anthropic {
	return &Anthropic{cfg: cfg, client: &http.Client{Timeout: 120 * time.Second}}
}

func (a *Anthropic) Name() string { return "anthropic" }

func (a *Anthropic) Chat(req ChatRequest) (ChatResult, error) {
	model := firstNonEmpty(req.Model, a.cfg.Model)
	var system string
	msgs := make([]map[string]string, 0, len(req.Messages))
	for _, m := range req.Messages {
		role := strings.ToLower(m.Role)
		if role == "system" {
			if system != "" {
				system += "\n"
			}
			system += m.Content
			continue
		}
		if role != "assistant" {
			role = "user"
		}
		msgs = append(msgs, map[string]string{"role": role, "content": m.Content})
	}
	payload := map[string]any{
		"model":      model,
		"max_tokens": 2048,
		"messages":   msgs,
	}
	if system != "" {
		payload["system"] = system
	}

	headers := map[string]string{
		"anthropic-version": a.cfg.APIVersion,
	}
	if token := strings.TrimSpace(a.cfg.ClaudeCodeOAuthToken); token != "" && strings.TrimSpace(a.cfg.APIKey) == "" {
		headers["Authorization"] = "Bearer " + token
	} else {
		headers["x-api-key"] = a.cfg.APIKey
	}

	started := time.Now()
	body, err := postJSON(a.client, a.cfg.BaseURL+"/v1/messages", payload, headers)
	ended := time.Now()
	if err != nil {
		return ChatResult{}, err
	}

	var parsed struct {
		Model   string `json:"model"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return ChatResult{}, fmt.Errorf("anthropic: parse response: %w", err)
	}
	var text strings.Builder
	for _, c := range parsed.Content {
		if c.Type == "text" || c.Text != "" {
			text.WriteString(c.Text)
		}
	}
	if text.Len() == 0 {
		return ChatResult{}, fmt.Errorf("anthropic: empty content")
	}
	return ChatResult{
		Content: text.String(),
		Model:   firstNonEmpty(parsed.Model, model),
		Usage: Usage{
			PromptTokens:     parsed.Usage.InputTokens,
			CompletionTokens: parsed.Usage.OutputTokens,
			TotalTokens:      parsed.Usage.InputTokens + parsed.Usage.OutputTokens,
		},
		Started: started,
		Ended:   ended,
	}, nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func postJSON(client *http.Client, url string, payload any, headers map[string]string) ([]byte, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(body))
		if len(msg) > 800 {
			msg = msg[:800] + "..."
		}
		return nil, fmt.Errorf("http %d: %s", resp.StatusCode, msg)
	}
	return body, nil
}

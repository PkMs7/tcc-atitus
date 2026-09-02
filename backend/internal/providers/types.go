package providers

import "time"

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Provider  string    `json:"provider"`
	Model     string    `json:"model,omitempty"`
	SessionID string    `json:"sessionId,omitempty"`
	Messages  []Message `json:"messages"`
}

type Usage struct {
	PromptTokens     int `json:"promptTokens"`
	CompletionTokens int `json:"completionTokens"`
	TotalTokens      int `json:"totalTokens"`
}

type ChatResponse struct {
	Provider  string `json:"provider"`
	Model     string `json:"model"`
	Content   string `json:"content"`
	Usage     Usage  `json:"usage"`
	LatencyMS int64  `json:"latencyMs"`
	TraceID   string `json:"traceId,omitempty"`
}

type ChatResult struct {
	Content string
	Model   string
	Usage   Usage
	Started time.Time
	Ended   time.Time
}

type ChatClient interface {
	Name() string
	Chat(req ChatRequest) (ChatResult, error)
}

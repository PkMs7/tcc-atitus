package server

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/patrickmarques/go-chat-connect-models-ai/internal/config"
	"github.com/patrickmarques/go-chat-connect-models-ai/internal/langfuse"
	"github.com/patrickmarques/go-chat-connect-models-ai/internal/providers"
)

type Server struct {
	cfg       config.Config
	langfuse  *langfuse.Client
	openai    *providers.OpenAI
	gemini    *providers.Gemini
	anthropic *providers.Anthropic
}

func New(cfg config.Config) *Server {
	return &Server{
		cfg:       cfg,
		langfuse:  langfuse.New(cfg.Langfuse, cfg.LangfuseReady()),
		openai:    providers.NewOpenAI(cfg.OpenAI),
		gemini:    providers.NewGemini(cfg.Gemini),
		anthropic: providers.NewAnthropic(cfg.Anthropic),
	}
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.langfuse.Shutdown(ctx)
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/providers", s.handleProviders)
	mux.HandleFunc("/api/chat", s.handleChat)
	mux.Handle("/", http.FileServer(http.Dir(s.cfg.FrontendDir)))
	return withCORS(mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"langfuse": s.cfg.LangfuseReady(),
		"providers": map[string]bool{
			"openai":     s.cfg.OpenAIReady(),
			"gemini":     s.cfg.GeminiReady(),
			"anthropic":  s.cfg.AnthropicReady(),
		},
	})
}

func (s *Server) handleProviders(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"default": s.cfg.DefaultProvider,
		"items": []map[string]any{
			{"id": "openai", "label": "ChatGPT / OpenAI", "configured": s.cfg.OpenAIReady(), "model": s.cfg.OpenAI.Model},
			{"id": "gemini", "label": "Gemini", "configured": s.cfg.GeminiReady(), "model": s.cfg.Gemini.Model},
			{"id": "anthropic", "label": "Claude / Claude Code", "configured": s.cfg.AnthropicReady(), "model": s.cfg.Anthropic.Model},
		},
	})
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req providers.ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if len(req.Messages) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "messages is required"})
		return
	}
	provider := strings.ToLower(strings.TrimSpace(req.Provider))
	if provider == "" {
		provider = s.cfg.DefaultProvider
	}

	client, err := s.clientFor(provider)
	if err != "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err})
		return
	}

	result, chatErr := client.Chat(req)
	if chatErr != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": chatErr.Error()})
		return
	}
	if result.Ended.IsZero() {
		result.Ended = time.Now()
	}
	traceID := s.langfuse.TraceChat(provider, req.SessionID, req, result)
	writeJSON(w, http.StatusOK, providers.ChatResponse{
		Provider:  provider,
		Model:     result.Model,
		Content:   result.Content,
		Usage:     result.Usage,
		LatencyMS: result.Ended.Sub(result.Started).Milliseconds(),
		TraceID:   traceID,
	})
}

func (s *Server) clientFor(provider string) (providers.ChatClient, string) {
	switch provider {
	case "openai", "chatgpt":
		if !s.cfg.OpenAIReady() {
			return nil, "OPENAI_API_KEY is not set"
		}
		return s.openai, ""
	case "gemini", "google":
		if !s.cfg.GeminiReady() {
			return nil, "GEMINI_API_KEY is not set"
		}
		return s.gemini, ""
	case "anthropic", "claude", "claude-code":
		if !s.cfg.AnthropicReady() {
			return nil, "ANTHROPIC_API_KEY or CLAUDE_CODE_OAUTH_TOKEN is not set"
		}
		return s.anthropic, ""
	default:
		return nil, "unknown provider: " + provider
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

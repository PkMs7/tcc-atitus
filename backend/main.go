package main

import (
	"log"
	"net/http"

	"github.com/patrickmarques/go-chat-connect-models-ai/internal/config"
	"github.com/patrickmarques/go-chat-connect-models-ai/internal/server"
)

func main() {
	cfg := config.Load()
	srv := server.New(cfg)
	addr := ":" + cfg.Port
	log.Printf("chat listening on http://localhost%s", addr)
	log.Printf("frontend: %s", cfg.FrontendDir)
	log.Printf("providers openai=%v gemini=%v anthropic=%v langfuse=%v",
		cfg.OpenAIReady(), cfg.GeminiReady(), cfg.AnthropicReady(), cfg.LangfuseReady())
	if err := http.ListenAndServe(addr, srv.Routes()); err != nil {
		log.Fatal(err)
	}
}

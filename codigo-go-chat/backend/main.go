package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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
	
	httpServer := &http.Server{
		Addr:    addr,
		Handler: srv.Routes(),
	}

	// Channel to handle shutdown signals
	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGINT, syscall.SIGTERM)

	// Start server in a goroutine
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	// Wait for interrupt signal
	<-done

	// Create context with timeout for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	log.Println("Shutting down server...")
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Error during server shutdown: %v", err)
	}

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("Error during HTTP server shutdown: %v", err)
	}

	log.Println("Server stopped")
}

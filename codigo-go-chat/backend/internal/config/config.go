package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	DefaultProvider  string
	FrontendDir      string
	OpenAI           ProviderConfig
	Gemini           ProviderConfig
	Anthropic        AnthropicConfig
	Langfuse         LangfuseConfig
}

type ProviderConfig struct {
	APIKey  string
	BaseURL string
	Model   string
}

type AnthropicConfig struct {
	ProviderConfig
	APIVersion           string
	ClaudeCodeOAuthToken string
}

type LangfuseConfig struct {
	Enabled      bool
	PublicKey    string
	SecretKey    string
	Host         string
	OTLPEndpoint string
	TraceName    string
	Debug        string
}

func Load() Config {
	loadDotEnv()

	return Config{
		Port:            env("PORT", "8080"),
		DefaultProvider: strings.ToLower(env("DEFAULT_PROVIDER", "openai")),
		FrontendDir:     resolveFrontendDir(),
		OpenAI: ProviderConfig{
			APIKey:  env("OPENAI_API_KEY", ""),
			BaseURL: strings.TrimRight(env("OPENAI_BASE_URL", "https://api.openai.com/v1"), "/"),
			Model:   env("OPENAI_MODEL", "gpt-4o-mini"),
		},
		Gemini: ProviderConfig{
			APIKey:  env("GEMINI_API_KEY", ""),
			BaseURL: strings.TrimRight(env("GEMINI_BASE_URL", "https://generativelanguage.googleapis.com/v1beta"), "/"),
			Model:   env("GEMINI_MODEL", "gemini-2.0-flash"),
		},
		Anthropic: AnthropicConfig{
			ProviderConfig: ProviderConfig{
				APIKey:  env("ANTHROPIC_API_KEY", ""),
				BaseURL: strings.TrimRight(env("ANTHROPIC_BASE_URL", "https://api.anthropic.com"), "/"),
				Model:   env("ANTHROPIC_MODEL", "claude-sonnet-4-5"),
			},
			APIVersion:           env("ANTHROPIC_API_VERSION", "2023-06-01"),
			ClaudeCodeOAuthToken: env("CLAUDE_CODE_OAUTH_TOKEN", ""),
		},
		Langfuse: LangfuseConfig{
			Enabled:   envBool("LANGFUSE_ENABLED", true),
			PublicKey: env("LANGFUSE_PUBLIC_KEY", ""),
			SecretKey: env("LANGFUSE_SECRET_KEY", ""),
			Host:      strings.TrimRight(env("LANGFUSE_BASE_URL", "http://localhost:3000"), "/"),
			OTLPEndpoint: strings.TrimRight(env("LANGFUSE_OTEL_ENDPOINT", "http://localhost:3000"), "/"),
			TraceName: env("LANGFUSE_TRACE_NAME", "chat-benchmark"),
			Debug:     env("LANGFUSE_DEBUG", "false"),
		},
	}
}

func (c Config) OpenAIReady() bool     { return strings.TrimSpace(c.OpenAI.APIKey) != "" }
func (c Config) GeminiReady() bool     { return strings.TrimSpace(c.Gemini.APIKey) != "" }
func (c Config) AnthropicReady() bool {
	return strings.TrimSpace(c.Anthropic.APIKey) != "" || strings.TrimSpace(c.Anthropic.ClaudeCodeOAuthToken) != ""
}
func (c Config) LangfuseReady() bool {
	return c.Langfuse.Enabled && c.Langfuse.PublicKey != "" && c.Langfuse.SecretKey != ""
}

func env(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}

func envBool(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return parsed
}

func loadDotEnv() {
	candidates := []string{".env", filepath.Join("..", ".env")}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates, filepath.Join(dir, ".env"), filepath.Join(dir, "..", ".env"))
	}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(wd, ".env"), filepath.Join(wd, "..", ".env"))
	}
	for _, p := range candidates {
		if err := godotenv.Load(p); err == nil {
			return
		}
	}
}

func resolveFrontendDir() string {
	candidates := []string{
		filepath.Join("..", "frontend"),
		"frontend",
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates, filepath.Join(dir, "..", "frontend"), filepath.Join(dir, "frontend"))
	}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(wd, "..", "frontend"), filepath.Join(wd, "frontend"))
	}
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			abs, _ := filepath.Abs(p)
			return abs
		}
	}
	abs, _ := filepath.Abs(filepath.Join("..", "frontend"))
	return abs
}

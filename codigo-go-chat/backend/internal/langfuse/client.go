package langfuse

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/patrickmarques/go-chat-connect-models-ai/internal/config"
	"github.com/patrickmarques/go-chat-connect-models-ai/internal/providers"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	oteltrace "go.opentelemetry.io/otel/trace"
)

type Client struct {
	ready     bool
	debug     bool
	traceName string
	tracer    oteltrace.Tracer
	provider  *trace.TracerProvider
	cfg       config.LangfuseConfig
}

func New(cfg config.LangfuseConfig, ready bool) *Client {
	debug := strings.EqualFold(strings.TrimSpace(cfg.Debug), "true")
	client := &Client{
		ready:     ready,
		debug:     debug,
		traceName: cfg.TraceName,
		cfg:       cfg,
	}
	
	if !ready {
		if debug {
			log.Println("[Langfuse] Disabled")
		}
		return client
	}

	if debug {
		log.Println("[Langfuse] Enabled")
		endpoint := cfg.OTLPEndpoint
		if endpoint == "" {
			endpoint = cfg.Host + "/api/public/otel/v1/traces"
		}
		log.Printf("[Langfuse] Endpoint: %s\n", endpoint)
	}

	endpoint := cfg.OTLPEndpoint
	if endpoint == "" {
		endpoint = cfg.Host + "/api/public/otel/v1/traces"
	}
	auth := base64.StdEncoding.EncodeToString([]byte(cfg.PublicKey + ":" + cfg.SecretKey))
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	exporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpointURL(endpoint),
		otlptracehttp.WithHeaders(map[string]string{
			"Authorization":                "Basic " + auth,
			"x-langfuse-ingestion-version": "4",
		}),
		otlptracehttp.WithCompression(otlptracehttp.NoCompression),
	)
	if err != nil {
		if debug {
			log.Printf("[Langfuse] Error configuring OTLP exporter: %v\n", err)
		}
		return client
	}
	client.provider = trace.NewTracerProvider(
		trace.WithBatcher(exporter,
			trace.WithBatchTimeout(500*time.Millisecond),
			trace.WithMaxExportBatchSize(10),
		),
		trace.WithResource(resource.NewWithAttributes("",
			attribute.String("service.name", "go-chat-connect-models-ai"),
			attribute.String("service.version", "1.0.0"),
		)),
	)
	client.tracer = client.provider.Tracer("go-chat-connect-models-ai")
	return client
}

func (c *Client) Enabled() bool { return c.ready && c.tracer != nil }

func (c *Client) TraceChat(provider, sessionID string, req providers.ChatRequest, result providers.ChatResult) string {
	if !c.Enabled() {
		return ""
	}
	start := result.Started
	if start.IsZero() {
		start = time.Now()
	}
	end := result.Ended
	if end.IsZero() {
		end = time.Now()
	}

	if c.debug {
		log.Printf("[Langfuse] Creating generation\n")
		log.Printf("[Langfuse] Provider: %s\n", provider)
		log.Printf("[Langfuse] Model: %s\n", result.Model)
		log.Printf("[Langfuse] Input tokens: %d\n", result.Usage.PromptTokens)
		log.Printf("[Langfuse] Output tokens: %d\n", result.Usage.CompletionTokens)
		log.Printf("[Langfuse] Total tokens: %d\n", result.Usage.TotalTokens)
		log.Printf("[Langfuse] Latency: %v\n", end.Sub(start))
	}

	_, span := c.tracer.Start(context.Background(), c.spanName(provider, result.Model), oteltrace.WithTimestamp(start))
	latencyMs := end.Sub(start).Milliseconds()
	usageDetails := map[string]int{
		"input_tokens":  result.Usage.PromptTokens,
		"output_tokens": result.Usage.CompletionTokens,
		"total_tokens":  result.Usage.TotalTokens,
	}
	span.SetAttributes(
		attribute.String("langfuse.observation.type", "generation"),
		attribute.String("langfuse.trace.name", c.traceName),
		attribute.String("langfuse.session.id", sessionID),
		attribute.String("langfuse.observation.model.name", result.Model),
		attribute.String("gen_ai.system", provider),
		attribute.String("gen_ai.operation.name", "chat"),
		attribute.String("gen_ai.request.model", result.Model),
		attribute.String("gen_ai.response.model", result.Model),
		attribute.String("gen_ai.response.id", fmt.Sprintf("%s-%d", provider, start.Unix())),
		attribute.String("gen_ai.response.finish_reasons", "[\"stop\"]"),
		attribute.Int("gen_ai.usage.input_tokens", result.Usage.PromptTokens),
		attribute.Int("gen_ai.usage.output_tokens", result.Usage.CompletionTokens),
		attribute.Int("gen_ai.usage.total_tokens", result.Usage.TotalTokens),
		attribute.String("langfuse.observation.input", jsonValue(req.Messages)),
		attribute.String("langfuse.observation.output", jsonValue(result.Content)),
		attribute.String("langfuse.observation.usage_details", jsonValue(usageDetails)),
		attribute.String("gen_ai.prompt", jsonValue(req.Messages)),
		attribute.String("gen_ai.completion", jsonValue(result.Content)),
		attribute.String("langfuse.observation.metadata.provider", provider),
		attribute.String("langfuse.observation.metadata.latency_ms", fmt.Sprintf("%d", latencyMs)),
	)
	span.End(oteltrace.WithTimestamp(end))
	
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	c.provider.ForceFlush(ctx)
	
	traceID := span.SpanContext().TraceID().String()
	if c.debug {
		log.Printf("[Langfuse] Trace ID: %s\n", traceID)
		log.Printf("[Langfuse] Sending OTLP span\n")
	}
	
	return traceID
}

func (c *Client) Shutdown(ctx context.Context) error {
	if c.provider == nil {
		return nil
	}
	if c.debug {
		log.Println("[Langfuse] Shutting down")
	}
	if err := c.provider.ForceFlush(ctx); err != nil && c.debug {
		log.Printf("[Langfuse] Error flushing spans: %v\n", err)
	}
	err := c.provider.Shutdown(ctx)
	if c.debug {
		if err != nil {
			log.Printf("[Langfuse] Error shutting down provider: %v\n", err)
		} else {
			log.Println("[Langfuse] Shutdown complete")
		}
	}
	return err
}

func (c *Client) spanName(provider, model string) string {
	if strings.TrimSpace(model) == "" {
		return provider + " generation"
	}
	return fmt.Sprintf("%s generation (%s)", provider, model)
}

func jsonValue(value any) string {
	raw, err := json.Marshal(value)
	if err != nil {
		return "null"
	}
	return string(raw)
}

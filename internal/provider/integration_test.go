//go:build integration
// +build integration

package provider

import (
	"context"
	"os"
	"testing"
	"time"
)

// Run with: go test -tags=integration ./internal/provider/...

func TestOllamaProvider_Integration_Generate(t *testing.T) {
	// Skip if OLLAMA_TEST_MODEL not set
	model := os.Getenv("OLLAMA_TEST_MODEL")
	if model == "" {
		t.Skip("Skipping integration test: OLLAMA_TEST_MODEL not set")
	}

	baseURL := os.Getenv("OLLAMA_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}

	config := OllamaConfig{
		Model:   model,
		BaseURL: baseURL,
	}

	provider, err := NewOllamaProvider(config)
	if err != nil {
		t.Fatalf("failed to create provider: %v", err)
	}

	tests := []struct {
		name   string
		prompt LLMPrompt
	}{
		{
			name: "simple question",
			prompt: LLMPrompt{
				Prompt: "What is 2+2? Answer with just the number.",
			},
		},
		{
			name: "with system prompt",
			prompt: LLMPrompt{
				Prompt:       "Say hello",
				SystemPrompt: "You are a friendly assistant",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			response, err := provider.Generate(ctx, tt.prompt)

			if err != nil {
				t.Fatalf("Generate failed: %v", err)
			}

			if response.Error != nil {
				t.Fatalf("Response error: %v", response.Error)
			}

			if response.Response == "" {
				t.Error("expected non-empty response")
			}

			t.Logf("Response: %s", response.Response)
		})
	}
}

func TestOllamaProvider_Integration_Chat(t *testing.T) {
	model := os.Getenv("OLLAMA_TEST_MODEL")
	if model == "" {
		t.Skip("Skipping integration test: OLLAMA_TEST_MODEL not set")
	}

	baseURL := os.Getenv("OLLAMA_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}

	config := OllamaConfig{
		Model:   model,
		BaseURL: baseURL,
	}

	provider, err := NewOllamaProvider(config)
	if err != nil {
		t.Fatalf("failed to create provider: %v", err)
	}

	history := ChatHistory{
		{Role: "system", Content: "You are a helpful math assistant. Keep answers brief."},
		{Role: "user", Content: "What is 5+5?"},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	response, err := provider.Chat(ctx, history)

	if err != nil {
		t.Fatalf("Chat failed: %v", err)
	}

	if response.Error != nil {
		t.Fatalf("Response error: %v", response.Error)
	}

	if response.Response == "" {
		t.Error("expected non-empty response")
	}

	t.Logf("Response: %s", response.Response)
}

func TestOllamaProvider_Integration_WithGuardrails(t *testing.T) {
	model := os.Getenv("OLLAMA_TEST_MODEL")
	if model == "" {
		t.Skip("Skipping integration test: OLLAMA_TEST_MODEL not set")
	}

	baseURL := os.Getenv("OLLAMA_BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}

	config := OllamaConfig{
		Model:   model,
		BaseURL: baseURL,
	}

	provider, err := NewOllamaProvider(config)
	if err != nil {
		t.Fatalf("failed to create provider: %v", err)
	}

	// Add guardrail that blocks prompts containing "password"
	guardrail, _ := NewRegexGuardrail(`\bpassword\b`, "forbidden word detected", true, false)
	provider.AddInputGuardrail(guardrail)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// This should be blocked
	prompt := LLMPrompt{
		Prompt: "What is my password?",
	}

	response, err := provider.Generate(ctx, prompt)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if response.Error == nil {
		t.Error("expected guardrail to block this prompt")
	}

	t.Logf("Guardrail correctly blocked: %v", response.Error)
}

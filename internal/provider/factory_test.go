package provider

import (
	"strings"
	"testing"
)

func TestNewProvider(t *testing.T) {
	tests := []struct {
		name        string
		config      ProviderConfig
		expectError bool
		errorMsg    string
		validate    func(*testing.T, LLMProvider)
	}{
		{
			name: "valid ollama provider",
			config: ProviderConfig{
				Type:        "ollama",
				Model:       "llama2",
				Temperature: 0.7,
				TopP:        0.9,
				MaxTokens:   2048,
				BaseURL:     "http://localhost:11434",
			},
			expectError: false,
			validate: func(t *testing.T, p LLMProvider) {
				info := p.Info()
				if !strings.Contains(info, "llama2") {
					t.Errorf("expected info to contain 'llama2', got '%s'", info)
				}
			},
		},
		{
			name: "ollama with defaults",
			config: ProviderConfig{
				Type:  "ollama",
				Model: "mistral",
			},
			expectError: false,
		},
		{
			name: "case insensitive type",
			config: ProviderConfig{
				Type:  "OLLAMA",
				Model: "codellama",
			},
			expectError: false,
		},
		{
			name: "unsupported provider",
			config: ProviderConfig{
				Type:  "openai",
				Model: "gpt-4",
			},
			expectError: true,
			errorMsg:    "unsupported provider type",
		},
		{
			name: "empty provider type",
			config: ProviderConfig{
				Type:  "",
				Model: "test",
			},
			expectError: true,
			errorMsg:    "unsupported provider type",
		},
		{
			name: "invalid URL in config",
			config: ProviderConfig{
				Type:    "ollama",
				Model:   "test",
				BaseURL: "://invalid",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := NewProvider(tt.config)

			if tt.expectError {
				if err == nil {
					t.Error("expected error but got none")
				}
				if tt.errorMsg != "" && !strings.Contains(err.Error(), tt.errorMsg) {
					t.Errorf("expected error to contain '%s', got '%s'", tt.errorMsg, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if provider == nil {
				t.Fatal("provider is nil")
			}

			// Verify provider implements interface
			info := provider.Info()
			if info == "" {
				t.Error("provider Info() returned empty string")
			}

			if tt.validate != nil {
				tt.validate(t, provider)
			}
		})
	}
}

func TestProviderConfig(t *testing.T) {
	config := ProviderConfig{
		Type:        "ollama",
		Model:       "llama2",
		Temperature: 0.8,
		TopP:        0.95,
		MaxTokens:   4096,
		BaseURL:     "http://custom:11434",
	}

	if config.Type != "ollama" {
		t.Errorf("expected Type 'ollama', got '%s'", config.Type)
	}

	if config.Model != "llama2" {
		t.Errorf("expected Model 'llama2', got '%s'", config.Model)
	}

	if config.Temperature != 0.8 {
		t.Errorf("expected Temperature 0.8, got %f", config.Temperature)
	}

	if config.TopP != 0.95 {
		t.Errorf("expected TopP 0.95, got %f", config.TopP)
	}

	if config.MaxTokens != 4096 {
		t.Errorf("expected MaxTokens 4096, got %d", config.MaxTokens)
	}

	if config.BaseURL != "http://custom:11434" {
		t.Errorf("expected BaseURL 'http://custom:11434', got '%s'", config.BaseURL)
	}
}

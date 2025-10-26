package provider

import (
	"fmt"
	"strings"
)

// ProviderConfig holds common configuration for all providers
type ProviderConfig struct {
	Type        string
	Model       string
	Temperature float32
	TopP        float32
	MaxTokens   int
	BaseURL     string
}

// NewProvider creates a new LLM provider based on the configuration
func NewProvider(config ProviderConfig) (LLMProvider, error) {
	switch strings.ToLower(config.Type) {
	case "ollama":
		ollamaConfig := OllamaConfig{
			Model:       config.Model,
			BaseURL:     config.BaseURL,
			Temperature: config.Temperature,
			TopP:        config.TopP,
			MaxTokens:   config.MaxTokens,
		}
		return NewOllamaProvider(ollamaConfig)
	default:
		return nil, fmt.Errorf("unsupported provider type: %s", config.Type)
	}
}

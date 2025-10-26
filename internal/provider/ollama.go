package provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/ollama/ollama/api"
)

// OllamaProvider implements the LLMProvider interface for Ollama
type OllamaProvider struct {
	client           *api.Client
	model            string
	inputGuardrails  []Guardrail
	outputGuardrails []Guardrail
	temperature      float32
	topP             float32
	maxTokens        int
}

// OllamaConfig holds configuration options for the Ollama provider
type OllamaConfig struct {
	Model       string
	BaseURL     string
	HTTPClient  *http.Client
	Temperature float32 // Default: 0.7
	TopP        float32 // Default: 0.9
	MaxTokens   int     // Default: 2048
}

// NewOllamaProvider creates a new Ollama provider with the given configuration
func NewOllamaProvider(config OllamaConfig) (*OllamaProvider, error) {
	// Set defaults
	if config.Temperature == 0 {
		config.Temperature = 0.7
	}
	if config.TopP == 0 {
		config.TopP = 0.9
	}
	if config.MaxTokens == 0 {
		config.MaxTokens = 2048
	}
	if config.BaseURL == "" {
		config.BaseURL = "http://localhost:11434"
	}

	// Parse base URL
	baseURL, err := url.Parse(config.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid base URL: %w", err)
	}

	// Create HTTP client if not provided
	httpClient := config.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	// Create Ollama API client
	client := api.NewClient(baseURL, httpClient)

	return &OllamaProvider{
		client:           client,
		model:            config.Model,
		inputGuardrails:  []Guardrail{},
		outputGuardrails: []Guardrail{},
		temperature:      config.Temperature,
		topP:             config.TopP,
		maxTokens:        config.MaxTokens,
	}, nil
}

// NewOllamaProviderWithClient creates a new Ollama provider with a pre-configured client
func NewOllamaProviderWithClient(client *api.Client, model string) *OllamaProvider {
	return &OllamaProvider{
		client:           client,
		model:            model,
		inputGuardrails:  []Guardrail{},
		outputGuardrails: []Guardrail{},
		temperature:      0.7,
		topP:             0.9,
		maxTokens:        2048,
	}
}

// Info returns information about the Ollama provider
func (o *OllamaProvider) Info() string {
	return fmt.Sprintf("Ollama Provider (Model: %s)", o.model)
}

// Generate generates a response from a prompt
func (o *OllamaProvider) Generate(ctx context.Context, prompt LLMPrompt) (LLMResponse, error) {
	// Validate input with guardrails
	validationResponses := make(map[string]string)
	for _, guardrail := range o.inputGuardrails {
		if err := guardrail.Validate(prompt); err != nil {
			validationResponses["input"] = err.Error()
			return LLMResponse{
				Response:            "",
				Error:               fmt.Errorf("input validation failed: %w", err),
				ValidationResponses: validationResponses,
			}, nil
		}
	}

	// Build messages for the API call
	messages := []api.Message{}
	if prompt.SystemPrompt != "" {
		messages = append(messages, api.Message{
			Role:    "system",
			Content: prompt.SystemPrompt,
		})
	}
	messages = append(messages, api.Message{
		Role:    "user",
		Content: prompt.Prompt,
	})

	// Create the request
	req := &api.ChatRequest{
		Model:    o.model,
		Messages: messages,
		Options: map[string]interface{}{
			"temperature": o.temperature,
			"top_p":       o.topP,
			"num_predict": o.maxTokens,
		},
	}

	// Call Ollama API
	var response string
	err := o.client.Chat(ctx, req, func(resp api.ChatResponse) error {
		response += resp.Message.Content
		return nil
	})

	if err != nil {
		return LLMResponse{
			Response:            "",
			Error:               fmt.Errorf("ollama generation failed: %w", err),
			ValidationResponses: validationResponses,
		}, nil
	}

	// Treat empty response as a server error
	if response == "" {
		return LLMResponse{
			Response:            "",
			Error:               errors.New("ollama generation failed: empty response"),
			ValidationResponses: validationResponses,
		}, nil
	}

	// Validate output with guardrails
	outputPrompt := LLMPrompt{
		Prompt:       response,
		SystemPrompt: prompt.SystemPrompt,
	}
	for _, guardrail := range o.outputGuardrails {
		if err := guardrail.Validate(outputPrompt); err != nil {
			validationResponses["output"] = err.Error()
			return LLMResponse{
				Response:            response,
				Error:               wrapGuardrailErr("output validation failed: %w", err),
				ValidationResponses: validationResponses,
			}, nil
		}
	}

	return LLMResponse{
		Response:            response,
		Error:               nil,
		ValidationResponses: validationResponses,
	}, nil
}

// Chat handles a conversation with message history
func (o *OllamaProvider) Chat(ctx context.Context, messages ChatHistory) (LLMResponse, error) {
	// Convert first message to LLMPrompt for guardrail validation
	var prompt LLMPrompt
	if len(messages) > 0 {
		// Find system message if it exists
		for _, msg := range messages {
			if msg.Role == "system" {
				prompt.SystemPrompt = msg.Content
				break
			}
		}
		// Use the last user message as the prompt for validation
		for i := len(messages) - 1; i >= 0; i-- {
			if messages[i].Role == "user" {
				prompt.Prompt = messages[i].Content
				break
			}
		}
	}

	// Validate input with guardrails
	validationResponses := make(map[string]string)
	for _, guardrail := range o.inputGuardrails {
		if err := guardrail.Validate(prompt); err != nil {
			validationResponses["input"] = err.Error()
			return LLMResponse{
				Response:            "",
				Error:               wrapGuardrailErr("input validation failed", err), // <-- updated
				ValidationResponses: validationResponses,
			}, nil
		}
	}

	// Convert ChatHistory to Ollama messages
	apiMessages := make([]api.Message, 0, len(messages))
	for _, msg := range messages {
		apiMessages = append(apiMessages, api.Message{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	// Create the request
	req := &api.ChatRequest{
		Model:    o.model,
		Messages: apiMessages,
		Options: map[string]interface{}{
			"temperature": o.temperature,
			"top_p":       o.topP,
			"num_predict": o.maxTokens,
		},
	}

	// Call Ollama API
	var response string
	err := o.client.Chat(ctx, req, func(resp api.ChatResponse) error {
		response += resp.Message.Content
		return nil
	})

	if err != nil {
		return LLMResponse{
			Response:            "",
			Error:               fmt.Errorf("ollama chat failed: %w", err),
			ValidationResponses: validationResponses,
		}, nil
	}

	// Treat empty response as a server error
	if response == "" {
		return LLMResponse{
			Error:               errorWithPrefix("ollama chat failed", []byte{}, nil),
			ValidationResponses: validationResponses,
		}, nil
	}

	// Validate output with guardrails
	outputPrompt := LLMPrompt{
		Prompt:       response,
		SystemPrompt: prompt.SystemPrompt,
	}
	for _, guardrail := range o.outputGuardrails {
		if err := guardrail.Validate(outputPrompt); err != nil {
			validationResponses["output"] = err.Error()
			return LLMResponse{
				Response:            response,
				Error:               wrapGuardrailErr("output validation failed: %w", err),
				ValidationResponses: validationResponses,
			}, nil
		}
	}

	return LLMResponse{
		Response:            response,
		Error:               nil,
		ValidationResponses: validationResponses,
	}, nil
}

// AddInputGuardrail adds a guardrail to validate input prompts
func (o *OllamaProvider) AddInputGuardrail(guardrail Guardrail) {
	o.inputGuardrails = append(o.inputGuardrails, guardrail)
}

// AddOutputGuardrail adds a guardrail to validate output responses
func (o *OllamaProvider) AddOutputGuardrail(guardrail Guardrail) {
	o.outputGuardrails = append(o.outputGuardrails, guardrail)
}

// wrapGuardrailErr prevents double‑wrapping of guardrail errors.
// If the underlying error already contains the prefix, it is returned as‑is.
func wrapGuardrailErr(prefix string, err error) error {
	if err == nil {
		return nil
	}
	if strings.Contains(err.Error(), prefix) {
		return err
	}
	return fmt.Errorf("%s: %w", prefix, err)
}

func errorWithPrefix(prefix string, body []byte, err error) error {
	if err != nil {
		return fmt.Errorf("%s: %w", prefix, err)
	}
	if len(body) == 0 {
		return fmt.Errorf("%s: empty response", prefix)
	}
	return fmt.Errorf("%s: %s", prefix, string(body))
}

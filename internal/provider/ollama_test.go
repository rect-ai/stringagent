package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewOllamaProvider(t *testing.T) {
	tests := []struct {
		name        string
		config      OllamaConfig
		expectError bool
		validate    func(*testing.T, *OllamaProvider)
	}{
		{
			name: "valid config with all fields",
			config: OllamaConfig{
				Model:       "llama2",
				BaseURL:     "http://localhost:11434",
				Temperature: 0.8,
				TopP:        0.95,
				MaxTokens:   4096,
			},
			expectError: false,
			validate: func(t *testing.T, p *OllamaProvider) {
				if p.model != "llama2" {
					t.Errorf("expected model 'llama2', got '%s'", p.model)
				}
				if p.temperature != 0.8 {
					t.Errorf("expected temperature 0.8, got %f", p.temperature)
				}
				if p.topP != 0.95 {
					t.Errorf("expected topP 0.95, got %f", p.topP)
				}
				if p.maxTokens != 4096 {
					t.Errorf("expected maxTokens 4096, got %d", p.maxTokens)
				}
			},
		},
		{
			name: "config with defaults",
			config: OllamaConfig{
				Model: "mistral",
			},
			expectError: false,
			validate: func(t *testing.T, p *OllamaProvider) {
				if p.temperature != 0.7 {
					t.Errorf("expected default temperature 0.7, got %f", p.temperature)
				}
				if p.topP != 0.9 {
					t.Errorf("expected default topP 0.9, got %f", p.topP)
				}
				if p.maxTokens != 2048 {
					t.Errorf("expected default maxTokens 2048, got %d", p.maxTokens)
				}
			},
		},
		{
			name: "zero values trigger defaults",
			config: OllamaConfig{
				Model:       "codellama",
				Temperature: 0,
				TopP:        0,
				MaxTokens:   0,
			},
			expectError: false,
			validate: func(t *testing.T, p *OllamaProvider) {
				if p.temperature != 0.7 || p.topP != 0.9 || p.maxTokens != 2048 {
					t.Error("zero values should trigger defaults")
				}
			},
		},
		{
			name: "invalid base URL",
			config: OllamaConfig{
				Model:   "llama2",
				BaseURL: "://invalid-url",
			},
			expectError: true,
		},
		{
			name: "custom HTTP client",
			config: OllamaConfig{
				Model:      "llama2",
				HTTPClient: &http.Client{Timeout: 10 * time.Second},
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := NewOllamaProvider(tt.config)

			if tt.expectError {
				if err == nil {
					t.Error("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if provider == nil {
				t.Fatal("provider is nil")
			}

			if len(provider.inputGuardrails) != 0 {
				t.Error("expected empty input guardrails")
			}

			if len(provider.outputGuardrails) != 0 {
				t.Error("expected empty output guardrails")
			}

			if tt.validate != nil {
				tt.validate(t, provider)
			}
		})
	}
}

func TestNewOllamaProviderWithClient(t *testing.T) {
	provider := NewOllamaProviderWithClient(nil, "test-model")

	if provider.model != "test-model" {
		t.Errorf("expected model 'test-model', got '%s'", provider.model)
	}

	if provider.temperature != 0.7 {
		t.Errorf("expected default temperature 0.7, got %f", provider.temperature)
	}

	if provider.topP != 0.9 {
		t.Errorf("expected default topP 0.9, got %f", provider.topP)
	}

	if provider.maxTokens != 2048 {
		t.Errorf("expected default maxTokens 2048, got %d", provider.maxTokens)
	}

	if len(provider.inputGuardrails) != 0 || len(provider.outputGuardrails) != 0 {
		t.Error("expected empty guardrails")
	}
}

func TestOllamaProvider_Info(t *testing.T) {
	tests := []struct {
		name     string
		model    string
		expected string
	}{
		{
			name:     "standard model",
			model:    "llama2",
			expected: "Ollama Provider (Model: llama2)",
		},
		{
			name:     "custom model",
			model:    "my-custom-model:latest",
			expected: "Ollama Provider (Model: my-custom-model:latest)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := &OllamaProvider{model: tt.model}
			info := provider.Info()

			if info != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, info)
			}
		})
	}
}

func TestOllamaProvider_AddGuardrails(t *testing.T) {
	provider := &OllamaProvider{
		inputGuardrails:  []Guardrail{},
		outputGuardrails: []Guardrail{},
	}

	inputGuardrail1 := NewMockGuardrail(false, "")
	inputGuardrail2 := NewMockGuardrail(false, "")
	outputGuardrail1 := NewMockGuardrail(false, "")

	provider.AddInputGuardrail(inputGuardrail1)
	provider.AddInputGuardrail(inputGuardrail2)
	provider.AddOutputGuardrail(outputGuardrail1)

	if len(provider.inputGuardrails) != 2 {
		t.Errorf("expected 2 input guardrails, got %d", len(provider.inputGuardrails))
	}

	if len(provider.outputGuardrails) != 1 {
		t.Errorf("expected 1 output guardrail, got %d", len(provider.outputGuardrails))
	}
}

func TestOllamaProvider_Generate(t *testing.T) {
	tests := []struct {
		name             string
		prompt           LLMPrompt
		serverResponse   string
		serverStatusCode int
		inputGuardrail   *MockGuardrail
		outputGuardrail  *MockGuardrail
		expectError      bool
		validateResponse func(*testing.T, LLMResponse)
	}{
		{
			name: "successful generation",
			prompt: LLMPrompt{
				Prompt:       "Hello",
				SystemPrompt: "You are helpful",
			},
			serverResponse:   "Hi there!",
			serverStatusCode: http.StatusOK,
			expectError:      false,
			validateResponse: func(t *testing.T, resp LLMResponse) {
				if resp.Response != "Hi there!" {
					t.Errorf("expected 'Hi there!', got '%s'", resp.Response)
				}
				if resp.Error != nil {
					t.Errorf("expected no error, got %v", resp.Error)
				}
			},
		},
		{
			name: "generation without system prompt",
			prompt: LLMPrompt{
				Prompt: "What is 2+2?",
			},
			serverResponse:   "4",
			serverStatusCode: http.StatusOK,
			expectError:      false,
			validateResponse: func(t *testing.T, resp LLMResponse) {
				if resp.Response != "4" {
					t.Errorf("expected '4', got '%s'", resp.Response)
				}
			},
		},
		{
			name: "failed input guardrail",
			prompt: LLMPrompt{
				Prompt: "Bad input",
			},
			serverResponse:   "Response",
			serverStatusCode: http.StatusOK,
			inputGuardrail:   NewMockGuardrail(true, "input validation failed"),
			expectError:      true,
			validateResponse: func(t *testing.T, resp LLMResponse) {
				if resp.Error == nil {
					t.Error("expected error")
				}
				if !strings.Contains(resp.Error.Error(), "input validation failed") {
					t.Errorf("expected error to contain 'input validation failed', got '%s'", resp.Error.Error())
				}
				if resp.ValidationResponses["input"] == "" {
					t.Error("expected validation response for input")
				}
			},
		},
		{
			name: "failed output guardrail",
			prompt: LLMPrompt{
				Prompt: "Hello",
			},
			serverResponse:   "Bad response",
			serverStatusCode: http.StatusOK,
			outputGuardrail:  NewMockGuardrail(true, "output validation failed"),
			expectError:      true,
			validateResponse: func(t *testing.T, resp LLMResponse) {
				if resp.Error == nil {
					t.Error("expected error")
				}
				if !strings.Contains(resp.Error.Error(), "output validation failed") {
					t.Errorf("expected error to contain 'output validation failed', got '%s'", resp.Error.Error())
				}
				if resp.Response != "Bad response" {
					t.Errorf("expected response to be preserved, got '%s'", resp.Response)
				}
			},
		},
		{
			name: "server error",
			prompt: LLMPrompt{
				Prompt: "Hello",
			},
			serverResponse:   "",
			serverStatusCode: http.StatusInternalServerError,
			expectError:      true,
			validateResponse: func(t *testing.T, resp LLMResponse) {
				if resp.Error == nil {
					t.Error("expected error")
				}
				if !strings.Contains(resp.Error.Error(), "ollama generation failed") {
					t.Errorf("expected 'ollama generation failed', got '%s'", resp.Error.Error())
				}
			},
		},
		{
			name: "multiple input guardrails - all pass",
			prompt: LLMPrompt{
				Prompt: "Valid input",
			},
			serverResponse:   "Response",
			serverStatusCode: http.StatusOK,
			expectError:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			helper := NewTestHelper(t)
			server := helper.MockOllamaServer(tt.serverResponse, tt.serverStatusCode, nil)
			defer server.Close()

			provider, err := helper.CreateTestProvider(server.URL, "test-model")
			helper.AssertNoError(err, "failed to create provider")

			if tt.inputGuardrail != nil {
				provider.AddInputGuardrail(tt.inputGuardrail)
			}
			if tt.outputGuardrail != nil {
				provider.AddOutputGuardrail(tt.outputGuardrail)
			}

			ctx := context.Background()
			response, err := provider.Generate(ctx, tt.prompt)

			// Generate should always return nil error, with actual errors in response.Error
			helper.AssertNoError(err, "Generate returned error")

			// Check if we expected an error in the response
			if tt.expectError {
				if response.Error == nil {
					t.Error("expected error in response")
				}
				if !strings.Contains(response.Error.Error(), "ollama generation failed") {
					t.Errorf("unexpected error '%v'", response.Error)
				}
				return
			}

			// If we didn't expect an error, make sure there isn't one
			if response.Error != nil {
				t.Errorf("unexpected error: %v", response.Error)
			}

			if tt.validateResponse != nil {
				tt.validateResponse(t, response)
			}
		})
	}
}

func TestOllamaProvider_Chat(t *testing.T) {
	tests := []struct {
		name             string
		messages         ChatHistory
		serverResponse   string
		serverStatusCode int
		inputGuardrail   *MockGuardrail
		outputGuardrail  *MockGuardrail
		expectError      bool
		validateResponse func(*testing.T, LLMResponse)
	}{
		{
			name: "simple chat",
			messages: ChatHistory{
				{Role: "user", Content: "Hello"},
			},
			serverResponse:   "Hi!",
			serverStatusCode: http.StatusOK,
			expectError:      false,
			validateResponse: func(t *testing.T, resp LLMResponse) {
				if resp.Response != "Hi!" {
					t.Errorf("expected 'Hi!', got '%s'", resp.Response)
				}
			},
		},
		{
			name: "chat with system message",
			messages: ChatHistory{
				{Role: "system", Content: "You are helpful"},
				{Role: "user", Content: "Hello"},
			},
			serverResponse:   "Hi there!",
			serverStatusCode: http.StatusOK,
			expectError:      false,
		},
		{
			name: "chat with conversation history",
			messages: ChatHistory{
				{Role: "user", Content: "What is 2+2?"},
				{Role: "assistant", Content: "4"},
				{Role: "user", Content: "What is 3+3?"},
			},
			serverResponse:   "6",
			serverStatusCode: http.StatusOK,
			expectError:      false,
			validateResponse: func(t *testing.T, resp LLMResponse) {
				if resp.Response != "6" {
					t.Errorf("expected '6', got '%s'", resp.Response)
				}
			},
		},
		{
			name:             "empty chat history",
			messages:         ChatHistory{},
			serverResponse:   "Hello",
			serverStatusCode: http.StatusOK,
			expectError:      false,
		},
		{
			name: "failed input guardrail",
			messages: ChatHistory{
				{Role: "user", Content: "Bad input"},
			},
			serverResponse:   "Response",
			serverStatusCode: http.StatusOK,
			inputGuardrail:   NewMockGuardrail(true, "input blocked"),
			expectError:      true,
		},
		{
			name: "failed output guardrail",
			messages: ChatHistory{
				{Role: "user", Content: "Hello"},
			},
			serverResponse:   "Bad output",
			serverStatusCode: http.StatusOK,
			outputGuardrail:  NewMockGuardrail(true, "output blocked"),
			expectError:      true,
		},
		{
			name: "server error",
			messages: ChatHistory{
				{Role: "user", Content: "Hello"},
			},
			serverResponse:   "",
			serverStatusCode: http.StatusInternalServerError,
			expectError:      true,
			validateResponse: func(t *testing.T, resp LLMResponse) {
				if !strings.Contains(resp.Error.Error(), "ollama chat failed") {
					t.Errorf("expected 'ollama chat failed', got '%s'", resp.Error.Error())
				}
			},
		},
		{
			name: "multiple messages - extracts last user message",
			messages: ChatHistory{
				{Role: "user", Content: "First message"},
				{Role: "assistant", Content: "First response"},
				{Role: "user", Content: "Second message"},
			},
			serverResponse:   "Second response",
			serverStatusCode: http.StatusOK,
			expectError:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			helper := NewTestHelper(t)
			server := helper.MockOllamaServer(tt.serverResponse, tt.serverStatusCode, nil)
			defer server.Close()

			provider, err := helper.CreateTestProvider(server.URL, "test-model")
			helper.AssertNoError(err, "failed to create provider")

			if tt.inputGuardrail != nil {
				provider.AddInputGuardrail(tt.inputGuardrail)
			}
			if tt.outputGuardrail != nil {
				provider.AddOutputGuardrail(tt.outputGuardrail)
			}

			ctx := context.Background()
			response, err := provider.Chat(ctx, tt.messages)

			helper.AssertNoError(err, "Chat returned error")

			if tt.expectError && response.Error == nil {
				t.Error("expected error in response")
			}

			if !tt.expectError && response.Error != nil {
				t.Errorf("unexpected error: %v", response.Error)
			}

			if tt.validateResponse != nil {
				tt.validateResponse(t, response)
			}
		})
	}
}

func TestOllamaProvider_GenerateWithMultipleGuardrails(t *testing.T) {
	helper := NewTestHelper(t)
	server := helper.MockOllamaServer("Response", http.StatusOK, nil)
	defer server.Close()

	provider, _ := helper.CreateTestProvider(server.URL, "test-model")

	// Add multiple guardrails
	guardrail1 := NewMockGuardrail(false, "")
	guardrail2 := NewMockGuardrail(false, "")
	guardrail3 := NewMockGuardrail(false, "")

	provider.AddInputGuardrail(guardrail1)
	provider.AddInputGuardrail(guardrail2)
	provider.AddOutputGuardrail(guardrail3)

	prompt := helper.CreateTestPrompt("Test", "")
	ctx := context.Background()

	response, err := provider.Generate(ctx, prompt)
	helper.AssertNoError(err, "Generate failed")

	if response.Error != nil {
		t.Errorf("unexpected error: %v", response.Error)
	}

	// Verify all guardrails were called
	if guardrail1.CallCount != 1 {
		t.Errorf("expected guardrail1 to be called once, got %d", guardrail1.CallCount)
	}
	if guardrail2.CallCount != 1 {
		t.Errorf("expected guardrail2 to be called once, got %d", guardrail2.CallCount)
	}
	if guardrail3.CallCount != 1 {
		t.Errorf("expected guardrail3 to be called once, got %d", guardrail3.CallCount)
	}
}

func TestOllamaProvider_ContextCancellation(t *testing.T) {
	helper := NewTestHelper(t)

	// Create server with delay
	server := helper.MockOllamaServer("Response", http.StatusOK, func() {
		time.Sleep(100 * time.Millisecond)
	})
	defer server.Close()

	provider, _ := helper.CreateTestProvider(server.URL, "test-model")

	// Create context that cancels immediately
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	prompt := helper.CreateTestPrompt("Test", "")
	response, _ := provider.Generate(ctx, prompt)

	// Should have an error due to context cancellation
	if response.Error == nil {
		t.Error("expected error due to context cancellation")
	}
}

func TestOllamaProvider_RequestFormatting(t *testing.T) {
	// Test that requests are formatted correctly
	receivedRequest := false

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedRequest = true

		var reqBody map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
			t.Errorf("failed to decode request: %v", err)
			return
		}

		// Verify request structure
		if reqBody["model"] != "test-model" {
			t.Errorf("expected model 'test-model', got '%v'", reqBody["model"])
		}

		messages, ok := reqBody["messages"].([]interface{})
		if !ok {
			t.Error("messages field missing or wrong type")
		} else if len(messages) != 2 {
			t.Errorf("expected 2 messages, got %d", len(messages))
		}

		options, ok := reqBody["options"].(map[string]interface{})
		if !ok {
			t.Error("options field missing or wrong type")
		} else {
			if options["temperature"] != 0.7 {
				t.Errorf("expected temperature 0.7, got %v", options["temperature"])
			}
		}

		// Send response
		resp := map[string]interface{}{
			"model": "test-model",
			"message": map[string]string{
				"role":    "assistant",
				"content": "Response",
			},
			"done": true,
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	config := OllamaConfig{
		Model:   "test-model",
		BaseURL: server.URL,
	}
	provider, _ := NewOllamaProvider(config)

	prompt := LLMPrompt{
		Prompt:       "Hello",
		SystemPrompt: "You are helpful",
	}

	ctx := context.Background()
	_, err := provider.Generate(ctx, prompt)

	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if !receivedRequest {
		t.Error("server did not receive request")
	}
}

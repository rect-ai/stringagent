package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestHelper provides utilities for testing
type TestHelper struct {
	t *testing.T
}

// NewTestHelper creates a new test helper
func NewTestHelper(t *testing.T) *TestHelper {
	return &TestHelper{t: t}
}

// MockOllamaServer creates a mock HTTP server that simulates Ollama API
func (h *TestHelper) MockOllamaServer(response string, statusCode int, delayFunc func()) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if delayFunc != nil {
			delayFunc()
		}

		if statusCode != http.StatusOK {
			w.WriteHeader(statusCode)
			return
		}

		// Simulate Ollama streaming response
		chatResp := map[string]interface{}{
			"model":      "test-model",
			"created_at": "2024-01-01T00:00:00Z",
			"message": map[string]string{
				"role":    "assistant",
				"content": response,
			},
			"done": true,
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(chatResp); err != nil {
			h.t.Errorf("failed to encode response: %v", err)
		}
	}))
}

// MockOllamaServerWithHandler creates a mock server with custom handler
func (h *TestHelper) MockOllamaServerWithHandler(handler http.HandlerFunc) *httptest.Server {
	return httptest.NewServer(handler)
}

// CreateTestProvider creates a provider configured for testing
func (h *TestHelper) CreateTestProvider(serverURL, model string) (*OllamaProvider, error) {
	config := OllamaConfig{
		Model:       model,
		BaseURL:     serverURL,
		Temperature: 0.7,
		TopP:        0.9,
		MaxTokens:   100,
	}
	return NewOllamaProvider(config)
}

// CreateTestPrompt creates a test prompt
func (h *TestHelper) CreateTestPrompt(prompt, system string) LLMPrompt {
	return LLMPrompt{
		Prompt:       prompt,
		SystemPrompt: system,
	}
}

// CreateTestChatHistory creates test chat history
func (h *TestHelper) CreateTestChatHistory(messages ...ChatMessage) ChatHistory {
	return ChatHistory(messages)
}

// AssertNoError fails the test if err is not nil
func (h *TestHelper) AssertNoError(err error, msg string) {
	if err != nil {
		h.t.Fatalf("%s: %v", msg, err)
	}
}

// AssertError fails the test if err is nil
func (h *TestHelper) AssertError(err error, msg string) {
	if err == nil {
		h.t.Fatalf("%s: expected error but got none", msg)
	}
}

// AssertEqual fails the test if expected != actual
func (h *TestHelper) AssertEqual(expected, actual interface{}, msg string) {
	if expected != actual {
		h.t.Errorf("%s: expected %v, got %v", msg, expected, actual)
	}
}

// AssertContains fails the test if str doesn't contain substr
func (h *TestHelper) AssertContains(str, substr, msg string) {
	if !contains(str, substr) {
		h.t.Errorf("%s: expected '%s' to contain '%s'", msg, str, substr)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// MockGuardrail is a test guardrail
type MockGuardrail struct {
	ShouldFail bool
	ErrorMsg   string
	CallCount  int
}

// NewMockGuardrail creates a new mock guardrail
func NewMockGuardrail(shouldFail bool, errorMsg string) *MockGuardrail {
	return &MockGuardrail{
		ShouldFail: shouldFail,
		ErrorMsg:   errorMsg,
		CallCount:  0,
	}
}

// Validate implements the Guardrail interface
func (m *MockGuardrail) Validate(prompt LLMPrompt) error {
	m.CallCount++
	if m.ShouldFail {
		return fmt.Errorf("%s", m.ErrorMsg)
	}
	return nil
}

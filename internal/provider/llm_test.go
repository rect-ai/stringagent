package provider

import (
	"testing"
)

func TestLLMPrompt(t *testing.T) {
	tests := []struct {
		name         string
		prompt       string
		systemPrompt string
	}{
		{
			name:         "both fields populated",
			prompt:       "Hello",
			systemPrompt: "You are helpful",
		},
		{
			name:         "only prompt",
			prompt:       "Hello",
			systemPrompt: "",
		},
		{
			name:         "empty prompt",
			prompt:       "",
			systemPrompt: "System",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prompt := LLMPrompt{
				Prompt:       tt.prompt,
				SystemPrompt: tt.systemPrompt,
			}

			if prompt.Prompt != tt.prompt {
				t.Errorf("expected Prompt '%s', got '%s'", tt.prompt, prompt.Prompt)
			}

			if prompt.SystemPrompt != tt.systemPrompt {
				t.Errorf("expected SystemPrompt '%s', got '%s'", tt.systemPrompt, prompt.SystemPrompt)
			}
		})
	}
}

func TestLLMResponse(t *testing.T) {
	tests := []struct {
		name                string
		response            string
		err                 error
		validationResponses map[string]string
	}{
		{
			name:                "successful response",
			response:            "Test response",
			err:                 nil,
			validationResponses: map[string]string{},
		},
		{
			name:                "response with validation",
			response:            "Test",
			err:                 nil,
			validationResponses: map[string]string{"input": "validated"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := LLMResponse{
				Response:            tt.response,
				Error:               tt.err,
				ValidationResponses: tt.validationResponses,
			}

			if resp.Response != tt.response {
				t.Errorf("expected Response '%s', got '%s'", tt.response, resp.Response)
			}

			if resp.Error != tt.err {
				t.Errorf("expected Error %v, got %v", tt.err, resp.Error)
			}

			if len(resp.ValidationResponses) != len(tt.validationResponses) {
				t.Errorf("expected %d validation responses, got %d",
					len(tt.validationResponses), len(resp.ValidationResponses))
			}
		})
	}
}

func TestChatMessage(t *testing.T) {
	tests := []struct {
		name    string
		role    string
		content string
	}{
		{"user message", "user", "Hello"},
		{"assistant message", "assistant", "Hi there!"},
		{"system message", "system", "You are helpful"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := ChatMessage{
				Role:    tt.role,
				Content: tt.content,
			}

			if msg.Role != tt.role {
				t.Errorf("expected Role '%s', got '%s'", tt.role, msg.Role)
			}

			if msg.Content != tt.content {
				t.Errorf("expected Content '%s', got '%s'", tt.content, msg.Content)
			}
		})
	}
}

func TestChatHistory(t *testing.T) {
	history := ChatHistory{
		{Role: "system", Content: "You are helpful"},
		{Role: "user", Content: "Hello"},
		{Role: "assistant", Content: "Hi there!"},
	}

	if len(history) != 3 {
		t.Errorf("expected history length 3, got %d", len(history))
	}

	if history[0].Role != "system" {
		t.Errorf("expected first message role 'system', got '%s'", history[0].Role)
	}

	if history[1].Role != "user" {
		t.Errorf("expected second message role 'user', got '%s'", history[1].Role)
	}

	if history[2].Role != "assistant" {
		t.Errorf("expected third message role 'assistant', got '%s'", history[2].Role)
	}

	// Test appending
	history = append(history, ChatMessage{Role: "user", Content: "Another message"})
	if len(history) != 4 {
		t.Errorf("expected history length 4 after append, got %d", len(history))
	}
}

func TestChatHistory_Empty(t *testing.T) {
	history := ChatHistory{}

	if len(history) != 0 {
		t.Errorf("expected empty history, got length %d", len(history))
	}

	// Test that it's safe to iterate
	for range history {
		t.Error("should not iterate over empty history")
	}
}

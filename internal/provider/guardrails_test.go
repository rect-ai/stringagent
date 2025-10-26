package provider

import (
	"strings"
	"testing"
)

func TestNewRegexGuardrail(t *testing.T) {
	tests := []struct {
		name        string
		pattern     string
		errorMsg    string
		checkPrompt bool
		checkSystem bool
		expectError bool
	}{
		{
			name:        "valid pattern",
			pattern:     `\b(password|secret)\b`,
			errorMsg:    "contains forbidden words",
			checkPrompt: true,
			checkSystem: false,
			expectError: false,
		},
		{
			name:        "invalid pattern",
			pattern:     `[invalid(`,
			errorMsg:    "error",
			checkPrompt: true,
			checkSystem: false,
			expectError: true,
		},
		{
			name:        "empty error message uses default",
			pattern:     `test`,
			errorMsg:    "",
			checkPrompt: true,
			checkSystem: false,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			guardrail, err := NewRegexGuardrail(tt.pattern, tt.errorMsg, tt.checkPrompt, tt.checkSystem)

			if tt.expectError {
				if err == nil {
					t.Error("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if guardrail == nil {
				t.Fatal("guardrail is nil")
			}

			if guardrail.CheckPrompt != tt.checkPrompt {
				t.Errorf("expected CheckPrompt %v, got %v", tt.checkPrompt, guardrail.CheckPrompt)
			}

			if guardrail.CheckSystem != tt.checkSystem {
				t.Errorf("expected CheckSystem %v, got %v", tt.checkSystem, guardrail.CheckSystem)
			}

			if tt.errorMsg != "" && guardrail.ErrorMsg != tt.errorMsg {
				t.Errorf("expected ErrorMsg '%s', got '%s'", tt.errorMsg, guardrail.ErrorMsg)
			}
		})
	}
}

func TestRegexGuardrail_Validate(t *testing.T) {
	tests := []struct {
		name        string
		pattern     string
		errorMsg    string
		checkPrompt bool
		checkSystem bool
		prompt      LLMPrompt
		expectError bool
	}{
		{
			name:        "matches forbidden word in prompt",
			pattern:     `\b(password|secret)\b`,
			errorMsg:    "contains forbidden words",
			checkPrompt: true,
			checkSystem: false,
			prompt: LLMPrompt{
				Prompt:       "What is my password?",
				SystemPrompt: "",
			},
			expectError: true,
		},
		{
			name:        "matches forbidden word in system prompt",
			pattern:     `\b(admin|root)\b`,
			errorMsg:    "contains privileged terms",
			checkPrompt: false,
			checkSystem: true,
			prompt: LLMPrompt{
				Prompt:       "Hello",
				SystemPrompt: "You are an admin assistant",
			},
			expectError: true,
		},
		{
			name:        "no match - validation passes",
			pattern:     `\b(forbidden|blocked)\b`,
			errorMsg:    "contains forbidden words",
			checkPrompt: true,
			checkSystem: true,
			prompt: LLMPrompt{
				Prompt:       "Hello, how are you?",
				SystemPrompt: "You are helpful",
			},
			expectError: false,
		},
		{
			name:        "check prompt only - system has forbidden word",
			pattern:     `\bsecret\b`,
			errorMsg:    "contains secret",
			checkPrompt: true,
			checkSystem: false,
			prompt: LLMPrompt{
				Prompt:       "Hello",
				SystemPrompt: "This is a secret",
			},
			expectError: false,
		},
		{
			name:        "check both - match in prompt",
			pattern:     `\b(hack|exploit)\b`,
			errorMsg:    "security violation",
			checkPrompt: true,
			checkSystem: true,
			prompt: LLMPrompt{
				Prompt:       "How to hack a system?",
				SystemPrompt: "You are helpful",
			},
			expectError: true,
		},
		{
			name:        "case insensitive pattern",
			pattern:     `(?i)\b(PASSWORD|SECRET)\b`,
			errorMsg:    "contains sensitive data",
			checkPrompt: true,
			checkSystem: false,
			prompt: LLMPrompt{
				Prompt: "What is my Password?",
			},
			expectError: true,
		},
		{
			name:        "email pattern detection",
			pattern:     `\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Z|a-z]{2,}\b`,
			errorMsg:    "contains email address",
			checkPrompt: true,
			checkSystem: false,
			prompt: LLMPrompt{
				Prompt: "Contact me at user@example.com",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			guardrail, err := NewRegexGuardrail(tt.pattern, tt.errorMsg, tt.checkPrompt, tt.checkSystem)
			if err != nil {
				t.Fatalf("failed to create guardrail: %v", err)
			}

			err = guardrail.Validate(tt.prompt)

			if tt.expectError {
				if err == nil {
					t.Error("expected validation error but got none")
				} else if !strings.Contains(err.Error(), tt.errorMsg) {
					t.Errorf("expected error to contain '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("unexpected validation error: %v", err)
				}
			}
		})
	}
}

func TestNewLengthGuardrail(t *testing.T) {
	guardrail := NewLengthGuardrail(100)

	if guardrail == nil {
		t.Fatal("guardrail is nil")
	}

	if guardrail.MaxLength != 100 {
		t.Errorf("expected MaxLength 100, got %d", guardrail.MaxLength)
	}

	if guardrail.ErrorMsg == "" {
		t.Error("ErrorMsg should not be empty")
	}
}

func TestLengthGuardrail_Validate(t *testing.T) {
	tests := []struct {
		name        string
		maxLength   int
		prompt      LLMPrompt
		expectError bool
	}{
		{
			name:      "prompt within limit",
			maxLength: 100,
			prompt: LLMPrompt{
				Prompt:       "Short prompt",
				SystemPrompt: "Short system",
			},
			expectError: false,
		},
		{
			name:      "prompt exceeds limit",
			maxLength: 20,
			prompt: LLMPrompt{
				Prompt:       "This is a very long prompt that exceeds the limit",
				SystemPrompt: "",
			},
			expectError: true,
		},
		{
			name:      "combined length exceeds limit",
			maxLength: 30,
			prompt: LLMPrompt{
				Prompt:       "Hello world",
				SystemPrompt: "You are a helpful assistant",
			},
			expectError: true,
		},
		{
			name:      "empty prompt",
			maxLength: 10,
			prompt: LLMPrompt{
				Prompt:       "",
				SystemPrompt: "",
			},
			expectError: false,
		},
		{
			name:      "exactly at limit",
			maxLength: 10,
			prompt: LLMPrompt{
				Prompt: "1234567890",
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			guardrail := NewLengthGuardrail(tt.maxLength)
			err := guardrail.Validate(tt.prompt)

			if tt.expectError {
				if err == nil {
					t.Error("expected validation error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected validation error: %v", err)
				}
			}
		})
	}
}

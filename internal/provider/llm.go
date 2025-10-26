package provider

import "context"

type LLMPrompt struct {
	Prompt       string
	SystemPrompt string
}

type LLMResponse struct {
	Response            string
	Error               error
	ValidationResponses map[string]string
}

type ChatMessage struct {
	Role    string // "user", "assistant", "system"
	Content string
}

type ChatHistory []ChatMessage

// Guardrail is an interface for LLM providers that enforce a set of rules on the input prompt and output
type Guardrail interface {
	Validate(prompt LLMPrompt) error
}

// LLMProvider is an interface for LLM providers
type LLMProvider interface {
	Info() string
	Generate(ctx context.Context, prompt LLMPrompt) (LLMResponse, error)
	Chat(ctx context.Context, messages ChatHistory) (LLMResponse, error)
	AddInputGuardrail(guardrail Guardrail)
	AddOutputGuardrail(guardrail Guardrail)
}

// ChatSession manages a stateful chat conversation
type ChatSession interface {
	SendMessage(ctx context.Context, message string) (string, error)
	GetHistory() ChatHistory
	ClearHistory()
	SetSystemPrompt(prompt string)
}

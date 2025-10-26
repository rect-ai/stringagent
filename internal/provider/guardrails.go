package provider

import (
	"fmt"
	"regexp"
)

// RegexGuardrail validates prompts against a regex pattern
// If the pattern matches, it returns an error
type RegexGuardrail struct {
	Pattern     *regexp.Regexp
	ErrorMsg    string
	CheckPrompt bool // If true, checks the Prompt field
	CheckSystem bool // If true, checks the SystemPrompt field
}

// NewRegexGuardrail creates a new regex guardrail
func NewRegexGuardrail(pattern string, errorMsg string, checkPrompt, checkSystem bool) (*RegexGuardrail, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid regex pattern: %w", err)
	}

	if errorMsg == "" {
		errorMsg = fmt.Sprintf("content matches forbidden pattern: %s", pattern)
	}

	return &RegexGuardrail{
		Pattern:     re,
		ErrorMsg:    errorMsg,
		CheckPrompt: checkPrompt,
		CheckSystem: checkSystem,
	}, nil
}

// Validate checks if the prompt matches the forbidden pattern
func (r *RegexGuardrail) Validate(prompt LLMPrompt) error {
	if r.CheckPrompt && r.Pattern.MatchString(prompt.Prompt) {
		return fmt.Errorf("%s", r.ErrorMsg)
	}

	if r.CheckSystem && r.Pattern.MatchString(prompt.SystemPrompt) {
		return fmt.Errorf("%s", r.ErrorMsg)
	}

	return nil
}

// LengthGuardrail validates prompt length
type LengthGuardrail struct {
	MaxLength int
	ErrorMsg  string
}

// NewLengthGuardrail creates a new length guardrail
func NewLengthGuardrail(maxLength int) *LengthGuardrail {
	return &LengthGuardrail{
		MaxLength: maxLength,
		ErrorMsg:  fmt.Sprintf("prompt exceeds maximum length of %d characters", maxLength),
	}
}

// Validate checks if the prompt exceeds the maximum length
func (l *LengthGuardrail) Validate(prompt LLMPrompt) error {
	totalLength := len(prompt.Prompt) + len(prompt.SystemPrompt)
	if totalLength > l.MaxLength {
		return fmt.Errorf("%s", l.ErrorMsg)
	}
	return nil
}

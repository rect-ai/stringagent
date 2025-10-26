package main

import (
	"context"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"stringagent/internal/provider"
	"stringagent/internal/ui"
)

var (
	// Global flags
	providerType string
	model        string
	systemPrompt string
	temperature  float64
	topP         float64
	maxTokens    int
	ollamaURL    string

	// Command-specific flags
	promptText string
)

var rootCmd = &cobra.Command{
	Use:   "stringagent",
	Short: "StringAgent - An LLM CLI tool",
	Long:  `StringAgent is a CLI tool for interacting with various LLM providers like Ollama, OpenAI, and more.`,
}

var promptCmd = &cobra.Command{
	Use:   "prompt",
	Short: "Send a one-off prompt to the LLM",
	Long:  `Send a single prompt to the LLM and receive a response.`,
	RunE:  runPrompt,
}

var chatCmd = &cobra.Command{
	Use:   "chat",
	Short: "Start an interactive chat session",
	Long:  `Start an interactive chat session with the LLM using a beautiful terminal UI.`,
	RunE:  runChat,
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringVarP(&providerType, "provider", "p", "", "LLM provider (required: ollama)")
	rootCmd.PersistentFlags().StringVarP(&model, "model", "m", "", "Model to use (required)")
	rootCmd.PersistentFlags().StringVarP(&systemPrompt, "system-prompt", "s", "", "System prompt (optional)")
	rootCmd.PersistentFlags().Float64Var(&temperature, "temperature", 0.7, "Temperature for generation")
	rootCmd.PersistentFlags().Float64Var(&topP, "top-p", 0.9, "Top-p for generation")
	rootCmd.PersistentFlags().IntVar(&maxTokens, "max-tokens", 2048, "Maximum tokens to generate")

	// Ollama-specific flags
	rootCmd.PersistentFlags().StringVar(&ollamaURL, "ollama-url", "http://localhost:11434", "Ollama server URL")

	// Mark required flags
	rootCmd.MarkPersistentFlagRequired("provider")
	rootCmd.MarkPersistentFlagRequired("model")

	// Prompt command flags
	promptCmd.Flags().StringVar(&promptText, "prompt", "", "Prompt text to send (required)")
	promptCmd.MarkFlagRequired("prompt")

	// Add commands to root
	rootCmd.AddCommand(promptCmd)
	rootCmd.AddCommand(chatCmd)
}

func createProvider() (provider.LLMProvider, error) {
	config := provider.ProviderConfig{
		Type:        providerType,
		Model:       model,
		Temperature: float32(temperature),
		TopP:        float32(topP),
		MaxTokens:   maxTokens,
		BaseURL:     ollamaURL,
	}

	return provider.NewProvider(config)
}

func runPrompt(cmd *cobra.Command, args []string) error {
	// Create provider
	llmProvider, err := createProvider()
	if err != nil {
		return fmt.Errorf("failed to create provider: %w", err)
	}

	// Create prompt
	prompt := provider.LLMPrompt{
		Prompt:       promptText,
		SystemPrompt: systemPrompt,
	}

	// Generate response
	ctx := context.Background()
	response, err := llmProvider.Generate(ctx, prompt)
	if err != nil {
		return fmt.Errorf("failed to generate response: %w", err)
	}

	// Handle validation errors
	if response.Error != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", response.Error)
		if len(response.ValidationResponses) > 0 {
			fmt.Fprintf(os.Stderr, "Validation errors:\n")
			for k, v := range response.ValidationResponses {
				fmt.Fprintf(os.Stderr, "  %s: %s\n", k, v)
			}
		}
		return response.Error
	}

	// Print response
	fmt.Println(response.Response)

	return nil
}

func runChat(cmd *cobra.Command, args []string) error {
	// Create provider
	llmProvider, err := createProvider()
	if err != nil {
		return fmt.Errorf("failed to create provider: %w", err)
	}

	// Create chat UI
	chatModel := ui.NewChatModel(llmProvider, systemPrompt)

	// Run the program
	p := tea.NewProgram(
		chatModel,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		return fmt.Errorf("error running chat: %w", err)
	}

	return nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

# StringAgent

StringAgent is a powerful and extensible CLI tool for interacting with various Large Language Model (LLM) providers. It features both one-off prompt execution and an interactive chat interface with a beautiful terminal UI styled with the Dracula theme.

## Features

- 🤖 **Multiple Provider Support**: Extensible architecture supporting multiple LLM providers (currently Ollama)
- 💬 **Interactive Chat**: Beautiful TUI (Terminal User Interface) with Bubble Tea
- 🎨 **Dracula Theme**: Eye-friendly dark theme for extended usage
- 🛡️ **Guardrails**: Input and output validation system for safe LLM interactions
- ⚙️ **Configurable**: Fine-tune temperature, top-p, and max tokens
- 📝 **One-off Prompts**: Quick single-shot queries from the command line
- 💾 **Chat History**: Maintains conversation context throughout the session

## Installation

### Prerequisites

- Go 1.25 or later
- Ollama installed and running (for Ollama provider)

### Build from Source

``` bash
    git clone <repository-url>
    cd stringagent
    go build -o stringagent
```

### Install
``` bash
    go install
``` 

## Quick Start

### One-off Prompt

Send a single prompt and get a response:

``` bash
    stringagent prompt --provider ollama --model llama2 --prompt "What is the capital of France?"
``` 

### Interactive Chat

Start an interactive chat session:
``` bash
    stringagent chat --provider ollama --model llama2
``` 

## Usage

### Commands

#### `prompt` - One-off Prompt Execution

Send a single prompt to the LLM and receive a response.
``` bash
    stringagent prompt [flags]
``` 

**Required Flags:**
- `--provider, -p`: LLM provider (currently: `ollama`)
- `--model, -m`: Model to use (e.g., `llama2`, `mistral`, `codellama`)
- `--prompt`: The prompt text to send

**Optional Flags:**
- `--system-prompt, -s`: System prompt to guide the model's behavior
- `--temperature`: Sampling temperature (default: 0.7, range: 0.0-2.0)
- `--top-p`: Top-p sampling (default: 0.9, range: 0.0-1.0)
- `--max-tokens`: Maximum tokens to generate (default: 2048)
- `--ollama-url`: Ollama server URL (default: `http://localhost:11434`)

**Example:**
``` bash
    stringagent prompt
    --provider ollama
    --model llama2
    --prompt "Explain quantum computing in simple terms"
    --system-prompt "You are a helpful science educator"
    --temperature 0.8
```

#### `chat` - Interactive Chat Session

Start an interactive chat session with a beautiful TUI.
``` bash
    stringagent chat [flags]
``` 

**Required Flags:**
- `--provider, -p`: LLM provider (currently: `ollama`)
- `--model, -m`: Model to use

**Optional Flags:**
- `--system-prompt, -s`: Initial system prompt
- `--temperature`: Sampling temperature (default: 0.7)
- `--top-p`: Top-p sampling (default: 0.9)
- `--max-tokens`: Maximum tokens to generate (default: 2048)
- `--ollama-url`: Ollama server URL (default: `http://localhost:11434`)

**Example:**
``` bash
    stringagent chat
    --provider ollama
    --model mistral
    --system-prompt "You are a helpful coding assistant"
    --temperature 0.7
```

### Chat Commands

While in the interactive chat, you can use these commands:

- `/clear` - Clear the chat history
- `/system <prompt>` - Set or update the system prompt
- `/exit` or `/quit` - Exit the chat session
- `/save` - Save chat history (placeholder for future implementation)
- `Ctrl+C` or `Esc` - Exit the chat session

### Chat Interface Features

- **Scrollable History**: View your entire conversation
- **Visual Indicators**:
    - 👤 **You** (Cyan) - User messages
    - 🤖 **Assistant** (Green) - AI responses
    - ⚙️ **System** (Yellow) - System messages
- **Real-time Responses**: See responses as they're generated
- **Error Handling**: Clear error messages with validation feedback

## Configuration Examples

### Basic Usage

``` bash
# Simple prompt
    stringagent prompt -p ollama -m llama2 --prompt "Hello, world!"
````

``` bash
# Interactive chat
    stringagent chat -p ollama -m llama2
```

### Advanced Configuration
``` bash
# Creative writing with higher temperature
    stringagent chat \
      -p ollama \
      -m llama2 \
      --temperature 1.2 \
      --max-tokens 4096 \
      --system-prompt "You are a creative writing assistant"
    
    # Precise technical responses with lower temperature
    stringagent prompt \
      -p ollama \
      -m codellama \
      --temperature 0.3 \
      --prompt "Write a function to reverse a linked list in Go"
```

### Remote Ollama Server
``` bash
    stringagent chat \
    -p ollama \
    -m llama2 \
    --ollama-url http://192.168.1.100:11434
```
## Developer Guide
### Project Structure
```
stringagent/
├── internal/
│   ├── agent/          # Future: Agent implementations
│   ├── memory/         # Future: Memory/context management
│   ├── provider/       # LLM provider implementations
│   │   ├── llm.go      # Core interfaces and types
│   │   ├── factory.go  # Provider factory
│   │   └── ollama.go   # Ollama provider implementation
│   └── ui/             # Terminal UI components
│       └── chat.go     # Chat interface using Bubble Tea
├── main.go             # CLI entry point with Cobra
└── go.mod              # Go module definition
```

### Core Interfaces
`LLMProvider` 

The main interface that all LLM providers must implement:

``` go
type LLMProvider interface {
    Info() string
    Generate(ctx context.Context, prompt LLMPrompt) (LLMResponse, error)
    Chat(ctx context.Context, messages ChatHistory) (LLMResponse, error)
    AddInputGuardrail(guardrail Guardrail)
    AddOutputGuardrail(guardrail Guardrail)
}
```

`Guardrail`

Interface for input/output validation:
``` go
type Guardrail interface {
    Validate(prompt LLMPrompt) error
}
```

### Adding a New Provider
To add support for a new LLM provider (e.g., OpenAI, Anthropic, Azure OpenAI):

1. Create a new provider file in internal/provider/:
``` go
// internal/provider/openai.go
package provider

import (
    "context"
    "fmt"
)

type OpenAIProvider struct {
    apiKey          string
    model           string
    inputGuardrails []Guardrail
    outputGuardrails []Guardrail
    temperature     float32
    topP            float32
    maxTokens       int
}

type OpenAIConfig struct {
    APIKey      string
    Model       string
    Temperature float32
    TopP        float32
    MaxTokens   int
}

func NewOpenAIProvider(config OpenAIConfig) (*OpenAIProvider, error) {
    // Implementation
}

func (o *OpenAIProvider) Info() string {
    return fmt.Sprintf("OpenAI Provider (Model: %s)", o.model)
}

func (o *OpenAIProvider) Generate(ctx context.Context, prompt LLMPrompt) (LLMResponse, error) {
    // Implementation
}

func (o *OpenAIProvider) Chat(ctx context.Context, messages ChatHistory) (LLMResponse, error) {
    // Implementation
}

func (o *OpenAIProvider) AddInputGuardrail(guardrail Guardrail) {
    o.inputGuardrails = append(o.inputGuardrails, guardrail)
}

func (o *OpenAIProvider) AddOutputGuardrail(guardrail Guardrail) {
    o.outputGuardrails = append(o.outputGuardrails, guardrail)
}
```

2. Update the factory in internal/provider/factory.go:

``` go
func NewProvider(config ProviderConfig) (LLMProvider, error) {
    switch strings.ToLower(config.Type) {
    case "ollama":
        // Existing Ollama code
    case "openai":
        openaiConfig := OpenAIConfig{
            APIKey:      config.APIKey, // Add this to ProviderConfig
            Model:       config.Model,
            Temperature: config.Temperature,
            TopP:        config.TopP,
            MaxTokens:   config.MaxTokens,
        }
        return NewOpenAIProvider(openaiConfig)
    default:
        return nil, fmt.Errorf("unsupported provider type: %s", config.Type)
    }
}
```

3. Add provider-specific flags in main.go:
``` go
    // Add to init() function
    rootCmd.PersistentFlags().StringVar(&openaiAPIKey, "openai-api-key", "", "OpenAI API key")
```

4. Update ProviderConfig struct in internal/provider/factory.go:
``` go
type ProviderConfig struct {
    Type        string
    Model       string
    Temperature float32
    TopP        float32
    MaxTokens   int
    BaseURL     string  // For Ollama
    APIKey      string  // For OpenAI, etc.
}
```

5. Implementing Guardrails
Create custom guardrails to validate inputs and outputs:
``` go
// Example: Content length guardrail
type LengthGuardrail struct {
    MaxLength int
}

func (g *LengthGuardrail) Validate(prompt LLMPrompt) error {
    if len(prompt.Prompt) > g.MaxLength {
        return fmt.Errorf("prompt exceeds maximum length of %d characters", g.MaxLength)
    }
    return nil
}

// Usage
provider := // ... create provider
provider.AddInputGuardrail(&LengthGuardrail{MaxLength: 10000})
```

6. Extending the Chat UI
The chat UI is built with Bubble Tea. To add features:
Add new message types for asynchronous operations
Extend the ChatModel struct with new fields
Update the Update() method to handle new message types
Modify the View() method to render new UI elements
Example - Adding a typing indicator:
``` go
type typingMsg struct{}

func (m ChatModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case typingMsg:
        m.typing = true
        // Update UI
    }
        // ... rest of implementation
    }
```

7. Testing
Create tests for your provider implementations:
``` go
// internal/provider/openai_test.go
package provider

import (
    "context"
    "testing"
)

func TestOpenAIProvider_Generate(t *testing.T) {
    config := OpenAIConfig{
        APIKey: "test-key",
        Model:  "gpt-4",
    }
    
    provider, err := NewOpenAIProvider(config)
    if err != nil {
        t.Fatalf("failed to create provider: %v", err)
    }
    
    prompt := LLMPrompt{
        Prompt: "Hello",
    }
    
    resp, err := provider.Generate(context.Background(), prompt)
    // ... assertions
}
```

## Dependencies
- Cobra - CLI framework
- Bubble Tea - TUI framework
- Lipgloss - Style definitions for TUI
- Ollama Go SDK - Ollama API client

## Roadmap
- OpenAI provider support
- Anthropic (Claude) provider support
- Azure OpenAI provider support
- Chat history persistence (/save command)
- Configuration file support
- Streaming responses in chat
- Multi-turn conversation export
- Custom guardrail plugins
- Agent capabilities
- Memory/context management
 
## Contributing
- Contributions are welcome! Please follow these steps:
- Fork the repository
- Create a feature branch (git checkout -b feature/amazing-feature)
- Commit your changes (git commit -m 'Add amazing feature')
- Push to the branch (git push origin feature/amazing-feature)
- Open a Pull Request

## License
[Add your license here]

## Support
For issues, questions, or contributions, please open an issue on GitHub.```

## Acknowledgments
- Ollama - Local LLM runtime
- Charm - Beautiful TUI components
- Cobra - Modern CLI framework

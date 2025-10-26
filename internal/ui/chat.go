package ui

import (
	"context"
	"fmt"
	"strings"

	"stringagent/internal/provider"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Dracula theme colors
var (
	draculaBackground = lipgloss.Color("#282a36")
	draculaForeground = lipgloss.Color("#f8f8f2")
	draculaComment    = lipgloss.Color("#6272a4")
	draculaCyan       = lipgloss.Color("#8be9fd")
	draculaGreen      = lipgloss.Color("#50fa7b")
	draculaOrange     = lipgloss.Color("#ffb86c")
	draculaPink       = lipgloss.Color("#ff79c6")
	draculaPurple     = lipgloss.Color("#bd93f9")
	draculaRed        = lipgloss.Color("#ff5555")
	draculaYellow     = lipgloss.Color("#f1fa8c")
)

var (
	userStyle = lipgloss.NewStyle().
			Foreground(draculaCyan).
			Bold(true)

	assistantStyle = lipgloss.NewStyle().
			Foreground(draculaGreen).
			Bold(true)

	systemStyle = lipgloss.NewStyle().
			Foreground(draculaYellow).
			Bold(true)

	errorStyle = lipgloss.NewStyle().
			Foreground(draculaRed).
			Bold(true)

	messageContentStyle = lipgloss.NewStyle().
				Foreground(draculaForeground)

	infoStyle = lipgloss.NewStyle().
			Foreground(draculaComment).
			Italic(true)

	commandStyle = lipgloss.NewStyle().
			Foreground(draculaPurple)

	borderStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(draculaPurple)

	helpStyle = lipgloss.NewStyle().
			Foreground(draculaComment)
)

type ChatModel struct {
	provider     provider.LLMProvider
	history      provider.ChatHistory
	viewport     viewport.Model
	textarea     textarea.Model
	systemPrompt string
	ready        bool
	err          error
	waiting      bool
	width        int
	height       int
}

type responseMsg struct {
	response provider.LLMResponse
	err      error
}

type updateViewportMsg struct{}

func NewChatModel(llmProvider provider.LLMProvider, systemPrompt string) ChatModel {
	ta := textarea.New()
	ta.Placeholder = "Type your message... (Press Enter to send, Ctrl+C to quit)"
	ta.Focus()
	ta.Prompt = "┃ "
	ta.CharLimit = 4000
	ta.SetWidth(80)
	ta.SetHeight(3)

	// Style the textarea with Dracula theme
	ta.FocusedStyle.CursorLine = lipgloss.NewStyle().Background(draculaComment)
	ta.FocusedStyle.Base = lipgloss.NewStyle().Foreground(draculaForeground)
	ta.FocusedStyle.Prompt = lipgloss.NewStyle().Foreground(draculaPink)
	ta.BlurredStyle.Base = lipgloss.NewStyle().Foreground(draculaComment)

	vp := viewport.New(80, 20)
	vp.SetContent("")

	history := provider.ChatHistory{}
	if systemPrompt != "" {
		history = append(history, provider.ChatMessage{
			Role:    "system",
			Content: systemPrompt,
		})
	}

	return ChatModel{
		provider:     llmProvider,
		history:      history,
		viewport:     vp,
		textarea:     ta,
		systemPrompt: systemPrompt,
		ready:        false,
		waiting:      false,
	}
}

func (m ChatModel) Init() tea.Cmd {
	return textarea.Blink
}

func (m ChatModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		tiCmd tea.Cmd
		vpCmd tea.Cmd
	)

	m.textarea, tiCmd = m.textarea.Update(msg)
	m.viewport, vpCmd = m.viewport.Update(msg)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		if !m.ready {
			m.viewport = viewport.New(msg.Width, msg.Height-10)
			m.viewport.SetContent(m.renderWelcome())
			m.ready = true
		} else {
			m.viewport.Width = msg.Width
			m.viewport.Height = msg.Height - 10
			m.viewport.SetContent(m.renderHistory())
		}

		m.textarea.SetWidth(msg.Width - 4)

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit

		case tea.KeyEnter:
			if m.waiting {
				return m, nil
			}

			input := strings.TrimSpace(m.textarea.Value())
			if input == "" {
				return m, nil
			}

			// Handle commands
			if strings.HasPrefix(input, "/") {
				return m, m.handleCommand(input)
			}

			// Add user message to history
			m.history = append(m.history, provider.ChatMessage{
				Role:    "user",
				Content: input,
			})

			m.textarea.Reset()
			m.viewport.SetContent(m.renderHistory())
			m.viewport.GotoBottom()
			m.waiting = true

			return m, m.sendMessage()
		}

	case responseMsg:
		m.waiting = false
		if msg.err != nil {
			m.err = msg.err
		} else if msg.response.Error != nil {
			m.err = msg.response.Error
		} else {
			// Add assistant response to history
			m.history = append(m.history, provider.ChatMessage{
				Role:    "assistant",
				Content: msg.response.Response,
			})
			m.err = nil
		}

		m.viewport.SetContent(m.renderHistory())
		m.viewport.GotoBottom()
	}

	return m, tea.Batch(tiCmd, vpCmd)
}

func (m ChatModel) View() string {
	if !m.ready {
		return "\n  Initializing..."
	}

	help := helpStyle.Render("Commands: /clear /system <prompt> /save /exit | Ctrl+C to quit")

	viewportView := borderStyle.Render(m.viewport.View())
	textareaView := m.textarea.View()

	statusLine := ""
	if m.waiting {
		statusLine = infoStyle.Render("\n  ⏳ Waiting for response...")
	} else if m.err != nil {
		statusLine = "\n  " + errorStyle.Render(fmt.Sprintf("Error: %v", m.err))
	}

	return fmt.Sprintf(
		"%s\n\n%s%s\n\n%s",
		viewportView,
		textareaView,
		statusLine,
		help,
	)
}

func (m ChatModel) renderWelcome() string {
	welcome := fmt.Sprintf(
		"%s\n\n%s\n\n%s",
		systemStyle.Render("🤖 Welcome to StringAgent Chat!"),
		infoStyle.Render(fmt.Sprintf("Using: %s", m.provider.Info())),
		infoStyle.Render("Type your message and press Enter to start chatting..."),
	)
	return welcome
}

func (m ChatModel) renderHistory() string {
	var sb strings.Builder

	// Render welcome header
	sb.WriteString(m.renderWelcome())
	sb.WriteString("\n\n")
	sb.WriteString(strings.Repeat("─", m.viewport.Width))
	sb.WriteString("\n\n")

	// Render messages (skip system messages in display)
	for _, msg := range m.history {
		if msg.Role == "system" {
			continue
		}

		var roleStyle lipgloss.Style
		var rolePrefix string

		switch msg.Role {
		case "user":
			roleStyle = userStyle
			rolePrefix = "👤 You"
		case "assistant":
			roleStyle = assistantStyle
			rolePrefix = "🤖 Assistant"
		default:
			roleStyle = systemStyle
			rolePrefix = "⚙️  System"
		}

		sb.WriteString(roleStyle.Render(rolePrefix))
		sb.WriteString("\n")
		sb.WriteString(messageContentStyle.Render(msg.Content))
		sb.WriteString("\n\n")
	}

	return sb.String()
}

func (m ChatModel) sendMessage() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		resp, err := m.provider.Chat(ctx, m.history)
		return responseMsg{response: resp, err: err}
	}
}

func updateViewport() tea.Msg {
	return updateViewportMsg{}
}

func (m *ChatModel) handleCommand(input string) tea.Cmd {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return nil
	}

	command := parts[0]

	switch command {
	case "/clear":
		m.history = provider.ChatHistory{}
		if m.systemPrompt != "" {
			m.history = append(m.history, provider.ChatMessage{
				Role:    "system",
				Content: m.systemPrompt,
			})
		}
		m.textarea.Reset()
		m.err = nil
		return updateViewport

	case "/system":
		if len(parts) < 2 {
			m.err = fmt.Errorf("usage: /system <prompt>")
			m.textarea.Reset()
			return nil
		}
		systemPrompt := strings.TrimSpace(strings.TrimPrefix(input, "/system"))
		m.systemPrompt = systemPrompt

		// Update or add system message
		found := false
		for i, msg := range m.history {
			if msg.Role == "system" {
				m.history[i].Content = systemPrompt
				found = true
				break
			}
		}
		if !found {
			m.history = append(provider.ChatHistory{
				{Role: "system", Content: systemPrompt},
			}, m.history...)
		}

		m.textarea.Reset()
		m.err = nil
		return updateViewport

	case "/exit", "/quit":
		return tea.Quit

	case "/save":
		// Placeholder for future implementation
		m.err = fmt.Errorf("save functionality not yet implemented")
		m.textarea.Reset()
		return nil

	default:
		m.err = fmt.Errorf("unknown command: %s", command)
		m.textarea.Reset()
		return nil
	}
}

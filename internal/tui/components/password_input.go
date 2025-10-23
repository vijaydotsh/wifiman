package components

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
	"github.com/vijayrai98/wifiman/internal/iwd"
)

// ConnectToNetworkMsg is emitted when connecting to a network
type ConnectToNetworkMsg struct {
	Network    *iwd.Network
	Passphrase string
}

// CancelPasswordMsg is emitted when password input is cancelled
type CancelPasswordMsg struct{}

// PasswordInputModel represents the password input component
type PasswordInputModel struct {
	textinput textinput.Model
	network   *iwd.Network
	focused   bool
	
	// Styles
	style       lipgloss.Style
	promptStyle lipgloss.Style
	errorStyle  lipgloss.Style
}

// NewPasswordInputModel creates a new password input model
func NewPasswordInputModel() PasswordInputModel {
	ti := textinput.New()
	ti.Placeholder = "Enter password"
	ti.EchoMode = textinput.EchoPassword
	ti.Focus()

	style := lipgloss.NewStyle().
		Margin(1, 2).
		MaxWidth(60)
	
	promptStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4")).
		MarginBottom(1)

	errorStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FF5F56")).
		MarginTop(1)

	return PasswordInputModel{
		textinput:  ti,
		focused:    true,
		style:      style,
		promptStyle: promptStyle,
		errorStyle: errorStyle,
	}
}

// SetNetwork sets the network for password input
func (m *PasswordInputModel) SetNetwork(network *iwd.Network) {
	m.network = network
}

// Reset resets the password input
func (m *PasswordInputModel) Reset() {
	m.textinput.Reset()
	m.textinput.Focus()
	m.focused = true
}

// Update handles update messages
func (m PasswordInputModel) Update(msg tea.Msg) (PasswordInputModel, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	m.textinput, cmd = m.textinput.Update(msg)
	cmds = append(cmds, cmd)

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter:
			if m.textinput.Value() != "" {
				return m, func() tea.Msg {
					return ConnectToNetworkMsg{
						Network:    m.network,
						Passphrase: m.textinput.Value(),
					}
				}
			}
		case tea.KeyEscape, tea.KeyCtrlC:
			return m, func() tea.Msg {
				// Cancel and go back to network list
				m.Reset()
				return CancelPasswordMsg{} // Empty message to trigger view change
			}
		}
	}

	return m, tea.Batch(cmds...)
}

// View renders the password input
func (m PasswordInputModel) View() string {
	var content string
	
	// Prompt
	if m.network != nil {
		prompt := fmt.Sprintf("Enter password for '%s'", m.network.SSID)
		content += m.promptStyle.Render(prompt) + "\n"
	}
	
	// Password input field
	content += m.textinput.View() + "\n"
	
	// Instructions
	instructions := "Enter: Connect | ESC: Cancel"
	content += "\n" + instructions
	
	return m.style.Render(content)
}

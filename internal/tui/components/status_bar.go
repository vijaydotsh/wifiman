package components

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// LoadingMsg indicates loading state
type LoadingMsg struct {
	Loading bool
}

// StationStateMsg indicates station state change
type StationStateMsg struct {
	State string
}

// ConnectedNetworkMsg indicates connected network
type ConnectedNetworkMsg struct {
	SSID string
}

// StatusBarModel represents the status bar component
type StatusBarModel struct {
	lastUpdate      time.Time
	loading         bool
	stationState    string
	connectedNetwork string
	
	// Styles
	style lipgloss.Style
}

// NewStatusBarModel creates a new status bar model
func NewStatusBarModel() StatusBarModel {
	style := lipgloss.NewStyle().
		Background(lipgloss.Color("#1A1A1A")).
		Foreground(lipgloss.Color("#FFFFFF")).
		Bold(true).
		Padding(0, 1).
		Width(80)

	return StatusBarModel{
		lastUpdate:   time.Now(),
		loading:      false,
		stationState: "unknown",
		style:        style,
	}
}

// Update handles update messages
func (m StatusBarModel) Update(msg tea.Msg) (StatusBarModel, tea.Cmd) {
	switch msg := msg.(type) {
	case LoadingMsg:
		m.loading = msg.Loading
	case StationStateMsg:
		m.stationState = msg.State
	case ConnectedNetworkMsg:
		m.connectedNetwork = msg.SSID
	}

	return m, nil
}

// View renders the status bar
func (m StatusBarModel) View() string {
	var content string
	
	// status indicator
	if m.loading {
		content += "🔄 Scanning..."
	} else if m.connectedNetwork != "" {
		content += fmt.Sprintf("📶 Connected to %s", m.connectedNetwork)
	} else {
		content += "Ready"
	}
	
	// station state
	content += fmt.Sprintf(" | Station: %s", m.stationState)
	
	// Add update time
	updateTime := m.lastUpdate.Format("15:04:05")
	content += fmt.Sprintf(" | %s", updateTime)
	
	// Add help info
	helpInfo := "↑↓ Navigate | Enter Connect | r Refresh | d Disconnect | q Quit"
	content += fmt.Sprintf(" | %s", helpInfo)
	
	return m.style.Render(content)
}



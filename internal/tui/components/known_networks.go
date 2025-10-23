package components

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vijayrai98/wifiman/internal/iwd"
)

// KnownNetworksModel represents the known/saved networks component
type KnownNetworksModel struct {
	networks      []*iwd.Network
	selected      int
	height        int
	
	// Styles
	titleStyle    lipgloss.Style
	itemStyle     lipgloss.Style
	selectedStyle lipgloss.Style
	connectedStyle lipgloss.Style
}

// NewKnownNetworksModel creates a new known networks model
func NewKnownNetworksModel() KnownNetworksModel {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4")).
		MarginBottom(1).
		MarginTop(1)
	
	itemStyle := lipgloss.NewStyle().
		PaddingLeft(1).
		PaddingRight(1).
		MarginBottom(0)
	
	selectedStyle := itemStyle.Copy().
		Background(lipgloss.Color("#7D56F4")).
		Foreground(lipgloss.Color("#FFFFFF")).
		Bold(true)
	
	connectedStyle := itemStyle.Copy().
		Foreground(lipgloss.Color("#00FF00"))

	return KnownNetworksModel{
		networks:       []*iwd.Network{},
		selected:       -1,
		height:         15,
		titleStyle:     titleStyle,
		itemStyle:      itemStyle,
		selectedStyle:  selectedStyle,
		connectedStyle: connectedStyle,
	}
}

// SetNetworks updates the list of known networks
func (m *KnownNetworksModel) SetNetworks(networks []*iwd.Network) {
	m.networks = networks
	if len(networks) > 0 && m.selected < 0 {
		m.selected = 0
	} else if len(networks) == 0 {
		m.selected = -1
	}
}

// GetSelected returns the currently selected network
func (m *KnownNetworksModel) GetSelected() *iwd.Network {
	if m.selected < 0 || m.selected >= len(m.networks) {
		return nil
	}
	return m.networks[m.selected]
}

// Update handles update messages
func (m KnownNetworksModel) Update(msg tea.Msg) (KnownNetworksModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.selected > 0 {
				m.selected--
			} else if len(m.networks) > 0 && m.selected == -1 {
				m.selected = 0
			}
		case "down", "j":
			if m.selected < len(m.networks)-1 {
				m.selected++
			}
		case "enter":
			if selected := m.GetSelected(); selected != nil {
				return m, func() tea.Msg {
					return NetworkSelectedMsg{Network: selected}
				}
			}
		case "home", "g":
			if len(m.networks) > 0 {
				m.selected = 0
			}
		case "end", "G":
			if len(m.networks) > 0 {
				m.selected = len(m.networks) - 1
			}
		case "x":
			// Delete/forget network
			if selected := m.GetSelected(); selected != nil {
				return m, func() tea.Msg {
					return ForgetNetworkMsg{Network: selected}
				}
			}
		}
	}

	return m, nil
}

// View renders the known networks list
func (m KnownNetworksModel) View() string {
	var content string
	
	// Title
	title := fmt.Sprintf("Known Networks (%d)", len(m.networks))
	content += m.titleStyle.Render(title) + "\n"

	if len(m.networks) == 0 {
		content += m.itemStyle.Render("No known networks found") + "\n"
		content += "\n" + lipgloss.NewStyle().
			Foreground(lipgloss.Color("#666666")).
			Render("Connect to a network to save it")
		return content
	}

	// Network items
	for i, network := range m.networks {
		item := ""
		
		// Security indicator
		if network.Locked {
			item += "🔒 "
		} else {
			item += "🔓 "
		}
		
		// Network name
		if network.SSID == "" {
			network.SSID = "[Hidden Network]"
		}
		item += network.SSID
		
		// Connection status
		if network.Connected {
			item += " ✓ Connected"
		}
		
		// Signal strength (if available)
		if network.Signal != 0 {
			signalBar := getSignalBar(network.Signal)
			item += fmt.Sprintf(" %s %ddBm", signalBar, network.Signal)
		}
		
		// Apply styling
		if i == m.selected {
			content += m.selectedStyle.Render(item)
		} else if network.Connected {
			content += m.connectedStyle.Render(item)
		} else {
			content += m.itemStyle.Render(item)
		}
		
		content += "\n"
	}

	// Help text
	content += "\n" + lipgloss.NewStyle().
		Foreground(lipgloss.Color("#666666")).
		Render("Enter: Connect | x: Forget Network")

	return content
}

// ForgetNetworkMsg is emitted when user wants to forget a network
type ForgetNetworkMsg struct {
	Network *iwd.Network
}

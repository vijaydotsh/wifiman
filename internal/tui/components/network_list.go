package components

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vijayrai98/wifiman/internal/iwd"
)

// NetworkSelectedMsg is emitted when a network is selected
type NetworkSelectedMsg struct {
	Network *iwd.Network
}

// NetworkListModel represents the network list component
type NetworkListModel struct {
	networks    []*iwd.Network
	selected    int
	viewport    tea.Model
	height      int
	
	// Styles
	titleStyle  lipgloss.Style
	itemStyle   lipgloss.Style
	selectedStyle lipgloss.Style
	connectedStyle lipgloss.Style
	lockedStyle lipgloss.Style
}

// NewNetworkListModel creates a new network list model
func NewNetworkListModel() NetworkListModel {
	// Define styles
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4")).
		MarginBottom(1)
	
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
	
	lockedStyle := itemStyle.Copy().
		Foreground(lipgloss.Color("#FFA500"))

	return NetworkListModel{
		networks:       []*iwd.Network{},
		selected:       -1,
		height:        15, // Default height
		titleStyle:    titleStyle,
		itemStyle:     itemStyle,
		selectedStyle: selectedStyle,
		connectedStyle: connectedStyle,
		lockedStyle:   lockedStyle,
	}
}

// SetNetworks updates the list of networks
func (m *NetworkListModel) SetNetworks(networks []*iwd.Network) {
	m.networks = networks
	if len(networks) > 0 && m.selected < 0 {
		m.selected = 0
	} else if len(networks) == 0 {
		m.selected = -1
	}
}

// GetSelected returns the currently selected network
func (m *NetworkListModel) GetSelected() *iwd.Network {
	if m.selected < 0 || m.selected >= len(m.networks) {
		return nil
	}
	return m.networks[m.selected]
}

// Update handles update messages
func (m NetworkListModel) Update(msg tea.Msg) (NetworkListModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyUp, tea.KeyCtrlK:
			if m.selected > 0 {
				m.selected--
			} else if len(m.networks) > 0 && m.selected == -1 {
				m.selected = 0
			}
		case tea.KeyDown, tea.KeyCtrlJ:
			if m.selected < len(m.networks)-1 {
				m.selected++
			}
		case tea.KeyEnter:
			if selected := m.GetSelected(); selected != nil {
				return m, func() tea.Msg {
					return NetworkSelectedMsg{Network: selected}
				}
			}
		case tea.KeyHome:
			if len(m.networks) > 0 {
				m.selected = 0
			}
		case tea.KeyEnd:
			if len(m.networks) > 0 {
				m.selected = len(m.networks) - 1
			}
		}
	}

	return m, nil
}

// View renders the network list
func (m NetworkListModel) View() string {
	var content string
	
	// Title
	title := fmt.Sprintf("Available Networks (%d)", len(m.networks))
	content += m.titleStyle.Render(title) + "\n"

	if len(m.networks) == 0 {
		content += m.itemStyle.Render("No networks found") + "\n"
		content += "\n" + lipgloss.NewStyle().
			Foreground(lipgloss.Color("#666666")).
			Render("Press 'r' to scan for networks")
		return content
	}

	// Network items
	for i, network := range m.networks {
		item := ""
		
		// Lock/Security indicator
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
			item += " ✓"
		}
		
		// Signal strength
		signalBar := getSignalBar(network.Signal)
		item += fmt.Sprintf(" %s %ddBm", signalBar, network.Signal)
		
		// Apply styling
		if i == m.selected {
			content += m.selectedStyle.Render(item)
		} else if network.Connected {
			content += m.connectedStyle.Render(item)
		} else if network.Locked {
			content += m.lockedStyle.Render(item)
		} else {
			content += m.itemStyle.Render(item)
		}
		
		content += "\n"
	}

	// Help text
	content += "\n" + lipgloss.NewStyle().
		Foreground(lipgloss.Color("#666666")).
		Render("Enter: Connect | r: Scan")

	return content
}

// getSignalBar returns a visual representation of signal strength
func getSignalBar(signal int32) string {
	bars := 4
	if signal > -30 {
		bars = 4
	} else if signal > -50 {
		bars = 3
	} else if signal > -70 {
		bars = 2
	} else if signal > -85 {
		bars = 1
	} else {
		bars = 0
	}
	
	signalBar := ""
	emptyBar := "▁"
	filledBar := "█"
	
	for i := 0; i < 4; i++ {
		if i < bars {
			signalBar += filledBar
		} else {
			signalBar += emptyBar
		}
	}
	
	return signalBar
}




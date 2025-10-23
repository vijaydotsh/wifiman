package components

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vijayrai98/wifiman/internal/iwd"
)

// StationInfoModel represents the station/device information component
type StationInfoModel struct {
	station       *iwd.Station
	connectedNet  *iwd.Network
	availableNets int
	knownNets     int
	
	// Styles
	titleStyle   lipgloss.Style
	labelStyle   lipgloss.Style
	valueStyle   lipgloss.Style
	sectionStyle lipgloss.Style
	statusStyle  lipgloss.Style
}

// NewStationInfoModel creates a new station info model
func NewStationInfoModel() StationInfoModel {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4")).
		MarginBottom(1).
		MarginTop(1)
	
	labelStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#00D7FF")).
		Width(20)
	
	valueStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF"))
	
	sectionStyle := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#666666")).
		Padding(1, 2).
		MarginBottom(1)
	
	statusStyle := lipgloss.NewStyle().
		Bold(true).
		Padding(0, 1)

	return StationInfoModel{
		titleStyle:   titleStyle,
		labelStyle:   labelStyle,
		valueStyle:   valueStyle,
		sectionStyle: sectionStyle,
		statusStyle:  statusStyle,
	}
}

// SetStation updates the station information
func (m *StationInfoModel) SetStation(station *iwd.Station) {
	m.station = station
}

// SetConnectedNetwork updates the connected network info
func (m *StationInfoModel) SetConnectedNetwork(network *iwd.Network) {
	m.connectedNet = network
}

// SetNetworkCounts updates the network counts
func (m *StationInfoModel) SetNetworkCounts(available, known int) {
	m.availableNets = available
	m.knownNets = known
}

// Update handles update messages
func (m StationInfoModel) Update(msg tea.Msg) (StationInfoModel, tea.Cmd) {
	// Station info is mostly read-only, no special handling needed
	return m, nil
}

// View renders the station information
func (m StationInfoModel) View() string {
	var content strings.Builder
	
	// Title
	content.WriteString(m.titleStyle.Render("Station Information"))
	content.WriteString("\n\n")
	
	// Device Section
	deviceInfo := m.renderDeviceInfo()
	content.WriteString(m.sectionStyle.Render(deviceInfo))
	content.WriteString("\n")
	
	// Connection Section
	connectionInfo := m.renderConnectionInfo()
	content.WriteString(m.sectionStyle.Render(connectionInfo))
	content.WriteString("\n")
	
	// Statistics Section
	statsInfo := m.renderStatistics()
	content.WriteString(m.sectionStyle.Render(statsInfo))
	
	// Help text
	content.WriteString("\n\n")
	content.WriteString(lipgloss.NewStyle().
		Foreground(lipgloss.Color("#666666")).
		Render("Press 'r' to refresh information"))
	
	return content.String()
}

func (m StationInfoModel) renderDeviceInfo() string {
	var content strings.Builder
	
	content.WriteString(lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FFA500")).
		Render("Device Information"))
	content.WriteString("\n\n")
	
	if m.station == nil {
		content.WriteString(m.valueStyle.Render("No station information available"))
		return content.String()
	}
	
	// Device name
	content.WriteString(m.labelStyle.Render("Device Name:"))
	content.WriteString(" ")
	deviceName := m.station.Name
	if deviceName == "" {
		deviceName = "Unknown"
	}
	content.WriteString(m.valueStyle.Render(deviceName))
	content.WriteString("\n")
	
	// Device path
	content.WriteString(m.labelStyle.Render("Device Path:"))
	content.WriteString(" ")
	content.WriteString(m.valueStyle.Render(m.station.Path))
	content.WriteString("\n")
	
	// Scanning status
	content.WriteString(m.labelStyle.Render("Scanning:"))
	content.WriteString(" ")
	scanStatus := "No"
	if m.station.Scanning {
		scanStatus = "Yes"
	}
	content.WriteString(m.valueStyle.Render(scanStatus))
	
	return content.String()
}

func (m StationInfoModel) renderConnectionInfo() string {
	var content strings.Builder
	
	content.WriteString(lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FFA500")).
		Render("Connection Status"))
	content.WriteString("\n\n")
	
	if m.station == nil {
		content.WriteString(m.valueStyle.Render("No station information available"))
		return content.String()
	}
	
	// Connection state
	content.WriteString(m.labelStyle.Render("State:"))
	content.WriteString(" ")
	
	stateColor := lipgloss.Color("#FF5555")
	stateText := strings.ToUpper(m.station.State)
	
	switch m.station.State {
	case "connected":
		stateColor = lipgloss.Color("#00FF00")
		stateText = "🟢 CONNECTED"
	case "connecting":
		stateColor = lipgloss.Color("#FFA500")
		stateText = "🟡 CONNECTING"
	case "disconnected":
		stateColor = lipgloss.Color("#FF5555")
		stateText = "🔴 DISCONNECTED"
	}
	
	content.WriteString(m.statusStyle.
		Foreground(stateColor).
		Render(stateText))
	content.WriteString("\n")
	
	// Connected network
	if m.connectedNet != nil {
		content.WriteString(m.labelStyle.Render("Connected to:"))
		content.WriteString(" ")
		content.WriteString(m.valueStyle.Render(m.connectedNet.SSID))
		content.WriteString("\n")
		
		// Signal strength
		content.WriteString(m.labelStyle.Render("Signal Strength:"))
		content.WriteString(" ")
		signalBar := getSignalBar(m.connectedNet.Signal)
		signalText := fmt.Sprintf("%s %d dBm", signalBar, m.connectedNet.Signal)
		content.WriteString(m.valueStyle.Render(signalText))
		content.WriteString("\n")
		
		// Security type
		content.WriteString(m.labelStyle.Render("Security:"))
		content.WriteString(" ")
		securityIcon := "🔒"
		if m.connectedNet.Type == "open" {
			securityIcon = "🔓"
		}
		content.WriteString(m.valueStyle.Render(fmt.Sprintf("%s %s", securityIcon, m.connectedNet.Type)))
	} else {
		content.WriteString(m.labelStyle.Render("Connected to:"))
		content.WriteString(" ")
		content.WriteString(m.valueStyle.Render("Not connected"))
	}
	
	return content.String()
}

func (m StationInfoModel) renderStatistics() string {
	var content strings.Builder
	
	content.WriteString(lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FFA500")).
		Render("Network Statistics"))
	content.WriteString("\n\n")
	
	// Available networks
	content.WriteString(m.labelStyle.Render("Available Networks:"))
	content.WriteString(" ")
	content.WriteString(m.valueStyle.Render(fmt.Sprintf("%d", m.availableNets)))
	content.WriteString("\n")
	
	// Known networks
	content.WriteString(m.labelStyle.Render("Known Networks:"))
	content.WriteString(" ")
	content.WriteString(m.valueStyle.Render(fmt.Sprintf("%d", m.knownNets)))
	
	return content.String()
}

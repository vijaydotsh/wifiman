package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/vijayrai98/wifiman/internal/config"
	"github.com/vijayrai98/wifiman/internal/iwd"
	"github.com/vijayrai98/wifiman/internal/tui/components"
)

// Model represents the TUI application state
type Model struct {
	config   *config.Config
	iwdClient *iwd.Client
	scanner  *iwd.Scanner
	manager  *iwd.Manager

	// UI components
	tabs              components.TabModel
	availableNetworks components.NetworkListModel
	knownNetworks     components.KnownNetworksModel
	stationInfo       components.StationInfoModel
	statusBar         components.StatusBarModel
	passwordInput     components.PasswordInputModel

	// Application state
	ctx           context.Context
	cancel        context.CancelFunc
	allNetworks   []*iwd.Network
	knownNets     []*iwd.Network
	currentStation *iwd.Station
	connectedNet  *iwd.Network
	viewMode      ViewMode
	lastUpdate    time.Time
	error         string
	loading       bool
	width         int
	height        int
}

// ViewMode represents different views in the TUI
type ViewMode int

const (
	ViewNetworkList ViewMode = iota
	ViewPasswordInput
	ViewConnecting
	ViewDetails
)

// Message types for bubbletea communication
type NetworksLoadedMsg struct{ networks []*iwd.Network }
type KnownNetworksLoadedMsg struct{ networks []*iwd.Network }
type StationLoadedMsg struct{ station *iwd.Station }
type ConnectionResultMsg struct{ result *iwd.ConnectionResult }
type ErrorMsg struct{ error string }
type RefreshNetworksMsg struct{}

// NewModel creates a new TUI model
func NewModel(cfg *config.Config) tea.Model {
	ctx, cancel := context.WithCancel(context.Background())
	
	tabs := components.NewTabModel([]string{"Known Networks", "Available Networks", "Station Info"})
	
	// Initialize IWD client here so it persists
	client, err := iwd.NewClient()
	var iwdClient *iwd.Client
	var scanner *iwd.Scanner
	var manager *iwd.Manager
	var initError string
	
	if err != nil {
		initError = fmt.Sprintf("Failed to connect to IWD: %v", err)
	} else {
		iwdClient = client
		scanner = iwd.NewScanner(client)
		manager = iwd.NewManager(client)
	}
	
	return Model{
		config:            cfg,
		iwdClient:         iwdClient,
		scanner:           scanner,
		manager:           manager,
		ctx:               ctx,
		cancel:            cancel,
		viewMode:          ViewNetworkList,
		lastUpdate:        time.Now(),
		loading:           false,
		error:             initError,
		tabs:              tabs,
		availableNetworks: components.NewNetworkListModel(),
		knownNetworks:     components.NewKnownNetworksModel(),
		stationInfo:       components.NewStationInfoModel(),
		statusBar:         components.NewStatusBarModel(),
		passwordInput:     components.NewPasswordInputModel(),
		width:             80,
		height:            24,
	}
}

// Init initializes the TUI model
func (m Model) Init() tea.Cmd {
	// If IWD client failed to initialize, return early
	if m.iwdClient == nil {
		return nil
	}
	
	// Initial data load
	return tea.Batch(
		func() tea.Msg {
			// Get station information
			stations, err := m.iwdClient.GetStations()
			if err != nil {
				return ErrorMsg{error: fmt.Sprintf("Failed to get stations: %v", err)}
			}
			if len(stations) > 0 {
				return StationLoadedMsg{station: stations[0]}
			}
			return ErrorMsg{error: "No wireless stations found"}
		},
		func() tea.Msg {
			// Scan for networks
			networks, err := m.scanner.Scan(m.ctx)
			if err != nil {
				return ErrorMsg{error: fmt.Sprintf("Failed to scan networks: %v", err)}
			}
			return NetworksLoadedMsg{networks: networks}
		},
		func() tea.Msg {
			// Get known networks
			knownNetworks, err := m.iwdClient.GetKnownNetworks()
			if err != nil {
				return ErrorMsg{error: fmt.Sprintf("Failed to get known networks: %v", err)}
			}
			return KnownNetworksLoadedMsg{networks: knownNetworks}
		},
		func() tea.Msg {
			return components.LoadingMsg{Loading: false}
		},
	)
}

// Update handles model updates
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	// Handle password input view separately
	if m.viewMode == ViewPasswordInput {
		return m.updatePasswordView(msg, &cmds)
	}

	// Global key handlers
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.cancel()
			return m, tea.Quit
		case "r":
			// Refresh networks and station info
			return m, m.refreshAll()
		case "d":
			// Disconnect from current network
			if m.connectedNet != nil && m.manager != nil {
				cmds = append(cmds, func() tea.Msg {
					err := m.manager.DisconnectFromNetwork(m.ctx)
					if err != nil {
						return ErrorMsg{error: fmt.Sprintf("Disconnection failed: %v", err)}
					}
					return RefreshNetworksMsg{}
				})
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case components.TabChangedMsg:
		// Tab changed, nothing special to do
		
	case StationLoadedMsg:
		m.currentStation = msg.station
		m.stationInfo.SetStation(msg.station)
		
		// Update counts
		m.stationInfo.SetNetworkCounts(len(m.allNetworks), len(m.knownNets))

	case NetworksLoadedMsg:
		m.allNetworks = msg.networks
		m.error = ""
		m.loading = false
		m.lastUpdate = time.Now()
		
		// Process discovered networks (all go to available networks list)
		var available []*iwd.Network
		for _, net := range msg.networks {
			if net.Connected {
				m.connectedNet = net
				m.stationInfo.SetConnectedNetwork(net)
			}
			// All discovered networks go to available list
			available = append(available, net)
		}
		
		m.availableNetworks.SetNetworks(available)
		
		// Update connection status for existing known networks
		for _, knownNet := range m.knownNets {
			if m.connectedNet != nil && knownNet.SSID == m.connectedNet.SSID {
				knownNet.Connected = true
			} else {
				knownNet.Connected = false
			}
		}
		m.knownNetworks.SetNetworks(m.knownNets)
		
		m.stationInfo.SetNetworkCounts(len(available), len(m.knownNets))

	case KnownNetworksLoadedMsg:
		m.knownNets = msg.networks
		
		// Update connection status for known networks
		for _, knownNet := range msg.networks {
			// Check if this known network matches the currently connected network
			if m.connectedNet != nil && knownNet.SSID == m.connectedNet.SSID {
				knownNet.Connected = true
			} else {
				knownNet.Connected = false
			}
		}
		
		m.knownNetworks.SetNetworks(msg.networks)
		m.stationInfo.SetNetworkCounts(len(m.allNetworks), len(msg.networks))

	case ErrorMsg:
		m.error = msg.error
		m.loading = false

	case components.NetworkSelectedMsg:
		// Handle network selection from any tab
		if msg.Network == nil {
			return m, nil
		}
		
		// Safety check: ensure manager is initialized
		if m.manager == nil {
			m.error = "Connection manager not initialized"
			return m, nil
		}
		
		if msg.Network.Type == "open" {
			// Direct connection for open networks
			m.viewMode = ViewConnecting
			cmds = append(cmds, func() tea.Msg {
				result, err := m.manager.ConnectToNetwork(m.ctx, msg.Network, "")
				if err != nil {
					return ErrorMsg{error: fmt.Sprintf("Connection failed: %v", err)}
				}
				return ConnectionResultMsg{result: result}
			})
		} else {
			// Show password input for secured networks
			m.viewMode = ViewPasswordInput
			m.passwordInput.Reset()
			m.passwordInput.SetNetwork(msg.Network)
		}

	case components.ConnectToNetworkMsg:
		// Safety check: ensure manager is initialized
		if m.manager == nil {
			m.error = "Connection manager not initialized"
			m.viewMode = ViewNetworkList
			return m, nil
		}
		
		m.viewMode = ViewConnecting
		cmds = append(cmds, func() tea.Msg {
			result, err := m.manager.ConnectToNetwork(m.ctx, msg.Network, msg.Passphrase)
			if err != nil {
				return ErrorMsg{error: fmt.Sprintf("Connection failed: %v", err)}
			}
			return ConnectionResultMsg{result: result}
		})

	case components.ForgetNetworkMsg:
		// TODO: Implement forget network functionality
		m.error = "Forget network not yet implemented"

	case ConnectionResultMsg:
		if msg.result.Success {
			m.error = ""
			m.viewMode = ViewNetworkList
			// Refresh to show new connection status
			cmds = append(cmds, m.refreshAll())
		} else {
			m.error = msg.result.Error
			m.viewMode = ViewNetworkList
		}

	case RefreshNetworksMsg:
		m.loading = true
		cmds = append(cmds, func() tea.Msg {
			networks, err := m.scanner.Scan(m.ctx)
			if err != nil {
				return ErrorMsg{error: fmt.Sprintf("Scan failed: %v", err)}
			}
			return NetworksLoadedMsg{networks: networks}
		})
	}

	// Update UI components based on active tab
	m.tabs, cmd = m.tabs.Update(msg)
	cmds = append(cmds, cmd)
	
	switch m.tabs.ActiveTab {
	case 0: // Known Networks
		m.knownNetworks, cmd = m.knownNetworks.Update(msg)
		cmds = append(cmds, cmd)
	case 1: // Available Networks
		m.availableNetworks, cmd = m.availableNetworks.Update(msg)
		cmds = append(cmds, cmd)
	case 2: // Station Info
		m.stationInfo, cmd = m.stationInfo.Update(msg)
		cmds = append(cmds, cmd)
	}
	
	m.statusBar, cmd = m.statusBar.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m Model) updatePasswordView(msg tea.Msg, cmds *[]tea.Cmd) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			m.cancel()
			return m, tea.Quit
		case "esc":
			m.viewMode = ViewNetworkList
			return m, nil
		}
	case components.ConnectToNetworkMsg:
		// Safety check: ensure manager is initialized
		if m.manager == nil {
			m.error = "Connection manager not initialized"
			m.viewMode = ViewNetworkList
			return m, tea.Batch(*cmds...)
		}
		
		m.viewMode = ViewConnecting
		*cmds = append(*cmds, func() tea.Msg {
			result, err := m.manager.ConnectToNetwork(m.ctx, msg.Network, msg.Passphrase)
			if err != nil {
				return ErrorMsg{error: fmt.Sprintf("Connection failed: %v", err)}
			}
			return ConnectionResultMsg{result: result}
		})
	case components.CancelPasswordMsg:
		m.viewMode = ViewNetworkList
		return m, nil
	}
	
	m.passwordInput, cmd = m.passwordInput.Update(msg)
	*cmds = append(*cmds, cmd)
	
	return m, tea.Batch(*cmds...)
}

func (m Model) refreshAll() tea.Cmd {
	// Safety check: ensure client and scanner are initialized
	if m.iwdClient == nil || m.scanner == nil {
		return func() tea.Msg {
			return ErrorMsg{error: "IWD client not initialized"}
		}
	}
	
	return tea.Batch(
		func() tea.Msg {
			stations, err := m.iwdClient.GetStations()
			if err != nil {
				return ErrorMsg{error: fmt.Sprintf("Failed to get stations: %v", err)}
			}
			if len(stations) > 0 {
				return StationLoadedMsg{station: stations[0]}
			}
			return nil
		},
		func() tea.Msg {
			networks, err := m.scanner.Scan(m.ctx)
			if err != nil {
				return ErrorMsg{error: fmt.Sprintf("Failed to scan networks: %v", err)}
			}
			return NetworksLoadedMsg{networks: networks}
		},
		func() tea.Msg {
			knownNetworks, err := m.iwdClient.GetKnownNetworks()
			if err != nil {
				return ErrorMsg{error: fmt.Sprintf("Failed to get known networks: %v", err)}
			}
			return KnownNetworksLoadedMsg{networks: knownNetworks}
		},
	)
}

// View renders the TUI
func (m Model) View() string {
	var content strings.Builder
	
	// Header
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4")).
		Padding(0, 1).
		MarginBottom(1)
	content.WriteString(headerStyle.Render("📶 WiFi Manager - IWD"))
	content.WriteString("\n\n")

	// Handle password input view
	if m.viewMode == ViewPasswordInput {
		content.WriteString(m.passwordInput.View())
		if m.error != "" {
			errorStyle := lipgloss.NewStyle().
				Foreground(lipgloss.Color("#FF5555")).
				Bold(true).
				MarginTop(1)
			content.WriteString("\n" + errorStyle.Render("Error: "+m.error))
		}
		return content.String()
	}

	// Handle connecting view
	if m.viewMode == ViewConnecting {
		connectingStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFA500")).
			Bold(true).
			Padding(2, 4).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#FFA500"))
		content.WriteString(connectingStyle.Render("🔄 Connecting to network...\n\nPlease wait"))
		return content.String()
	}

	// Tab bar
	content.WriteString(m.tabs.View())
	content.WriteString("\n")

	// Main content based on active tab
	switch m.tabs.ActiveTab {
	case 0: // Known Networks
		content.WriteString(m.knownNetworks.View())
	case 1: // Available Networks
		content.WriteString(m.availableNetworks.View())
	case 2: // Station Info
		content.WriteString(m.stationInfo.View())
	}

	// Status bar
	content.WriteString("\n\n")
	content.WriteString(m.statusBar.View())
	
	// Error display
	if m.error != "" {
		errorStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF5555")).
			Bold(true).
			MarginTop(1)
		content.WriteString("\n" + errorStyle.Render("Error: "+m.error))
	}

	return content.String()
}



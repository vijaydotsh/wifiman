package iwd

import (
	"context"
	"fmt"
)

// Manager handles network connections
type Manager struct {
	client *Client
}

// NewManager creates a new connection manager
func NewManager(client *Client) *Manager {
	return &Manager{client: client}
}

// ConnectToNetwork connects to a specified network
func (m *Manager) ConnectToNetwork(ctx context.Context, network *Network, passphrase string) (*ConnectionResult, error) {
	return m.client.Connect(ctx, network, passphrase)
}

// DisconnectFromNetwork disconnects from the current network
func (m *Manager) DisconnectFromNetwork(ctx context.Context) error {
	return m.client.Disconnect(ctx)
}

// GetCurrentConnection returns information about the current connection
func (m *Manager) GetCurrentConnection(ctx context.Context) (*Network, error) {
	networks, err := m.client.GetNetworks()
	if err != nil {
		return nil, err
	}

	for _, network := range networks {
		if network.Connected {
			return network, nil
		}
	}

	return nil, nil // No active connection
}

// GetStationState returns the current state of the wireless station
func (m *Manager) GetStationState(ctx context.Context) (string, error) {
	stations, err := m.client.GetStations()
	if err != nil {
		return "", err
	}

	if len(stations) == 0 {
		return "", fmt.Errorf("no wireless stations found")
	}

	return stations[0].State, nil
}

// IsIWDRunning checks if the IWD service is available and running
func (m *Manager) IsIWDRunning(ctx context.Context) bool {
	return m.client != nil
}

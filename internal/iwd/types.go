package iwd

import (
	"time"
)

// Network represents a WiFi network discovered by IWD
type Network struct {
	SSID      string
	Path      string
	Type      string      // "open", "psk", "8021x"
	Signal    int32      // Signal strength in dBm
	Connected bool
	LastSeen  time.Time
	Locked    bool
}

// Station represents the wireless station/interface
type Station struct {
	Name     string
	Path     string
	State    string    // "connected", "disconnected", "connecting"
	Scanning bool
}

// ConnectionResult represents the result of a connection attempt
type ConnectionResult struct {
	Success bool
	Error   string
	Network *Network
}

// SecurityType represents the security type of a network
type SecurityType string

const (
	SecurityOpen   SecurityType = "open"
	SecurityPSK    SecurityType = "psk"
	Security8021X  SecurityType = "8021x"
)

// ConnectionState represents the connection state of a station
type ConnectionState string

const (
	StateDisconnected ConnectionState = "disconnected"
	StateConnecting   ConnectionState = "connecting"
	StateConnected    ConnectionState = "connected"
	StateScanning     ConnectionState = "scanning"
)

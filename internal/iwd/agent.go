package iwd

import (
	"fmt"
	"sync"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
)

const (
	agentInterface       = "net.connman.iwd.Agent"
	agentManagerInterface = "net.connman.iwd.AgentManager"
	agentPath            = "/com/github/vijayrai98/wifiman/agent"
)

// Agent implements the IWD Agent interface to provide credentials
type Agent struct {
	conn          *dbus.Conn
	mu            sync.Mutex
	passphrase    string
	networkPath   string
	registered    bool
}

// NewAgent creates a new IWD agent
func NewAgent(conn *dbus.Conn) *Agent {
	return &Agent{
		conn: conn,
	}
}

// SetCredentials sets the passphrase for the next connection attempt
func (a *Agent) SetCredentials(networkPath, passphrase string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.networkPath = networkPath
	a.passphrase = passphrase
}

// ClearCredentials clears stored credentials
func (a *Agent) ClearCredentials() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.passphrase = ""
	a.networkPath = ""
}

// RequestPassphrase is called by IWD to request a passphrase
func (a *Agent) RequestPassphrase(networkPath dbus.ObjectPath) (string, *dbus.Error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	// Check if we have credentials for this network
	if string(networkPath) == a.networkPath && a.passphrase != "" {
		return a.passphrase, nil
	}

	// No credentials available
	return "", dbus.MakeFailedError(fmt.Errorf("no passphrase available for network: %s", networkPath))
}

// RequestPrivateKeyPassphrase is called by IWD for encrypted private keys
func (a *Agent) RequestPrivateKeyPassphrase(networkPath dbus.ObjectPath) (string, *dbus.Error) {
	return "", dbus.MakeFailedError(fmt.Errorf("private key passphrase not supported"))
}

// RequestUserNameAndPassword is called by IWD for username/password auth
func (a *Agent) RequestUserNameAndPassword(networkPath dbus.ObjectPath) (string, string, *dbus.Error) {
	return "", "", dbus.MakeFailedError(fmt.Errorf("username/password auth not supported"))
}

// RequestUserPassword is called by IWD for user password auth
func (a *Agent) RequestUserPassword(networkPath dbus.ObjectPath, user string) (string, *dbus.Error) {
	return "", dbus.MakeFailedError(fmt.Errorf("user password auth not supported"))
}

// Cancel is called by IWD to cancel a request
func (a *Agent) Cancel(reason string) *dbus.Error {
	a.ClearCredentials()
	return nil
}

// Release is called by IWD when unregistering the agent
func (a *Agent) Release() *dbus.Error {
	a.ClearCredentials()
	a.mu.Lock()
	a.registered = false
	a.mu.Unlock()
	return nil
}

// Register registers the agent with IWD
func (a *Agent) Register() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.registered {
		return nil
	}

	// Export the agent object
	err := a.conn.Export(a, dbus.ObjectPath(agentPath), agentInterface)
	if err != nil {
		return fmt.Errorf("failed to export agent: %w", err)
	}

	// Export introspection
	intro := &introspect.Node{
		Name: agentPath,
		Interfaces: []introspect.Interface{
			introspect.IntrospectData,
			{
				Name: agentInterface,
				Methods: []introspect.Method{
					{
						Name: "Release",
					},
					{
						Name: "RequestPassphrase",
						Args: []introspect.Arg{
							{Name: "network", Type: "o", Direction: "in"},
							{Name: "passphrase", Type: "s", Direction: "out"},
						},
					},
					{
						Name: "RequestPrivateKeyPassphrase",
						Args: []introspect.Arg{
							{Name: "network", Type: "o", Direction: "in"},
							{Name: "passphrase", Type: "s", Direction: "out"},
						},
					},
					{
						Name: "RequestUserNameAndPassword",
						Args: []introspect.Arg{
							{Name: "network", Type: "o", Direction: "in"},
							{Name: "username", Type: "s", Direction: "out"},
							{Name: "password", Type: "s", Direction: "out"},
						},
					},
					{
						Name: "RequestUserPassword",
						Args: []introspect.Arg{
							{Name: "network", Type: "o", Direction: "in"},
							{Name: "user", Type: "s", Direction: "in"},
							{Name: "password", Type: "s", Direction: "out"},
						},
					},
					{
						Name: "Cancel",
						Args: []introspect.Arg{
							{Name: "reason", Type: "s", Direction: "in"},
						},
					},
				},
			},
		},
	}
	
	err = a.conn.Export(introspect.NewIntrospectable(intro), dbus.ObjectPath(agentPath),
		"org.freedesktop.DBus.Introspectable")
	if err != nil {
		return fmt.Errorf("failed to export introspection: %w", err)
	}

	// Register with IWD AgentManager
	obj := a.conn.Object(iwdServiceName, "/net/connman/iwd")
	call := obj.Call(agentManagerInterface+".RegisterAgent", 0, dbus.ObjectPath(agentPath))
	if call.Err != nil {
		return fmt.Errorf("failed to register agent with IWD: %w", call.Err)
	}

	a.registered = true
	return nil
}

// Unregister unregisters the agent from IWD
func (a *Agent) Unregister() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !a.registered {
		return nil
	}

	// Unregister from IWD
	obj := a.conn.Object(iwdServiceName, "/net/connman/iwd")
	call := obj.Call(agentManagerInterface+".UnregisterAgent", 0, dbus.ObjectPath(agentPath))
	if call.Err != nil {
		return fmt.Errorf("failed to unregister agent: %w", call.Err)
	}

	// Unexport from D-Bus
	a.conn.Export(nil, dbus.ObjectPath(agentPath), agentInterface)

	a.registered = false
	return nil
}

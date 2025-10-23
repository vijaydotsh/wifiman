package iwd

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/godbus/dbus/v5"
)

const (
	iwdServiceName   = "net.connman.iwd"
	iwdObjectPath    = "/"
	iwdInterface     = "net.connman.iwd.AgentManager"
	stationInterface = "net.connman.iwd.Station"
	networkInterface = "net.connman.iwd.Network"
)

// Client handles communication with IWD via D-Bus
type Client struct {
	conn  *dbus.Conn
	agent *Agent
}

// NewClient creates a new IWD D-Bus client
func NewClient() (*Client, error) {
	conn, err := dbus.ConnectSystemBus()
	if err != nil {
		return nil, fmt.Errorf("failed to connect to system bus: %w", err)
	}

	// Check if IWD is available by trying to get its name
	var hasOwner bool
	err = conn.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, iwdServiceName).Store(&hasOwner)
	if err != nil || !hasOwner {
		return nil, fmt.Errorf("IWD service (%s) is not available", iwdServiceName)
	}

	// Create and register agent
	agent := NewAgent(conn)
	err = agent.Register()
	if err != nil {
		return nil, fmt.Errorf("failed to register agent: %w", err)
	}

	return &Client{conn: conn, agent: agent}, nil
}

// Close closes the D-Bus connection
func (c *Client) Close() error {
	if c.agent != nil {
		c.agent.Unregister()
	}
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// GetStations returns all available wireless stations
func (c *Client) GetStations() ([]*Station, error) {
	// Get the IWD root object
	rootObj := c.conn.Object(iwdServiceName, iwdObjectPath)
	
	// Get all managed objects
	var objects map[string]map[string]map[string]dbus.Variant
	err := rootObj.Call("org.freedesktop.DBus.ObjectManager.GetManagedObjects", 0).Store(&objects)
	if err != nil {
		return nil, fmt.Errorf("failed to get managed objects: %w", err)
	}
	
	var stations []*Station
	for path, interfaces := range objects {
		// Look for station interfaces
		if stationData, hasStation := interfaces[stationInterface]; hasStation {
			name := ""
			state := "unknown"
			
			// Get station properties
			if nameVal, ok := stationData["Name"]; ok {
				name = nameVal.Value().(string)
			}
			if stateVal, ok := stationData["State"]; ok {
				state = stateVal.Value().(string)
			}
			
			stations = append(stations, &Station{
				Name:  name,
				Path:  path,
				State: state,
			})
		}
	}
	
	if len(stations) == 0 {
		return nil, fmt.Errorf("no wireless stations found")
	}
	
	return stations, nil
}

// Scan initiates a wireless network scan
func (c *Client) Scan(ctx context.Context) error {
	stations, err := c.GetStations()
	if err != nil {
		return err
	}

	// Use the first station for scanning
	station := stations[0]
	obj := c.conn.Object(iwdServiceName, dbus.ObjectPath(station.Path))
	
	// Call Scan method
	err = obj.Call(stationInterface+".Scan", 0).Store()
	if err != nil {
		return fmt.Errorf("failed to trigger scan on station %s: %w", station.Path, err)
	}

	return nil
}

// GetKnownNetworks returns all saved/known networks from IWD
func (c *Client) GetKnownNetworks() ([]*Network, error) {
	// Get all managed objects - this is the most reliable way to discover known networks
	rootObj := c.conn.Object(iwdServiceName, iwdObjectPath)
	var objects map[string]map[string]map[string]dbus.Variant
	err := rootObj.Call("org.freedesktop.DBus.ObjectManager.GetManagedObjects", 0).Store(&objects)
	if err != nil {
		return nil, fmt.Errorf("failed to get managed objects: %w", err)
	}

	var networks []*Network
	knownNetworkInterface := "net.connman.iwd.KnownNetwork"

	for path, interfaces := range objects {
		// Look for known network interfaces
		if knownNetworkData, hasKnownNetwork := interfaces[knownNetworkInterface]; hasKnownNetwork {
			log.Printf("Found known network at %s with data: %+v", path, knownNetworkData)
			
			// Extract network name
			var name string
			if nameVal, ok := knownNetworkData["Name"]; ok {
				name = nameVal.Value().(string)
			}
			
			// Skip if no name found
			if name == "" {
				continue
			}
			
			// Extract network type
			netType := "unknown"
			if typeVal, ok := knownNetworkData["Type"]; ok {
				if typeStr, ok := typeVal.Value().(string); ok {
					netType = typeStr
				}
			}
			
			// Check if connected (known networks aren't necessarily connected)
			isConnected := false
			
			network := &Network{
				SSID:      name,
				Path:      string(path),
				Type:      netType + " (saved)",
				Connected: isConnected,
				Signal:    -100, // Known networks don't have signal strength until connected
			}
			
			// Set locked status based on type
			network.Locked = netType == "psk" || netType == "8021x"
			
			log.Printf("Parsed known network: %+v", network)
			networks = append(networks, network)
		}
	}

	return networks, nil
}

// GetNetworks returns all discovered networks
func (c *Client) GetNetworks() ([]*Network, error) {
	// Get all managed objects - this is the most reliable way to discover networks
	rootObj := c.conn.Object(iwdServiceName, iwdObjectPath)
	var objects map[string]map[string]map[string]dbus.Variant
	err := rootObj.Call("org.freedesktop.DBus.ObjectManager.GetManagedObjects", 0).Store(&objects)
	if err != nil {
		return nil, fmt.Errorf("failed to get managed objects: %w", err)
	}

	// Get stations to find current connection
	stations, err := c.GetStations()
	if err != nil {
		return nil, err
	}

	var connectedNetworkPath dbus.ObjectPath
	if len(stations) > 0 {
		station := stations[0]
		if station.State == "connected" {
			// Try to get connected network from station properties
			if prop, err := c.getProperties(dbus.ObjectPath(station.Path), stationInterface); err == nil {
				if path, ok := prop["ConnectedNetwork"]; ok {
					if objPath, ok := path.(dbus.ObjectPath); ok {
						connectedNetworkPath = objPath
					}
				}
			}
		}
	}

	var networks []*Network
	for path, interfaces := range objects {
		// Look for network interfaces
		if networkData, hasNetwork := interfaces[networkInterface]; hasNetwork {
			log.Printf("Found network interface at %s with data: %+v", path, networkData)
			
			// Parse network data directly from managed objects
			network := c.parseNetwork(dbus.ObjectPath(path), networkData, string(path) == string(connectedNetworkPath))
			if network != nil {
				networks = append(networks, network)
			}
		}
	}

	// If no networks found via ObjectManager, try the station method as fallback
	if len(networks) == 0 && len(stations) > 0 {
		station := stations[0]
		stationObj := c.conn.Object(iwdServiceName, dbus.ObjectPath(station.Path))

		// Get ordered networks from the station
		var networkPaths []dbus.ObjectPath
		err = stationObj.Call(stationInterface+".GetOrderedNetworks", 0).Store(&networkPaths)
		if err == nil {
			for _, netPath := range networkPaths {
				// Get detailed properties for each network
				properties, err := c.getNetworkProperties(netPath)
				if err != nil {
					log.Printf("Failed to get properties for network %s: %v", netPath, err)
					continue
				}
				
				isConnected := netPath == connectedNetworkPath
				
				// Convert properties to Variant format for parseNetwork
				propertyVariants := make(map[string]dbus.Variant)
				for k, v := range properties {
					propertyVariants[k] = dbus.MakeVariant(v)
				}
				
				network := c.parseNetwork(netPath, propertyVariants, isConnected)
				if network != nil {
					networks = append(networks, network)
				}
			}
		}
	}

	return networks, nil
}

// Connect connects to a network with optional passphrase
func (c *Client) Connect(ctx context.Context, network *Network, passphrase string) (*ConnectionResult, error) {
	obj := c.conn.Object(iwdServiceName, dbus.ObjectPath(network.Path))
	
	// For PSK networks, validate and set passphrase in agent
	if network.Type == "psk" {
		if passphrase == "" || len(passphrase) < 8 {
			return &ConnectionResult{
				Success: false,
				Error:   "Invalid passphrase: must be at least 8 characters",
				Network: network,
			}, nil
		}
		// Set credentials in agent so it can respond when IWD requests them
		if c.agent != nil {
			c.agent.SetCredentials(network.Path, passphrase)
			defer c.agent.ClearCredentials()
		}
	}
	
	// Call Connect method (no parameters - IWD will request passphrase from agent if needed)
	err := obj.Call(networkInterface+".Connect", 0).Store()
	
	if err != nil {
		return &ConnectionResult{
			Success: false,
			Error:   fmt.Sprintf("Connection failed: %v", err),
			Network: network,
		}, nil
	}
	
	return &ConnectionResult{
		Success: true,
		Network: network,
	}, nil
}

// getProperties gets all properties for a D-Bus object
func (c *Client) getProperties(path dbus.ObjectPath, interfaceName string) (map[string]interface{}, error) {
	obj := c.conn.Object(iwdServiceName, path)
	var props map[string]dbus.Variant
	err := obj.Call("org.freedesktop.DBus.Properties.GetAll", 0, interfaceName).Store(&props)
	if err != nil {
		return nil, err
	}
	
	result := make(map[string]interface{})
	for k, v := range props {
		result[k] = v.Value()
	}
	
	// Debug logging to see actual IWD responses
	log.Printf("Properties for %s interface %s: %+v", path, interfaceName, result)
	
	return result, nil
}

// getNetworkProperties gets network properties using the specific IWD method
func (c *Client) getNetworkProperties(path dbus.ObjectPath) (map[string]interface{}, error) {
	obj := c.conn.Object(iwdServiceName, path)
	
	// Try to get all properties
	var props map[string]dbus.Variant
	err := obj.Call("org.freedesktop.DBus.Properties.GetAll", 0, networkInterface).Store(&props)
	if err != nil {
		return nil, err
	}
	
	result := make(map[string]interface{})
	for k, v := range props {
		result[k] = v.Value()
	}
	
	// Also try to get individual properties that might be missing
	if result["Name"] == "" || result["Type"] == "" {
		// Try getting name specifically
		var name string
		if err := obj.Call("org.freedesktop.DBus.Properties.Get", 0, networkInterface, "Name").Store(&name); err == nil {
			result["Name"] = name
		}
		
		// Try getting type specifically
		var netType string
		if err := obj.Call("org.freedesktop.DBus.Properties.Get", 0, networkInterface, "Type").Store(&netType); err == nil {
			result["Type"] = netType
		}
		
		// Try getting signal strength
		var strength int32
		if err := obj.Call("org.freedesktop.DBus.Properties.Get", 0, networkInterface, "Strength").Store(&strength); err == nil {
			result["Strength"] = strength
		}
	}
	
	return result, nil
}

// parseNetwork converts D-Bus properties to Network struct
func (c *Client) parseNetwork(path dbus.ObjectPath, properties map[string]dbus.Variant, isConnected bool) *Network {
	// Try to get SSID from various possible property names
	var ssid string
	if nameVal, ok := properties["Name"]; ok {
		ssid = nameVal.Value().(string)
	} else if ssidVal, ok := properties["SSID"]; ok {
		ssid = ssidVal.Value().(string)
	}
	
	// If no SSID found, skip this network
	if ssid == "" {
		log.Printf("No SSID found for network %s, properties: %+v", path, properties)
		return nil
	}
	
	// Extract path components to get a readable name if needed
	if ssid == "" && string(path) != "" {
		pathParts := strings.Split(string(path), "/")
		if len(pathParts) > 0 {
			ssid = pathParts[len(pathParts)-1]
		}
	}
	
	network := &Network{
		SSID:      ssid,
		Path:      string(path),
		Connected: isConnected,
		Signal:    -100, // Default signal strength
	}

	// Get network type with fallback handling
	if t, ok := properties["Type"]; ok {
		if typeStr, ok := t.Value().(string); ok {
			network.Type = typeStr
			network.Locked = typeStr == "psk" || typeStr == "8021x"
		}
	} else {
		// Default to unknown type
		network.Type = "unknown"
		network.Locked = true
	}

	// Get signal strength with multiple fallbacks
	if signalVal, ok := properties["Strength"]; ok {
		switch v := signalVal.Value().(type) {
		case int16:
			network.Signal = int32(v)
		case int32:
			network.Signal = v
		case int64:
			network.Signal = int32(v)
		case uint16:
			network.Signal = int32(v)
		case uint32:
			network.Signal = int32(v)
		default:
			log.Printf("Unexpected signal type for network %s: %T (%v)", path, v, v)
		}
	}

	// Check if this network is known/saved by IWD
	if _, ok := properties["Known"]; ok {
		// This is a known network
		network.Type += " (saved)"
	}

	log.Printf("Parsed network: %+v", network)
	return network
}

// Disconnect disconnects from the current network
func (c *Client) Disconnect(ctx context.Context) error {
	stations, err := c.GetStations()
	if err != nil {
		return err
	}

	if len(stations) == 0 {
		return fmt.Errorf("no wireless stations found")
	}

	station := stations[0]
	obj := c.conn.Object(iwdServiceName, dbus.ObjectPath(station.Path))
	return obj.Call(stationInterface+".Disconnect", 0).Store()
}



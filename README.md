# wifiman - WiFi Manager for IWD

A modern terminal user interface (TUI) WiFi manager for Linux systems using the iNet Wireless Daemon (IWD).

## Features

- **Terminal-based interface** built with bubbletea
- **Real IWD integration** via D-Bus (no mocks!)
- **Network scanning** with signal strength indicators
- **Secure network support** (WPA/WPA2)
- **Connection management** (connect/disconnect)
- **Keyboard navigation** for ease of use
- **Real-time status updates**

## Requirements

- Linux with IWD service running
- D-Bus daemon
- Go 1.21 or later

### System Requirements

```bash
# On Arch Linux
sudo pacman -S iwd

# Enable and start IWD
sudo systemctl enable iwd
sudo systemctl start iwd

# Verify IWD is running
systemctl status iwd
```

## Installation

```bash
# Clone and build
git clone https://github.com/vijayrai98/wifiman.git
cd wifiman
go build -o wifiman ./cmd/wifiman

# Or install directly
go install github.com/vijayrai98/wifiman/cmd/wifiman@latest
```

## Usage

### Basic Operations

```bash
# Start the TUI
./wifiman

# Show version
./wifiman --version

# Enable debug logging (logs written to ~/.local/share/wifiman/wifiman.log)
./wifiman --debug
```

**Note:** In normal mode, all logging output is suppressed to prevent interference with the TUI. Use `--debug` flag to enable logging to a file for troubleshooting.

### TUI Controls

- `↑/↓` - Navigate network list
- `Enter` - Connect to selected network
- `r` - Refresh/scan networks
- `d` - Disconnect from current network
- `q` - Quit application

### Keyboard Shortcuts

- `r` - Refresh network scan
- `d` - Disconnect from current network  
- `q` - Quit application
- `Enter` - Connect to selected network
- `ESC` - Cancel operation/Go back

## Architecture

The application follows a clean architecture with separation of concerns:

```
├── cmd/wifiman/          # CLI entry point
├── internal/
│   ├── iwd/             # IWD D-Bus client
│   ├── tui/             # TUI application & components
│   └── config/          # Configuration management
└── pkg/utils/           # Utility functions
```

### Core Components

1. **IWD Client**: Direct D-Bus communication with IWD daemon
2. **TUI Framework**: Bubbletea-based terminal interface
3. **Network Management**: Scanning, connection, and disconnection
4. **Status Management**: Real-time updates and notifications

## Real D-Bus Integration

This implementation uses **actual D-Bus calls to IWD** - no mocking or simulation:

- **Station discovery** via `org.freedesktop.DBus.ObjectManager.GetManagedObjects`
- **Network scanning** via `net.connman.iwd.Station.Scan`
- **Network enumeration** via `net.connman.iwd.Station.GetOrderedNetworks`
- **Connection operations** via `net.connman.iwd.Network.Connect/ConnectPassphrase`
- **Disconnection** via `net.connman.iwd.Station.Disconnect`

## Development

### Building from Source

```bash
# Install dependencies
go mod tidy

# Build
go build -o wifiman ./cmd/wifiman

# Run tests
go test ./...
```

### Project Structure

- `internal/iwd/client.go` - Main IWD D-Bus client
- `internal/iwd/scanner.go` - Network scanning functionality
- `internal/iwd/connection.go` - Connection management
- `internal/tui/app.go` - Main TUI application
- `internal/tui/components/` - UI components

## Troubleshooting

### IWD Service Issues

```bash
# Check if IWD is running
systemctl status iwd

# Check D-Bus access
busctl --user list | grep iwd

# Check IWD logs
journalctl -u iwd
```

### Common Issues

1. **"IWD service not available"** - Ensure IWD is running and D-Bus is accessible
2. **"No wireless stations found"** - Check if wireless adapter is enabled
3. **"Permission denied"** - Ensure user has access to IWD D-Bus service

## Contributing

Contributions are welcome! Please ensure:

1. Code follows Go conventions
2. Tests pass (`go test ./...`)
3. Documentation is updated
4. D-Bus calls are properly tested with real IWD

## License

MIT License - see LICENSE file for details.

## Acknowledgments

- [Bubbletea](https://github.com/charmbracelet/bubbletea) - Go TUI framework
- [IWD](https://iwd.wiki.kernel.org/) - iNet Wireless Daemon
- [D-Bus](https://dbus.freedesktop.org/) - Inter-process communication system

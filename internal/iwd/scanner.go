package iwd

import (
	"context"
	"time"
)

// Scanner handles network scanning operations
type Scanner struct {
	client *Client
}

// NewScanner creates a new network scanner
func NewScanner(client *Client) *Scanner {
	return &Scanner{client: client}
}

// Scan performs a network scan and returns discovered networks
func (s *Scanner) Scan(ctx context.Context) ([]*Network, error) {
	// Initiate scan
	err := s.client.Scan(ctx)
	if err != nil {
		return nil, err
	}

	// Wait a bit for scan to complete
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(3 * time.Second):
		// Continue
	}

	// Get discovered networks
	return s.client.GetNetworks()
}

// StartContinuousScanner starts a background scanner that refreshes networks periodically
func (s *Scanner) StartContinuousScanner(ctx context.Context, interval time.Duration, networksCh chan<- []*Network) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			networks, err := s.client.GetNetworks()
			if err == nil {
				networksCh <- networks
			}
		}
	}
}

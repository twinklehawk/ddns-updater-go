package ipprovider

import (
	"context"
	"log/slog"
	"net"

	"github.com/twinklehawk/ddns-updater-go/internal/ifconfig"
)

// A [CurrentIPProvider] using IfConfig to fetch the current IP addresses.
// Use [NewIfConfigProvider] to create a new instance.
type IfConfigCurrentIPProvider struct {
	client IfConfigClient
}

//go:generate go tool mockgen -destination=../mocks/mock_ifconfig.go -package=mocks . IfConfigClient

// IfConfigClient is an interface to support unit testing. See [ifconfig.IfConfigClient].
type IfConfigClient interface {
	GetIP(ctx context.Context) (string, error)
}

// NewIfConfigProvider creates a new [IfConfigCurrentIPProvider].
func NewIfConfigProvider(client *ifconfig.IfConfigClient) *IfConfigCurrentIPProvider {
	return &IfConfigCurrentIPProvider{client: client}
}

// GetCurrentIp returns the current WAN IP address.
func (p *IfConfigCurrentIPProvider) GetCurrentIP(ctx context.Context) (_ []net.IP, err error) {
	resp, err := p.client.GetIP(ctx)
	if err != nil {
		return nil, err
	}
	ip := net.ParseIP(resp)
	if ip == nil {
		slog.Warn("ignoring invalid ifconfig IP", slog.String("ip", resp))
		return []net.IP{}, nil
	}

	return []net.IP{ip}, err
}

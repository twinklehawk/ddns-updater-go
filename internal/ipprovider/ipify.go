package ipprovider

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"github.com/twinklehawk/ddns-updater-go/internal/ipify"
)

// A [CurrentIPProvider] using Ipify to fetch the current IP addresses.
// Use [NewIpifyProvider] to create a new instance.
type IpifyCurrentIPProvider struct {
	client IpifyClient
}

//go:generate go tool mockgen -destination=../mocks/mock_ipify.go -package=mocks . IpifyClient

// IpifyClient is an interface to support unit testing. See [ipify.IpifyClient].
type IpifyClient interface {
	FetchIPv4(ctx context.Context) (string, error)
	FetchIPv6(ctx context.Context) (string, error)
}

// NewIpifyProvider creates a new [IpifyCurrentIPProvider].
func NewIpifyProvider(client *ipify.IpifyClient) *IpifyCurrentIPProvider {
	return &IpifyCurrentIPProvider{client: client}
}

// GetCurrentIp returns the current WAN IP address.
func (p *IpifyCurrentIPProvider) GetCurrentIP(ctx context.Context) ([]net.IP, error) {
	ipv4, err := p.client.FetchIPv4(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetching ipv4: %w", err)
	}
	ipv6, err := p.client.FetchIPv6(ctx)
	if err != nil {
		// this request will fail if the current system does not have an IPv6 address
		slog.Warn("fetching ipv6", slog.Any("error", err))
	}
	parsedIPv4 := net.ParseIP(ipv4)
	var parsedIPv6 net.IP
	if ipv6 != "" {
		parsedIPv6 = net.ParseIP(ipv6)
	}

	ips := make([]net.IP, 0, 2)
	if parsedIPv4 != nil {
		ips = append(ips, parsedIPv4)
	}
	if parsedIPv6 != nil {
		ips = append(ips, parsedIPv6)
	}

	return ips, nil
}

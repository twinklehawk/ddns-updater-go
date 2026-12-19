package ipprovider

import (
	"context"
	"fmt"
	"log/slog"
	"net"

	"github.com/greatliontech/porkbun-go"
)

// A [CurrentIPProvider] using Porkbun to fetch the current IP addresses.
// Use [NewPorkbunProvider] to create a new instance.
type PorkbunCurrentIPProvider struct {
	client   PorkbunProviderClient
	v4Client PorkbunProviderClient
}

//go:generate go tool mockgen -destination=../mocks/mock_porkbunprovider.go -package=mocks . PorkbunProviderClient

// PorkbunProviderClient is an interface to support unit testing. See [porkbun.Client].
type PorkbunProviderClient interface {
	Ping(ctx context.Context) (*porkbun.PingResponse, error)
}

// NewPorkbunProvider creates a new [PorkbunCurrentIPProvider].
func NewPorkbunProvider(client *porkbun.Client, v4Client *porkbun.Client) *PorkbunCurrentIPProvider {
	return &PorkbunCurrentIPProvider{client: client, v4Client: v4Client}
}

// GetCurrentIp returns the current WAN IP address.
func (p *PorkbunCurrentIPProvider) GetCurrentIP(ctx context.Context) ([]net.IP, error) {
	ip, err := fetchIP(ctx, p.client)
	if err != nil {
		return nil, err
	}
	if ip == nil {
		return []net.IP{}, nil
	}

	// if client returned an IPv6 address, use v4Client to fetch an IPv4 address
	var ipv6 net.IP
	ipv4 := ip.To4()
	if ipv4 == nil {
		ipv6 = ip
	}

	if ipv4 == nil {
		ip, err = fetchIP(ctx, p.v4Client)
		if err != nil {
			return nil, err
		}
		ipv4 = ip.To4()
	}

	ips := make([]net.IP, 0, 2)
	if ipv4 != nil {
		ips = append(ips, ipv4)
	}
	if ipv6 != nil {
		ips = append(ips, ipv6)
	}
	return ips, nil
}

func fetchIP(ctx context.Context, c PorkbunProviderClient) (net.IP, error) {
	resp, err := c.Ping(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetching ip: %w", err)
	}

	parsedIP := net.ParseIP(resp.YourIP)
	if parsedIP == nil {
		slog.Warn("ignoring invalid porkbun IP", slog.String("ip", resp.YourIP))
		return nil, nil
	}
	return parsedIP, nil
}

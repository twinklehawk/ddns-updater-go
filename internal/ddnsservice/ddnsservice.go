// Package ddnsservice defines the interface for reading and updating DDNS records
// and contains implementations for supported DDNS providers.
package ddnsservice

import "context"

//go:generate go tool mockgen -destination=../mocks/mock_ddnsservice.go -package=mocks . DDNSService

// A DDNSService reads and writes DDNS records for a host.
type DDNSService interface {
	// GetHostIPv4 retrieves the currently configured IPv4 address for the host (subdomain + domain).
	GetHostIPv4(
		ctx context.Context,
		subdomain string,
		domain string,
	) (string, error)

	// GetHostIPv6 retrieves the currently configured IPv6 address for the host (subdomain + domain).
	GetHostIPv6(
		ctx context.Context,
		subdomain string,
		domain string,
	) (string, error)

	// UpdateHostIPv4 updates the IPv4 address for a host (subdomain + domain) to the specified IP address.
	UpdateHostIPv4(
		ctx context.Context,
		subdomain string,
		domain string,
		ip string,
	) error

	// UpdateHostIPv6 updates the IPv6 address for a host (subdomain + domain) to the specified IP address.
	UpdateHostIPv6(
		ctx context.Context,
		subdomain string,
		domain string,
		ip string,
	) error
}

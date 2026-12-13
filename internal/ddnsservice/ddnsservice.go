// Package ddnsservice defines the interface for reading and updating DDNS records
// and contains implementations for supported DDNS providers.
package ddnsservice

import "context"

//go:generate go tool mockgen -destination=../mocks/mock_ddnsservice.go -package=mocks . DdnsService

// A DdnsService reads and writes DDNS records for a host.
type DdnsService interface {
	// GetHostIPv4 retrieves the currently configured IP address for the host (subdomain + domain).
	GetHostIPv4(
		ctx context.Context,
		subdomain string,
		domain string,
	) (string, error)

	// UpdateHostIPv4 updates the IP address for a host (subdomain + domain) to the specified IP address.
	UpdateHostIPv4(
		ctx context.Context,
		subdomain string,
		domain string,
		ip string,
	) error
}

package ipprovider

import (
	"context"
	"net"
)

//go:generate go tool mockgen -destination=../mocks/mock_ipprovider.go -package=mocks . CurrentIPProvider

// A CurrentIPProvider determines the current IP addresses.
type CurrentIPProvider interface {
	// GetCurrentIP returns the current WAN IP addresses. This can return 0 to 2 IP addresses depending on the implementation.
	// If the gateway supports IPv4 and IPv6, both addresses may be returned.
	GetCurrentIP(ctx context.Context) ([]net.IP, error)
}

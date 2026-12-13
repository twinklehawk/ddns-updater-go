package ipprovider

import "context"

//go:generate go tool mockgen -destination=../mocks/mock_ipprovider.go -package=mocks . CurrentIPProvider

// A CurrentIPProvider determines the current IP address.
type CurrentIPProvider interface {
	// GetCurrentIP returns the current WAN IP address.
	GetCurrentIP(ctx context.Context) (string, error)
}

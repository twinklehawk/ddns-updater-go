package ddnsservice

import (
	"context"
	"fmt"
	"net"

	"github.com/twinklehawk/ddns-updater-go/internal/namecheap"
)

type namecheapDDNSService struct {
	client *namecheap.NamecheapDDNSClient
}

// NewNamecheapDDNSService creates a new [DDNSService] instance for Namecheap.
func NewNamecheapDDNSService(client *namecheap.NamecheapDDNSClient) DDNSService {
	return &namecheapDDNSService{client: client}
}

// See [DDNSService.GetHostIPv4].
//
// Namecheap does not support retrieving the currently configured IP address, so this function
// looks up the IP address associated to the host using a normal DNS lookup.
func (service *namecheapDDNSService) GetHostIPv4(
	ctx context.Context,
	subdomain string,
	domain string,
) (string, error) {
	var host string
	if subdomain != "" {
		host = subdomain + "." + domain
	} else {
		host = domain
	}
	addr, err := net.DefaultResolver.LookupIP(ctx, "ip4", host)
	if err != nil {
		return "", fmt.Errorf("unable to look up IP for host: %w", err)
	}
	if len(addr) == 0 {
		return "", fmt.Errorf("no IP found for host")
	}
	return addr[0].String(), nil
}

// Namecheap does not support IPv6 DDNS addresses.
func (service *namecheapDDNSService) GetHostIPv6(
	ctx context.Context,
	subdomain string,
	domain string,
) (string, error) {
	return "", fmt.Errorf("IPv6 not supported for namecheap")
}

// See [DDNSService.UpdateHostIPv4].
func (service *namecheapDDNSService) UpdateHostIPv4(
	ctx context.Context,
	subdomain string,
	domain string,
	ip string,
) error {
	return service.client.UpdateHostIPv4(ctx, subdomain, domain, ip)
}

// Namecheap does not support IPv6 DDNS addresses.
func (service *namecheapDDNSService) UpdateHostIPv6(
	ctx context.Context,
	subdomain string,
	domain string,
	ip string,
) error {
	return fmt.Errorf("IPv6 not supported for namecheap")
}

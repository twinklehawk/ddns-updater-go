// Package namecheap provides a client to update Namecheap DDNS IP addresses.
package namecheap

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const (
	defaultBaseURL = "https://dynamicdns.park-your-domain.com"
)

// NamecheapDDNSClient implements calls to update Namecheap DDNS records.
type NamecheapDDNSClient struct {
	httpClient *http.Client
	baseURL    string
	password   string
}

// NewClient builds a new [NamecheapDDNSClient] instance.
//
// If baseURL is empty, the default ipify URL is used.
func NewClient(baseURL string, password string) *NamecheapDDNSClient {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	return &NamecheapDDNSClient{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    baseURL,
		password:   password,
	}
}

// NamecheapDDNSError indicates an error calling the Namecheap DDNS API.
type NamecheapDDNSError struct {
	StatusCode int
	Message    string
}

// Error returns the error string for a [NamecheapDDNSError] instance.
func (e *NamecheapDDNSError) Error() string {
	var message string
	if e.Message != "" {
		message = e.Message
	} else {
		message = "Unexpected error"
	}
	return fmt.Sprintf("Error calling Namecheap DDNS: %d - %s", e.StatusCode, message)
}

// UpdateHostIPv4 updates the IP address for a host (subdomain + domain) to the specified IP address.
// Namecheap only supports DDNS with IPv4 addresses.
func (client *NamecheapDDNSClient) UpdateHostIPv4(
	ctx context.Context,
	subdomain string,
	domain string,
	ip string,
) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, client.baseURL+"/update", http.NoBody)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	q := req.URL.Query()
	q.Add("host", subdomain)
	q.Add("domain", domain)
	q.Add("password", client.password)
	q.Add("ip", ip)
	req.URL.RawQuery = q.Encode()

	resp, err := client.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute request: %w", err)
	}
	defer func() {
		err = errors.Join(err, resp.Body.Close())
	}()

	if resp.StatusCode != http.StatusOK {
		return &NamecheapDDNSError{
			StatusCode: resp.StatusCode,
			Message:    fmt.Sprintf("status %d", resp.StatusCode),
		}
	}

	return err
}

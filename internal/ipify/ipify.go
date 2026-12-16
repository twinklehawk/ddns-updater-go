// Package ipify provides a client for calling Ipify APIs.
// A client instance can be created by calling [NewClient].
package ipify

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"time"
)

const (
	defaultBaseURL     = "https://api.ipify.org"
	defaultIPv6BaseURL = "https://api6.ipify.org"
	defaultUserAgent   = "ddns-updater-go"
)

// IpifyClient implements calls to Ipify APIs.
type IpifyClient struct {
	httpClient  *http.Client
	baseURL     string
	ipv6BaseURL string
	userAgent   string
}

// Option configures an [IpifyClient].
type Option func(*IpifyClient)

// WithBaseURL sets the base URL used for retrieving an IPv4 address. By default, "https://api.ipify.org" is used.
// Empty values are ignored.
func WithBaseURL(baseURL string) Option {
	return func(c *IpifyClient) {
		if baseURL != "" {
			c.baseURL = baseURL
		}
	}
}

// WithIPv6BaseURL sets the base URL used for retrieving an IPv6 address. By default, "https://api64.ipify.org" is used.
// Empty values are ignored.
func WithIPv6BaseURL(baseURL string) Option {
	return func(c *IpifyClient) {
		if baseURL != "" {
			c.ipv6BaseURL = baseURL
		}
	}
}

// WithHTTPClient sets the [http.Client] used to send requests. By default, a client with a
// 30 second timeout is used. A nil client is ignored.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *IpifyClient) {
		if httpClient != nil {
			c.httpClient = httpClient
		}
	}
}

// WithUserAgent sets the User-Agent header sent with requests. By default, "ddns-updater-go" is used.
func WithUserAgent(userAgent string) Option {
	return func(c *IpifyClient) {
		c.userAgent = userAgent
	}
}

// NewClient builds a new [IpifyClient] instance.
func NewClient(opts ...Option) *IpifyClient {
	c := &IpifyClient{
		httpClient:  &http.Client{Timeout: 30 * time.Second},
		baseURL:     defaultBaseURL,
		ipv6BaseURL: defaultIPv6BaseURL,
		userAgent:   defaultUserAgent,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// IpifyError indicates an error calling an Ipify API.
type IpifyError struct {
	// StatusCode is the status code returned from the API or 500 if not known.
	StatusCode int
	// Message is the response body returned from the API if one was provided.
	Message string
}

// Error returns the error string for an [IpifyError] instance.
func (e *IpifyError) Error() string {
	var message string
	if e.Message != "" {
		message = e.Message
	} else {
		message = "unexpected error"
	}
	return fmt.Sprintf("error calling Ipify: %d - %s", e.StatusCode, message)
}

// GetCurrentIp returns the current WAN IP address
func (client *IpifyClient) GetCurrentIP(ctx context.Context) ([]net.IP, error) {
	ipv4, err := client.fetchIp(ctx, client.baseURL)
	if err != nil {
		return nil, fmt.Errorf("fetching ipv4: %w", err)
	}
	ipv6, err := client.fetchIp(ctx, client.ipv6BaseURL)
	if err != nil {
		// this request will fail if the current system does not have an IPv6 address
		slog.Warn("fetching ipv6", slog.Any("error", err))
	}
	parsedIPv4 := net.ParseIP(ipv4)
	parsedIPv6 := net.ParseIP(ipv6)

	ips := make([]net.IP, 0, 2)
	if parsedIPv4 != nil {
		ips = append(ips, parsedIPv4)
	}
	if parsedIPv6 != nil {
		ips = append(ips, parsedIPv6)
	}

	return ips, nil
}

func (c *IpifyClient) fetchIp(ctx context.Context, url string) (_ string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Accept", "text/plain")
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to execute request: %w", err)
	}

	defer func() {
		err = errors.Join(err, resp.Body.Close())
	}()

	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", &IpifyError{
			StatusCode: resp.StatusCode,
			Message:    string(respData),
		}
	}

	return string(respData), nil
}

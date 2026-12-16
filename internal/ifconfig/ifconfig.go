// Package ifconfig provides a client for calling IfConfig APIs.
// A client instance can be created by calling [NewClient].
package ifconfig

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
	defaultBaseURL   = "https://ifconfig.me"
	defaultUserAgent = "ddns-updater-go"
)

// IfConfigClient implements calls to IfConfig APIs.
type IfConfigClient struct {
	httpClient *http.Client
	baseURL    string
	userAgent  string
}

// Option configures an [IfConfigClient].
type Option func(*IfConfigClient)

// WithBaseURL sets the base URL of the IfConfig API. By default, "https://ifconfig.me" is used.
// Empty values are ignored.
func WithBaseURL(baseURL string) Option {
	return func(c *IfConfigClient) {
		if baseURL != "" {
			c.baseURL = baseURL
		}
	}
}

// WithHTTPClient sets the [http.Client] used to send requests. By default, a client with a
// 30 second timeout is used. A nil client is ignored.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *IfConfigClient) {
		if httpClient != nil {
			c.httpClient = httpClient
		}
	}
}

// WithUserAgent sets the User-Agent header sent with requests. By default, "ddns-updater-go" is used.
func WithUserAgent(userAgent string) Option {
	return func(c *IfConfigClient) {
		c.userAgent = userAgent
	}
}

// NewClient builds a new [IfConfigClient] instance.
func NewClient(opts ...Option) *IfConfigClient {
	c := &IfConfigClient{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    defaultBaseURL,
		userAgent:  defaultUserAgent,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// IfConfigError indicates an error calling an IfConfig API.
type IfConfigError struct {
	// StatusCode is the status code returned from the API or 500 if not known.
	StatusCode int
	// Message is the response body returned from the API if one was provided.
	Message string
}

// Error returns the error string for an [IfConfigError] instance.
func (e *IfConfigError) Error() string {
	var message string
	if e.Message != "" {
		message = e.Message
	} else {
		message = "Unexpected error"
	}
	return fmt.Sprintf("Error calling IfConfig: %d - %s", e.StatusCode, message)
}

// GetCurrentIp returns the current WAN IP address
func (client *IfConfigClient) GetCurrentIP(ctx context.Context) (_ []net.IP, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, client.baseURL+"/ip", http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Accept", "text/plain")
	if client.userAgent != "" {
		req.Header.Set("User-Agent", client.userAgent)
	}
	resp, err := client.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer func() {
		err = errors.Join(err, resp.Body.Close())
	}()

	respData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, &IfConfigError{
			StatusCode: resp.StatusCode,
			Message:    string(respData),
		}
	}
	respText := string(respData)
	ip := net.ParseIP(respText)
	if ip == nil {
		slog.Warn("ignoring invalid ifconfig IP", slog.String("ip", respText))
		return []net.IP{}, nil
	}

	return []net.IP{ip}, err
}

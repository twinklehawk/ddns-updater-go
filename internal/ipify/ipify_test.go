package ipify

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewClientDefaults(t *testing.T) {
	client := NewClient()

	if client.baseURL != defaultBaseURL {
		t.Errorf("expected baseURL %q, got %q", defaultBaseURL, client.baseURL)
	}
	if client.ipv6BaseURL != defaultIPv6BaseURL {
		t.Errorf("expected ipv6BaseURL %q, got %q", defaultIPv6BaseURL, client.ipv6BaseURL)
	}
	if client.userAgent != defaultUserAgent {
		t.Errorf("expected userAgent %q, got %q", defaultUserAgent, client.userAgent)
	}
	if client.httpClient == nil {
		t.Fatalf("expected default httpClient, got nil")
	}
	if client.httpClient.Timeout != 30*time.Second {
		t.Errorf("expected default timeout 30s, got %s", client.httpClient.Timeout)
	}
}

func TestNewClientWithOptions(t *testing.T) {
	httpClient := &http.Client{Timeout: 5 * time.Second}

	client := NewClient(
		WithBaseURL("http://ipv4.example.com"),
		WithIPv6BaseURL("http://ipv6.example.com"),
		WithHTTPClient(httpClient),
		WithUserAgent("custom-agent"),
	)

	if client.baseURL != "http://ipv4.example.com" {
		t.Errorf("expected baseURL %q, got %q", "http://ipv4.example.com", client.baseURL)
	}
	if client.ipv6BaseURL != "http://ipv6.example.com" {
		t.Errorf("expected ipv6BaseURL %q, got %q", "http://ipv6.example.com", client.ipv6BaseURL)
	}
	if client.httpClient != httpClient {
		t.Errorf("expected provided httpClient to be used")
	}
	if client.userAgent != "custom-agent" {
		t.Errorf("expected userAgent %q, got %q", "custom-agent", client.userAgent)
	}
}

func TestNewClientIgnoresEmptyOptions(t *testing.T) {
	client := NewClient(
		WithBaseURL(""),
		WithIPv6BaseURL(""),
		WithHTTPClient(nil),
	)

	if client.baseURL != defaultBaseURL {
		t.Errorf("expected baseURL %q, got %q", defaultBaseURL, client.baseURL)
	}
	if client.ipv6BaseURL != defaultIPv6BaseURL {
		t.Errorf("expected ipv6BaseURL %q, got %q", defaultIPv6BaseURL, client.ipv6BaseURL)
	}
	if client.httpClient == nil {
		t.Errorf("expected default httpClient to be kept, got nil")
	}
}

func TestNewClientOptionsAppliedInOrder(t *testing.T) {
	client := NewClient(
		WithBaseURL("http://first.example.com"),
		WithBaseURL("http://second.example.com"),
	)

	if client.baseURL != "http://second.example.com" {
		t.Errorf("expected last option to win, got %q", client.baseURL)
	}
}

// newIPServer starts a test server that responds to every request with the given status and body.
func newIPServer(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(status)
		if _, err := w.Write([]byte(body)); err != nil {
			t.Errorf("unable to write response body: %v", err)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func TestGetCurrentIP(t *testing.T) {
	checkRequest := func(w http.ResponseWriter, r *http.Request, body string) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET request, got %s", r.Method)
		}
		if path := r.URL.Path; path != "/" {
			t.Errorf("expected path '/', got %s", path)
		}
		if accept := r.Header.Get("Accept"); accept != "text/plain" {
			t.Errorf("expected accept header text/plain, got %s", accept)
		}
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	}
	ipv4Server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkRequest(w, r, "192.168.1.1")
	}))
	defer ipv4Server.Close()
	ipv6Server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkRequest(w, r, "2001:db8::1")
	}))
	defer ipv6Server.Close()

	client := NewClient(WithBaseURL(ipv4Server.URL), WithIPv6BaseURL(ipv6Server.URL))

	ips, err := client.GetCurrentIP(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []net.IP{net.ParseIP("192.168.1.1"), net.ParseIP("2001:db8::1")}
	assertIPs(t, expected, ips)
}

func TestGetCurrentIPIgnoresInvalidAddresses(t *testing.T) {
	ipv4Server := newIPServer(t, http.StatusOK, "192.168.1.1")
	ipv6Server := newIPServer(t, http.StatusOK, "not-an-ip")

	client := NewClient(WithBaseURL(ipv4Server.URL), WithIPv6BaseURL(ipv6Server.URL))

	ips, err := client.GetCurrentIP(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertIPs(t, []net.IP{net.ParseIP("192.168.1.1")}, ips)
}

func TestGetCurrentIPUsesProvidedHTTPClient(t *testing.T) {
	ipv4Server := newIPServer(t, http.StatusOK, "192.168.1.1")
	ipv6Server := newIPServer(t, http.StatusOK, "2001:db8::1")

	transport := &countingTransport{base: http.DefaultTransport}
	client := NewClient(
		WithBaseURL(ipv4Server.URL),
		WithIPv6BaseURL(ipv6Server.URL),
		WithHTTPClient(&http.Client{Transport: transport}),
	)

	if _, err := client.GetCurrentIP(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if transport.calls != 2 {
		t.Errorf("expected provided http client to be used twice, got %d calls", transport.calls)
	}
}

func TestGetCurrentIPUserAgent(t *testing.T) {
	tests := []struct {
		name     string
		opts     []Option
		expected string
	}{
		{name: "default", expected: defaultUserAgent},
		{name: "custom", opts: []Option{WithUserAgent("custom-agent")}, expected: "custom-agent"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if ua := r.Header.Get("User-Agent"); ua != tt.expected {
					t.Errorf("expected User-Agent %q, got %q", tt.expected, ua)
				}
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("192.168.1.1"))
			}))
			defer server.Close()

			opts := append([]Option{WithBaseURL(server.URL), WithIPv6BaseURL(server.URL)}, tt.opts...)
			client := NewClient(opts...)

			if _, err := client.GetCurrentIP(context.Background()); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestGetCurrentIPIPv4RequestFailure(t *testing.T) {
	ipv4Server := newIPServer(t, http.StatusInternalServerError, "Some error")
	ipv6Server := newIPServer(t, http.StatusOK, "2001:db8::1")

	client := NewClient(WithBaseURL(ipv4Server.URL), WithIPv6BaseURL(ipv6Server.URL))

	ips, err := client.GetCurrentIP(context.Background())
	if ips != nil {
		t.Errorf("expected nil response, got %v", ips)
	}
	if err == nil {
		t.Fatalf("missing expected error")
	}

	var e *IpifyError
	if !errors.As(err, &e) {
		t.Fatalf("expected *IpifyError in error chain, got %T: %v", err, err)
	}
	if e.StatusCode != http.StatusInternalServerError {
		t.Errorf("expected 500 response code, got %d", e.StatusCode)
	}
	if e.Message != "Some error" {
		t.Errorf("unexpected response body, got %s", e.Message)
	}
}

func TestGetCurrentIPIPv6RequestFailure(t *testing.T) {
	ipv4Server := newIPServer(t, http.StatusOK, "192.168.1.1")
	ipv6Server := newIPServer(t, http.StatusInternalServerError, "Some error")

	client := NewClient(WithBaseURL(ipv4Server.URL), WithIPv6BaseURL(ipv6Server.URL))

	ips, err := client.GetCurrentIP(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// an IPv6 failure is tolerated and only the IPv4 address is returned
	assertIPs(t, []net.IP{net.ParseIP("192.168.1.1")}, ips)
}

func TestGetCurrentIPIPv6Unreachable(t *testing.T) {
	ipv4Server := newIPServer(t, http.StatusOK, "192.168.1.1")
	// simulate a host without IPv6 connectivity: the IPv6 endpoint refuses connections
	ipv6Server := newIPServer(t, http.StatusOK, "2001:db8::1")
	ipv6URL := ipv6Server.URL
	ipv6Server.Close()

	client := NewClient(WithBaseURL(ipv4Server.URL), WithIPv6BaseURL(ipv6URL))

	ips, err := client.GetCurrentIP(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertIPs(t, []net.IP{net.ParseIP("192.168.1.1")}, ips)
}

func assertIPs(t *testing.T, expected, actual []net.IP) {
	t.Helper()
	if len(actual) != len(expected) {
		t.Fatalf("expected %v, got %v", expected, actual)
	}
	for i := range expected {
		if !expected[i].Equal(actual[i]) {
			t.Errorf("expected IP %d to be %v, got %v", i, expected[i], actual[i])
		}
	}
}

type countingTransport struct {
	base  http.RoundTripper
	calls int
}

func (t *countingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	t.calls++
	return t.base.RoundTrip(req)
}

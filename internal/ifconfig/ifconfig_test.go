package ifconfig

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
		WithBaseURL("http://ifconfig.example.com"),
		WithHTTPClient(httpClient),
		WithUserAgent("custom-agent"),
	)

	if client.baseURL != "http://ifconfig.example.com" {
		t.Errorf("expected baseURL %q, got %q", "http://ifconfig.example.com", client.baseURL)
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
		WithHTTPClient(nil),
	)

	if client.baseURL != defaultBaseURL {
		t.Errorf("expected baseURL %q, got %q", defaultBaseURL, client.baseURL)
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

func TestGetCurrentIP(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET request, got %s", r.Method)
		}
		if path := r.URL.Path; path != "/ip" {
			t.Errorf("expected path '/ip', got %s", path)
		}
		if accept := r.Header.Get("Accept"); accept != "text/plain" {
			t.Errorf("expected accept header text/plain, got %s", accept)
		}

		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte("192.168.1.1"))
		if err != nil {
			t.Errorf("unable to write response body: %v", err)
		}
	}))
	defer server.Close()

	client := NewClient(WithBaseURL(server.URL))

	ips, err := client.GetCurrentIP(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(ips) != 1 || !ips[0].Equal(net.ParseIP("192.168.1.1")) {
		t.Errorf("expected [192.168.1.1], got %v", ips)
	}
}

func TestGetCurrentIPInvalidAddress(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not-an-ip"))
	}))
	defer server.Close()

	client := NewClient(WithBaseURL(server.URL))

	ips, err := client.GetCurrentIP(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ips == nil || len(ips) != 0 {
		t.Errorf("expected empty non-nil slice, got %#v", ips)
	}
}

func TestGetCurrentIPUsesProvidedHTTPClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("192.168.1.1"))
	}))
	defer server.Close()

	transport := &countingTransport{base: http.DefaultTransport}
	client := NewClient(
		WithBaseURL(server.URL),
		WithHTTPClient(&http.Client{Transport: transport}),
	)

	if _, err := client.GetCurrentIP(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if transport.calls != 1 {
		t.Errorf("expected provided http client to be used once, got %d calls", transport.calls)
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

			opts := append([]Option{WithBaseURL(server.URL)}, tt.opts...)
			client := NewClient(opts...)

			if _, err := client.GetCurrentIP(context.Background()); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestGetCurrentIPRequestFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusInternalServerError)
		_, err := w.Write([]byte("Some error"))
		if err != nil {
			t.Errorf("unable to write response body: %v", err)
		}
	}))
	defer server.Close()

	client := NewClient(WithBaseURL(server.URL))

	ips, err := client.GetCurrentIP(context.Background())
	if ips != nil {
		t.Errorf("expected nil response, got %v", ips)
	}
	if err == nil {
		t.Fatalf("missing expected error")
	}

	var e *IfConfigError
	if !errors.As(err, &e) {
		t.Fatalf("expected *IfConfigError in error chain, got %T: %v", err, err)
	}
	if e.StatusCode != http.StatusInternalServerError {
		t.Errorf("expected 500 response code, got %d", e.StatusCode)
	}
	if e.Message != "Some error" {
		t.Errorf("unexpected response body, got %s", e.Message)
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

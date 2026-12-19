package ipify

import (
	"context"
	"errors"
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

// fetchTests lists the fetch methods along with the option that configures the URL each one should call.
var fetchTests = []struct {
	name         string
	fetch        func(*IpifyClient, context.Context) (string, error)
	withURL      func(string) Option
	withOtherURL func(string) Option
	ip           string
}{
	{
		name:         "FetchIPv4",
		fetch:        (*IpifyClient).FetchIPv4,
		withURL:      WithBaseURL,
		withOtherURL: WithIPv6BaseURL,
		ip:           "192.168.1.1",
	},
	{
		name:         "FetchIPv6",
		fetch:        (*IpifyClient).FetchIPv6,
		withURL:      WithIPv6BaseURL,
		withOtherURL: WithBaseURL,
		ip:           "2001:db8::1",
	},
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

func TestFetch(t *testing.T) {
	for _, tt := range fetchTests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
				_, _ = w.Write([]byte(tt.ip))
			}))
			defer server.Close()
			// the URL for the other address family should not be used
			otherServer := newIPServer(t, http.StatusOK, "wrong server")

			client := NewClient(tt.withURL(server.URL), tt.withOtherURL(otherServer.URL))

			ip, err := tt.fetch(client, context.Background())
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if ip != tt.ip {
				t.Errorf("expected %q, got %q", tt.ip, ip)
			}
		})
	}
}

func TestFetchUsesProvidedHTTPClient(t *testing.T) {
	for _, tt := range fetchTests {
		t.Run(tt.name, func(t *testing.T) {
			server := newIPServer(t, http.StatusOK, tt.ip)
			transport := &countingTransport{base: http.DefaultTransport}
			client := NewClient(
				tt.withURL(server.URL),
				WithHTTPClient(&http.Client{Transport: transport}),
			)

			if _, err := tt.fetch(client, context.Background()); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if transport.calls != 1 {
				t.Errorf("expected provided http client to be used once, got %d calls", transport.calls)
			}
		})
	}
}

func TestFetchUserAgent(t *testing.T) {
	userAgentTests := []struct {
		name     string
		opts     []Option
		expected string
	}{
		{name: "default", expected: defaultUserAgent},
		{name: "custom", opts: []Option{WithUserAgent("custom-agent")}, expected: "custom-agent"},
	}

	for _, tt := range fetchTests {
		for _, uaTest := range userAgentTests {
			t.Run(tt.name+"/"+uaTest.name, func(t *testing.T) {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if ua := r.Header.Get("User-Agent"); ua != uaTest.expected {
						t.Errorf("expected User-Agent %q, got %q", uaTest.expected, ua)
					}
					_, _ = w.Write([]byte(tt.ip))
				}))
				defer server.Close()

				opts := append([]Option{tt.withURL(server.URL)}, uaTest.opts...)
				client := NewClient(opts...)

				if _, err := tt.fetch(client, context.Background()); err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			})
		}
	}
}

func TestFetchErrorResponse(t *testing.T) {
	for _, tt := range fetchTests {
		t.Run(tt.name, func(t *testing.T) {
			server := newIPServer(t, http.StatusInternalServerError, "Some error")
			client := NewClient(tt.withURL(server.URL))

			ip, err := tt.fetch(client, context.Background())
			if ip != "" {
				t.Errorf("expected empty response, got %q", ip)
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
		})
	}
}

func TestFetchUnreachable(t *testing.T) {
	for _, tt := range fetchTests {
		t.Run(tt.name, func(t *testing.T) {
			// a closed server refuses connections, like a host without connectivity for the address family
			server := newIPServer(t, http.StatusOK, tt.ip)
			server.Close()
			client := NewClient(tt.withURL(server.URL))

			ip, err := tt.fetch(client, context.Background())
			if err == nil {
				t.Fatalf("missing expected error")
			}
			if ip != "" {
				t.Errorf("expected empty response, got %q", ip)
			}
		})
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

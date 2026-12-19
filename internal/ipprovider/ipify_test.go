package ipprovider

import (
	"context"
	"errors"
	"net"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/twinklehawk/ddns-updater-go/internal/ipify"
	"github.com/twinklehawk/ddns-updater-go/internal/mocks"
)

func TestNewIpifyProvider(t *testing.T) {
	client := ipify.NewClient()

	provider := NewIpifyProvider(client)

	if provider.client != client {
		t.Errorf("expected provided client to be used")
	}
}

func TestIpifyGetCurrentIP(t *testing.T) {
	tests := []struct {
		name     string
		ipv4     string
		ipv6     string
		ipv6Err  error
		expected []string
	}{
		{
			name:     "both addresses",
			ipv4:     "192.168.1.1",
			ipv6:     "2001:db8::1",
			expected: []string{"192.168.1.1", "2001:db8::1"},
		},
		{
			name:     "IPv6 failure is tolerated",
			ipv4:     "192.168.1.1",
			ipv6Err:  errors.New("no IPv6 connectivity"),
			expected: []string{"192.168.1.1"},
		},
		{
			name:     "invalid IPv4 is ignored",
			ipv4:     "not-an-ip",
			ipv6:     "2001:db8::1",
			expected: []string{"2001:db8::1"},
		},
		{
			name:     "invalid IPv6 is ignored",
			ipv4:     "192.168.1.1",
			ipv6:     "not-an-ip",
			expected: []string{"192.168.1.1"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := mocks.NewMockIpifyClient(gomock.NewController(t))
			client.EXPECT().FetchIPv4(gomock.Any()).Return(tt.ipv4, nil)
			client.EXPECT().FetchIPv6(gomock.Any()).Return(tt.ipv6, tt.ipv6Err)
			provider := &IpifyCurrentIPProvider{client: client}

			ips, err := provider.GetCurrentIP(context.Background())
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(ips) != len(tt.expected) {
				t.Fatalf("expected %v, got %v", tt.expected, ips)
			}
			for i, expected := range tt.expected {
				if !ips[i].Equal(net.ParseIP(expected)) {
					t.Errorf("expected IP %d to be %s, got %v", i, expected, ips[i])
				}
			}
		})
	}
}

func TestIpifyGetCurrentIPIPv4Failure(t *testing.T) {
	expectedErr := errors.New("request failed")
	client := mocks.NewMockIpifyClient(gomock.NewController(t))
	client.EXPECT().FetchIPv4(gomock.Any()).Return("", expectedErr)
	client.EXPECT().FetchIPv6(gomock.Any()).Return("2001:db8::1", nil).AnyTimes()
	provider := &IpifyCurrentIPProvider{client: client}

	ips, err := provider.GetCurrentIP(context.Background())
	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error wrapping %v, got %v", expectedErr, err)
	}
	if ips != nil {
		t.Errorf("expected nil response, got %v", ips)
	}
}

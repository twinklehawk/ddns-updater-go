package ipprovider

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/greatliontech/porkbun-go"
	"go.uber.org/mock/gomock"

	"github.com/twinklehawk/ddns-updater-go/internal/mocks"
)

func TestNewPorkbunProvider(t *testing.T) {
	client := porkbun.NewClient("key", "secret")
	v4Client := porkbun.NewClient("key", "secret")

	provider := NewPorkbunProvider(client, v4Client)

	if provider.client != client {
		t.Errorf("expected provided client to be used")
	}
	if provider.v4Client != v4Client {
		t.Errorf("expected provided v4Client to be used")
	}
}

func TestPorkbunGetCurrentIP(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		// v4IP is the address returned by the IPv4 client. If empty, the IPv4 client should not be called.
		v4IP     string
		expected []string
	}{
		{
			name:     "IPv4 only",
			ip:       "192.168.1.1",
			expected: []string{"192.168.1.1"},
		},
		{
			name:     "IPv6 and IPv4",
			ip:       "2001:db8::1",
			v4IP:     "192.168.1.1",
			expected: []string{"192.168.1.1", "2001:db8::1"},
		},
		{
			name:     "invalid address is ignored",
			ip:       "not-an-ip",
			expected: []string{},
		},
		{
			name:     "invalid address from IPv4 client is ignored",
			ip:       "2001:db8::1",
			v4IP:     "not-an-ip",
			expected: []string{"2001:db8::1"},
		},
		{
			name:     "IPv6 address from IPv4 client is ignored",
			ip:       "2001:db8::1",
			v4IP:     "2001:db8::2",
			expected: []string{"2001:db8::1"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			client := mocks.NewMockPorkbunProviderClient(ctrl)
			client.EXPECT().Ping(gomock.Any()).Return(&porkbun.PingResponse{YourIP: tt.ip}, nil)
			v4Client := mocks.NewMockPorkbunProviderClient(ctrl)
			if tt.v4IP != "" {
				v4Client.EXPECT().Ping(gomock.Any()).Return(&porkbun.PingResponse{YourIP: tt.v4IP}, nil)
			}
			provider := &PorkbunCurrentIPProvider{client: client, v4Client: v4Client}

			ips, err := provider.GetCurrentIP(context.Background())
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if ips == nil {
				t.Errorf("expected non-nil slice")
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

func TestPorkbunGetCurrentIPFailure(t *testing.T) {
	expectedErr := errors.New("request failed")
	ctrl := gomock.NewController(t)
	client := mocks.NewMockPorkbunProviderClient(ctrl)
	client.EXPECT().Ping(gomock.Any()).Return(nil, expectedErr)
	// the IPv4 client should not be called
	v4Client := mocks.NewMockPorkbunProviderClient(ctrl)
	provider := &PorkbunCurrentIPProvider{client: client, v4Client: v4Client}

	ips, err := provider.GetCurrentIP(context.Background())
	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error wrapping %v, got %v", expectedErr, err)
	}
	if ips != nil {
		t.Errorf("expected nil response, got %v", ips)
	}
}

func TestPorkbunGetCurrentIPIPv4ClientFailure(t *testing.T) {
	expectedErr := errors.New("request failed")
	ctrl := gomock.NewController(t)
	client := mocks.NewMockPorkbunProviderClient(ctrl)
	client.EXPECT().Ping(gomock.Any()).Return(&porkbun.PingResponse{YourIP: "2001:db8::1"}, nil)
	v4Client := mocks.NewMockPorkbunProviderClient(ctrl)
	v4Client.EXPECT().Ping(gomock.Any()).Return(nil, expectedErr)
	provider := &PorkbunCurrentIPProvider{client: client, v4Client: v4Client}

	ips, err := provider.GetCurrentIP(context.Background())
	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error wrapping %v, got %v", expectedErr, err)
	}
	if ips != nil {
		t.Errorf("expected nil response, got %v", ips)
	}
}

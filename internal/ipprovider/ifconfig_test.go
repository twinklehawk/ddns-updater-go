package ipprovider

import (
	"context"
	"errors"
	"net"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/twinklehawk/ddns-updater-go/internal/ifconfig"
	"github.com/twinklehawk/ddns-updater-go/internal/mocks"
)

func TestNewIfConfigProvider(t *testing.T) {
	client := ifconfig.NewClient()

	provider := NewIfConfigProvider(client)

	if provider.client != client {
		t.Errorf("expected provided client to be used")
	}
}

func TestIfConfigGetCurrentIP(t *testing.T) {
	for _, expected := range []string{"192.168.1.1", "2001:db8::1"} {
		t.Run(expected, func(t *testing.T) {
			client := mocks.NewMockIfConfigClient(gomock.NewController(t))
			client.EXPECT().GetIP(gomock.Any()).Return(expected, nil)
			provider := &IfConfigCurrentIPProvider{client: client}

			ips, err := provider.GetCurrentIP(context.Background())
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(ips) != 1 || !ips[0].Equal(net.ParseIP(expected)) {
				t.Errorf("expected [%s], got %v", expected, ips)
			}
		})
	}
}

func TestIfConfigGetCurrentIPInvalidAddress(t *testing.T) {
	client := mocks.NewMockIfConfigClient(gomock.NewController(t))
	client.EXPECT().GetIP(gomock.Any()).Return("not-an-ip", nil)
	provider := &IfConfigCurrentIPProvider{client: client}

	ips, err := provider.GetCurrentIP(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ips == nil || len(ips) != 0 {
		t.Errorf("expected empty non-nil slice, got %#v", ips)
	}
}

func TestIfConfigGetCurrentIPFailure(t *testing.T) {
	expectedErr := errors.New("request failed")
	client := mocks.NewMockIfConfigClient(gomock.NewController(t))
	client.EXPECT().GetIP(gomock.Any()).Return("", expectedErr)
	provider := &IfConfigCurrentIPProvider{client: client}

	ips, err := provider.GetCurrentIP(context.Background())
	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error wrapping %v, got %v", expectedErr, err)
	}
	if ips != nil {
		t.Errorf("expected nil response, got %v", ips)
	}
}

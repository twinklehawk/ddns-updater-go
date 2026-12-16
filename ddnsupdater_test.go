package main

import (
	"errors"
	"net"
	"testing"

	"github.com/twinklehawk/ddns-updater-go/internal/config"
	"github.com/twinklehawk/ddns-updater-go/internal/ddnsservice"
	"github.com/twinklehawk/ddns-updater-go/internal/ipprovider"
	"github.com/twinklehawk/ddns-updater-go/internal/mocks"
	"go.uber.org/mock/gomock"
)

func newTestUpdater(
	ctrl *gomock.Controller,
	ips []net.IP,
) (ddnsUpdater, *mocks.MockDDNSService) {
	mockIPProvider := mocks.NewMockCurrentIPProvider(ctrl)
	mockIPProvider.EXPECT().GetCurrentIP(gomock.Any()).Return(ips, nil)
	mockDDNSService := mocks.NewMockDDNSService(ctrl)
	updater := ddnsUpdater{
		ipProviders:  []ipprovider.CurrentIPProvider{mockIPProvider},
		ddnsServices: map[string]ddnsservice.DDNSService{"test": mockDDNSService},
	}
	return updater, mockDDNSService
}

func TestProcessDDNSEntry_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	updater, mockDDNSService := newTestUpdater(ctrl, []net.IP{net.ParseIP("192.168.1.2")})
	mockDDNSService.EXPECT().GetHostIPv4(gomock.Any(), "test", "test.com").Return("192.168.1.1", nil)
	mockDDNSService.EXPECT().UpdateHostIPv4(gomock.Any(), "test", "test.com", "192.168.1.2").Return(nil)
	entry := config.DDNSConfig{Domain: "test.com", Provider: "test", Subdomains: []string{"test"}, SetIPv4: true}

	if err := updater.processDDNSEntry(entry); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProcessDDNSEntry_UnchangedIP(t *testing.T) {
	ctrl := gomock.NewController(t)
	updater, mockDDNSService := newTestUpdater(ctrl, []net.IP{net.ParseIP("192.168.1.1")})
	mockDDNSService.EXPECT().GetHostIPv4(gomock.Any(), "test", "test.com").Return("192.168.1.1", nil)
	// no update call should be made since IPs are equal
	entry := config.DDNSConfig{Domain: "test.com", Provider: "test", Subdomains: []string{"test"}, SetIPv4: true}

	if err := updater.processDDNSEntry(entry); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProcessDDNSEntry_IPv6Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	updater, mockDDNSService := newTestUpdater(ctrl, []net.IP{net.ParseIP("2001:db8::2")})
	mockDDNSService.EXPECT().GetHostIPv6(gomock.Any(), "test", "test.com").Return("2001:db8::1", nil)
	mockDDNSService.EXPECT().UpdateHostIPv6(gomock.Any(), "test", "test.com", "2001:db8::2").Return(nil)
	entry := config.DDNSConfig{Domain: "test.com", Provider: "test", Subdomains: []string{"test"}, SetIPv6: true}

	if err := updater.processDDNSEntry(entry); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProcessDDNSEntry_IPv6Unchanged(t *testing.T) {
	ctrl := gomock.NewController(t)
	updater, mockDDNSService := newTestUpdater(ctrl, []net.IP{net.ParseIP("2001:db8::1")})
	mockDDNSService.EXPECT().GetHostIPv6(gomock.Any(), "test", "test.com").Return("2001:db8::1", nil)
	entry := config.DDNSConfig{Domain: "test.com", Provider: "test", Subdomains: []string{"test"}, SetIPv6: true}

	if err := updater.processDDNSEntry(entry); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProcessDDNSEntry_IPv4AndIPv6(t *testing.T) {
	ctrl := gomock.NewController(t)
	updater, mockDDNSService := newTestUpdater(ctrl, []net.IP{net.ParseIP("192.168.1.2"), net.ParseIP("2001:db8::2")})
	mockDDNSService.EXPECT().GetHostIPv4(gomock.Any(), "test", "test.com").Return("192.168.1.1", nil)
	mockDDNSService.EXPECT().UpdateHostIPv4(gomock.Any(), "test", "test.com", "192.168.1.2").Return(nil)
	mockDDNSService.EXPECT().GetHostIPv6(gomock.Any(), "test", "test.com").Return("2001:db8::1", nil)
	mockDDNSService.EXPECT().UpdateHostIPv6(gomock.Any(), "test", "test.com", "2001:db8::2").Return(nil)
	entry := config.DDNSConfig{
		Domain: "test.com", Provider: "test", Subdomains: []string{"test"}, SetIPv4: true, SetIPv6: true,
	}

	if err := updater.processDDNSEntry(entry); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProcessDDNSEntry_MissingIPv6(t *testing.T) {
	ctrl := gomock.NewController(t)
	updater, _ := newTestUpdater(ctrl, []net.IP{net.ParseIP("192.168.1.2")})
	// no service calls should be made since no IPv6 address is available
	entry := config.DDNSConfig{Domain: "test.com", Provider: "test", Subdomains: []string{"test"}, SetIPv6: true}

	if err := updater.processDDNSEntry(entry); err == nil {
		t.Fatalf("expected error when no IPv6 address is available")
	}
}

func TestProcessDDNSEntry_MissingIPv4(t *testing.T) {
	ctrl := gomock.NewController(t)
	updater, _ := newTestUpdater(ctrl, []net.IP{net.ParseIP("2001:db8::2")})
	entry := config.DDNSConfig{Domain: "test.com", Provider: "test", Subdomains: []string{"test"}, SetIPv4: true}

	if err := updater.processDDNSEntry(entry); err == nil {
		t.Fatalf("expected error when no IPv4 address is available")
	}
}

func TestProcessDDNSEntry_UpdateFailure(t *testing.T) {
	ctrl := gomock.NewController(t)
	updater, mockDDNSService := newTestUpdater(ctrl, []net.IP{net.ParseIP("192.168.1.2")})
	mockDDNSService.EXPECT().GetHostIPv4(gomock.Any(), "test", "test.com").Return("192.168.1.1", nil)
	mockDDNSService.EXPECT().UpdateHostIPv4(gomock.Any(), "test", "test.com", "192.168.1.2").
		Return(errors.New("update failed"))
	entry := config.DDNSConfig{Domain: "test.com", Provider: "test", Subdomains: []string{"test"}, SetIPv4: true}

	if err := updater.processDDNSEntry(entry); err == nil {
		t.Fatalf("expected error when update fails")
	}
}

func TestProcessDDNSEntry_FallsBackToNextProvider(t *testing.T) {
	ctrl := gomock.NewController(t)
	failingProvider := mocks.NewMockCurrentIPProvider(ctrl)
	failingProvider.EXPECT().GetCurrentIP(gomock.Any()).Return(nil, errors.New("provider down"))
	workingProvider := mocks.NewMockCurrentIPProvider(ctrl)
	workingProvider.EXPECT().GetCurrentIP(gomock.Any()).Return([]net.IP{net.ParseIP("192.168.1.1")}, nil)
	mockDDNSService := mocks.NewMockDDNSService(ctrl)
	mockDDNSService.EXPECT().GetHostIPv4(gomock.Any(), "test", "test.com").Return("192.168.1.1", nil)
	updater := ddnsUpdater{
		ipProviders:  []ipprovider.CurrentIPProvider{failingProvider, workingProvider},
		ddnsServices: map[string]ddnsservice.DDNSService{"test": mockDDNSService},
	}
	entry := config.DDNSConfig{Domain: "test.com", Provider: "test", Subdomains: []string{"test"}, SetIPv4: true}

	if err := updater.processDDNSEntry(entry); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestProcessDDNSEntry_UnsupportedProvider(t *testing.T) {
	updater := ddnsUpdater{ddnsServices: map[string]ddnsservice.DDNSService{}}
	entry := config.DDNSConfig{Domain: "test.com", Provider: "unknown", Subdomains: []string{"test"}, SetIPv4: true}

	if err := updater.processDDNSEntry(entry); err == nil {
		t.Fatalf("expected error for unsupported provider")
	}
}

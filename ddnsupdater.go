package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"slices"

	"github.com/twinklehawk/ddns-updater-go/internal/config"
	"github.com/twinklehawk/ddns-updater-go/internal/ddnsservice"
	"github.com/twinklehawk/ddns-updater-go/internal/ipprovider"
)

// A ddnsUpdater updates DNS records for hosts to the current IP address.
// The [ddnsUpdater.processDDNSEntry] function is the entry point for updating DDNS data.
type ddnsUpdater struct {
	ipProviders  []ipprovider.CurrentIPProvider
	ddnsServices map[string]ddnsservice.DDNSService
}

func (updater ddnsUpdater) processDDNSEntry(ddnsEntry config.DDNSConfig) error {
	service := updater.ddnsServices[ddnsEntry.Provider]
	if service == nil {
		return fmt.Errorf("ddns provider not supported: %s", ddnsEntry.Provider)
	}

	currentIPs, err := updater.getCurrentIPAddresses()
	if err != nil {
		return err
	}
	slog.Info("retrieved current IP addresses", slog.String("ips", fmt.Sprintf("%v", currentIPs)))
	var ipv4 string
	if ddnsEntry.SetIPv4 {
		ip := findIPv4Address(currentIPs)
		if ip == nil {
			return fmt.Errorf("no current IPv4 found")
		}
		ipv4 = ip.String()
	}
	var ipv6 string
	if ddnsEntry.SetIPv6 {
		ip := findIPv6Address(currentIPs)
		if ip == nil {
			return fmt.Errorf("no current IPv6 found")
		}
		ipv6 = ip.String()
	}

	failedCount := 0
	for _, subdomain := range ddnsEntry.Subdomains {
		if ipv4 != "" {
			err := processDDNSHostIPv4(subdomain, ddnsEntry.Domain, ipv4, service)
			if err != nil {
				slog.Error("failed to process IPv4 for subdomain", slog.String("subdomain", subdomain), slog.Any("error", err))
				failedCount++
			}
		}
		if ipv6 != "" {
			err := processDDNSHostIPv6(subdomain, ddnsEntry.Domain, ipv6, service)
			if err != nil {
				slog.Error("failed to process IPv6 for subdomain", slog.String("subdomain", subdomain), slog.Any("error", err))
				failedCount++
			}
		}
	}
	if failedCount != 0 {
		return fmt.Errorf("failed to update %d DDNS hosts", failedCount)
	}

	return nil
}

func (updater ddnsUpdater) getCurrentIPAddresses() ([]net.IP, error) {
	var currentIPs []net.IP
	for _, provider := range updater.ipProviders {
		ips, err := provider.GetCurrentIP(context.Background())
		if err != nil {
			slog.Warn("failed to get IP from provider", slog.Any("error", err))
		} else {
			currentIPs = ips
			break
		}
	}
	if currentIPs == nil {
		return nil, fmt.Errorf("unable to get current ip")
	}
	return currentIPs, nil
}

func findIPv4Address(ips []net.IP) net.IP {
	i := slices.IndexFunc(ips, func(ip net.IP) bool { return ip.To4() != nil })
	if i == -1 {
		return nil
	}
	return ips[i]
}

func findIPv6Address(ips []net.IP) net.IP {
	i := slices.IndexFunc(ips, func(ip net.IP) bool { return ip != nil && ip.To4() == nil })
	if i == -1 {
		return nil
	}
	return ips[i]
}

func processDDNSHostIPv4(
	subdomain string,
	domain string,
	ip string,
	service ddnsservice.DDNSService,
) error {
	configuredIp, err := service.GetHostIPv4(
		context.Background(),
		subdomain,
		domain,
	)
	if err != nil {
		return fmt.Errorf("failed to get current IPv4 for subdomain %s: %w", subdomain, err)
	}

	if configuredIp == ip {
		slog.Info("skipping unchanged subdomain " + subdomain)
		return nil
	}
	slog.Info("updating IPv4 for changed subdomain " + subdomain)
	err = service.UpdateHostIPv4(context.Background(), subdomain, domain, ip)
	if err != nil {
		return fmt.Errorf("failed to update IPv4 for subdomain %s: %w", subdomain, err)
	}
	return nil
}

func processDDNSHostIPv6(
	subdomain string,
	domain string,
	ip string,
	service ddnsservice.DDNSService,
) error {
	configuredIp, err := service.GetHostIPv6(
		context.Background(),
		subdomain,
		domain,
	)
	if err != nil {
		return fmt.Errorf("failed to get current IPv6 for subdomain %s: %w", subdomain, err)
	}

	if configuredIp == ip {
		slog.Info("skipping unchanged subdomain " + subdomain)
		return nil
	}
	slog.Info("updating IPv6 for changed subdomain " + subdomain)
	err = service.UpdateHostIPv6(context.Background(), subdomain, domain, ip)
	if err != nil {
		return fmt.Errorf("failed to update IPv6 for subdomain %s: %w", subdomain, err)
	}
	return nil
}

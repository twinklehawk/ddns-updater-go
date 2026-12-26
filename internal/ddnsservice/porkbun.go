package ddnsservice

import (
	"context"
	"fmt"

	"github.com/greatliontech/porkbun-go"
)

//go:generate go tool mockgen -destination=../mocks/mock_porkbun.go -package=mocks . PorkbunClient

type PorkbunClient interface {
	// RetrieveDNSRecordsByNameType retrieves DNS records by domain, subdomain and type.
	RetrieveDNSRecordsByNameType(
		ctx context.Context,
		domain string,
		recordType porkbun.RecordType,
		subdomain string,
	) (*porkbun.RetrieveDNSRecordsResponse, error)

	// EditDNSRecordByNameType edits all DNS records matching a subdomain and type.
	EditDNSRecordByNameType(
		ctx context.Context,
		domain string,
		recordType porkbun.RecordType,
		subdomain string,
		record *porkbun.EditDNSRecordByNameTypeRequest,
	) (*porkbun.EditDNSRecordByNameTypeResponse, error)

	// CreateDNSRecord creates a new DNS record.
	CreateDNSRecord(
		ctx context.Context,
		domain string,
		record *porkbun.CreateDNSRecordRequest,
	) (*porkbun.CreateDNSRecordResponse, error)
}

const porkbunTTL = 600

type porkbunDDNSService struct {
	client PorkbunClient
}

// NewPorkbunDDNSService creates a new [DDNSService] for Porkbun.
func NewPorkbunDDNSService(client *porkbun.Client) DDNSService {
	return &porkbunDDNSService{client: client}
}

// See [DDNSService.GetHostIPv4].
func (service *porkbunDDNSService) GetHostIPv4(
	ctx context.Context,
	subdomain string,
	domain string,
) (string, error) {
	resp, err := service.client.RetrieveDNSRecordsByNameType(
		ctx,
		domain,
		porkbun.RecordTypeA,
		subdomain,
	)
	if err != nil {
		return "", fmt.Errorf("unable to fetch dns records for subdomain %s: %w", subdomain, err)
	}
	switch len(resp.Records) {
	case 0:
		return "", nil
	case 1:
		return resp.Records[0].Content, nil
	default:
		return "", fmt.Errorf("multiple A records found for subdomain %s", subdomain)
	}
}

// See [DDNSService.GetHostIPv6].
func (service *porkbunDDNSService) GetHostIPv6(
	ctx context.Context,
	subdomain string,
	domain string,
) (string, error) {
	resp, err := service.client.RetrieveDNSRecordsByNameType(
		ctx,
		domain,
		porkbun.RecordTypeAAAA,
		subdomain,
	)
	if err != nil {
		return "", fmt.Errorf("unable to fetch dns records for subdomain %s: %w", subdomain, err)
	}
	switch len(resp.Records) {
	case 0:
		return "", nil
	case 1:
		return resp.Records[0].Content, nil
	default:
		return "", fmt.Errorf("multiple AAAA records found for subdomain %s", subdomain)
	}
}

// See [DDNSService.UpdateHostIPv4].
func (service *porkbunDDNSService) UpdateHostIPv4(
	ctx context.Context,
	subdomain string,
	domain string,
	ip string,
) error {
	return service.updateHost(ctx, subdomain, domain, porkbun.RecordTypeA, ip)
}

// See [DDNSService.UpdateHostIPv6].
func (service *porkbunDDNSService) UpdateHostIPv6(
	ctx context.Context,
	subdomain string,
	domain string,
	ip string,
) error {
	return service.updateHost(ctx, subdomain, domain, porkbun.RecordTypeAAAA, ip)
}

// updateHost sets the content of the record of the given type for the host (subdomain + domain)
// to ip, creating the record if it does not already exist. Returns an error if multiple records
// of that type already exist for the host.
func (service *porkbunDDNSService) updateHost(
	ctx context.Context,
	subdomain string,
	domain string,
	recordType porkbun.RecordType,
	ip string,
) error {
	resp, err := service.client.RetrieveDNSRecordsByNameType(ctx, domain, recordType, subdomain)
	if err != nil {
		return fmt.Errorf("unable to fetch dns records for subdomain %s: %w", subdomain, err)
	}

	switch len(resp.Records) {
	case 0:
		req := porkbun.CreateDNSRecordRequest{
			Name:    subdomain,
			Type:    recordType,
			Content: ip,
			TTL:     porkbunTTL,
		}
		_, err = service.client.CreateDNSRecord(ctx, domain, &req)
		if err != nil {
			return fmt.Errorf("failed to create %s record for subdomain %s: %w", recordType, subdomain, err)
		}
		return nil
	case 1:
		// exactly one record exists: edit it below
	default:
		return fmt.Errorf("multiple %s records found for subdomain %s", recordType, subdomain)
	}

	req := porkbun.EditDNSRecordByNameTypeRequest{
		Content: ip,
		TTL:     porkbunTTL,
		Prio:    0,
		Notes:   nil,
	}
	_, err = service.client.EditDNSRecordByNameType(ctx, domain, recordType, subdomain, &req)
	if err != nil {
		return fmt.Errorf("failed to update %s record for subdomain %s: %w", recordType, subdomain, err)
	}
	return nil
}

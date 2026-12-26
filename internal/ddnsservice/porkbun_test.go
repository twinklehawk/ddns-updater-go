package ddnsservice

import (
	"context"
	"errors"
	"testing"

	"github.com/greatliontech/porkbun-go"
	"github.com/twinklehawk/ddns-updater-go/internal/mocks"
	"go.uber.org/mock/gomock"
)

func TestGetHostIPv4_Success(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockClient := mocks.NewMockPorkbunClient(ctrl)
	recordsResponse := porkbun.RetrieveDNSRecordsResponse{
		Status: "success",
		Records: []porkbun.DNSRecord{{
			ID:      "1",
			Name:    "test.test.com",
			Type:    "A",
			Content: "192.168.1.2",
			TTL:     "600",
		}},
	}
	mockClient.EXPECT().RetrieveDNSRecordsByNameType(
		gomock.Any(),
		"test.com",
		porkbun.RecordTypeA,
		"test",
	).Return(&recordsResponse, nil)
	service := porkbunDDNSService{client: mockClient}

	ip, err := service.GetHostIPv4(context.Background(), "test", "test.com")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ip != "192.168.1.2" {
		t.Errorf("expected ip '192.168.1.2', found %s", ip)
	}
}

func TestGetHostIPv4_ReturnsEmptyWhenNoRecord(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockClient := mocks.NewMockPorkbunClient(ctrl)
	recordsResponse := porkbun.RetrieveDNSRecordsResponse{
		Status:  "success",
		Records: []porkbun.DNSRecord{},
	}
	mockClient.EXPECT().RetrieveDNSRecordsByNameType(
		gomock.Any(),
		"test.com",
		porkbun.RecordTypeA,
		"test",
	).Return(&recordsResponse, nil)
	service := porkbunDDNSService{client: mockClient}

	ip, err := service.GetHostIPv4(context.Background(), "test", "test.com")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ip != "" {
		t.Errorf("expected ip '', found %s", ip)
	}
}

func TestGetHostIPv4_FailsWhenMultipleRecords(t *testing.T) {
	ctrl := gomock.NewController(t)

	mockClient := mocks.NewMockPorkbunClient(ctrl)
	recordsResponse := porkbun.RetrieveDNSRecordsResponse{
		Status: "success",
		Records: []porkbun.DNSRecord{
			{
				ID:      "1",
				Name:    "test.test.com",
				Type:    "A",
				Content: "192.168.1.2",
				TTL:     "600",
			},
			{
				ID:      "2",
				Name:    "test.test.com",
				Type:    "A",
				Content: "192.168.1.3",
				TTL:     "600",
			},
		},
	}
	mockClient.EXPECT().RetrieveDNSRecordsByNameType(
		gomock.Any(),
		"test.com",
		porkbun.RecordTypeA,
		"test",
	).Return(&recordsResponse, nil)
	service := porkbunDDNSService{client: mockClient}

	ip, err := service.GetHostIPv4(context.Background(), "test", "test.com")

	if err == nil {
		t.Errorf("expected error but none found")
	}
	if ip != "" {
		t.Errorf("expected empty ip, found %s", ip)
	}
}

type updateHostFunc func(service *porkbunDDNSService, ctx context.Context, subdomain, domain, ip string) error

var updateHostCases = []struct {
	name       string
	recordType porkbun.RecordType
	ip         string
	update     updateHostFunc
}{
	{
		name:       "IPv4",
		recordType: porkbun.RecordTypeA,
		ip:         "192.168.1.1",
		update:     (*porkbunDDNSService).UpdateHostIPv4,
	},
	{
		name:       "IPv6",
		recordType: porkbun.RecordTypeAAAA,
		ip:         "2001:db8::1",
		update:     (*porkbunDDNSService).UpdateHostIPv6,
	},
}

func existingRecordsResponse(recordType porkbun.RecordType) *porkbun.RetrieveDNSRecordsResponse {
	return &porkbun.RetrieveDNSRecordsResponse{
		Status: "success",
		Records: []porkbun.DNSRecord{{
			ID:      "1",
			Name:    "test.test.com",
			Type:    string(recordType),
			Content: "old",
			TTL:     "600",
		}},
	}
}

func multipleRecordsResponse(recordType porkbun.RecordType) *porkbun.RetrieveDNSRecordsResponse {
	resp := existingRecordsResponse(recordType)
	second := resp.Records[0]
	second.ID = "2"
	second.Content = "other"
	resp.Records = append(resp.Records, second)
	return resp
}

func emptyRecordsResponse() *porkbun.RetrieveDNSRecordsResponse {
	return &porkbun.RetrieveDNSRecordsResponse{Status: "success", Records: []porkbun.DNSRecord{}}
}

func TestUpdateHost_EditsExistingRecord(t *testing.T) {
	for _, tc := range updateHostCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mockClient := mocks.NewMockPorkbunClient(ctrl)
			expectedRequest := porkbun.EditDNSRecordByNameTypeRequest{
				Content: tc.ip,
				TTL:     600,
				Prio:    0,
			}
			gomock.InOrder(
				mockClient.EXPECT().RetrieveDNSRecordsByNameType(
					gomock.Any(), "test.com", tc.recordType, "test",
				).Return(existingRecordsResponse(tc.recordType), nil),
				mockClient.EXPECT().EditDNSRecordByNameType(
					gomock.Any(), "test.com", tc.recordType, "test", &expectedRequest,
				).Return(&porkbun.EditDNSRecordByNameTypeResponse{}, nil),
			)
			service := porkbunDDNSService{client: mockClient}

			err := tc.update(&service, context.Background(), "test", "test.com", tc.ip)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestUpdateHost_CreatesRecordWhenMissing(t *testing.T) {
	for _, tc := range updateHostCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mockClient := mocks.NewMockPorkbunClient(ctrl)
			expectedRequest := porkbun.CreateDNSRecordRequest{
				Name:    "test",
				Type:    tc.recordType,
				Content: tc.ip,
				TTL:     600,
			}
			gomock.InOrder(
				mockClient.EXPECT().RetrieveDNSRecordsByNameType(
					gomock.Any(), "test.com", tc.recordType, "test",
				).Return(emptyRecordsResponse(), nil),
				mockClient.EXPECT().CreateDNSRecord(
					gomock.Any(), "test.com", &expectedRequest,
				).Return(&porkbun.CreateDNSRecordResponse{Status: "SUCCESS", ID: "1"}, nil),
			)
			mockClient.EXPECT().EditDNSRecordByNameType(
				gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(),
			).Times(0)
			service := porkbunDDNSService{client: mockClient}

			err := tc.update(&service, context.Background(), "test", "test.com", tc.ip)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestUpdateHost_FailsWhenRetrieveFails(t *testing.T) {
	for _, tc := range updateHostCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mockClient := mocks.NewMockPorkbunClient(ctrl)
			mockClient.EXPECT().RetrieveDNSRecordsByNameType(
				gomock.Any(), "test.com", tc.recordType, "test",
			).Return(nil, errors.New("retrieve failed"))
			service := porkbunDDNSService{client: mockClient}

			err := tc.update(&service, context.Background(), "test", "test.com", tc.ip)

			if err == nil {
				t.Errorf("expected error but none found")
			}
		})
	}
}

func TestUpdateHost_FailsWhenCreateFails(t *testing.T) {
	for _, tc := range updateHostCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mockClient := mocks.NewMockPorkbunClient(ctrl)
			mockClient.EXPECT().RetrieveDNSRecordsByNameType(
				gomock.Any(), "test.com", tc.recordType, "test",
			).Return(emptyRecordsResponse(), nil)
			mockClient.EXPECT().CreateDNSRecord(
				gomock.Any(), "test.com", gomock.Any(),
			).Return(nil, errors.New("create failed"))
			service := porkbunDDNSService{client: mockClient}

			err := tc.update(&service, context.Background(), "test", "test.com", tc.ip)

			if err == nil {
				t.Errorf("expected error but none found")
			}
		})
	}
}

func TestUpdateHost_FailsWhenEditFails(t *testing.T) {
	for _, tc := range updateHostCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mockClient := mocks.NewMockPorkbunClient(ctrl)
			mockClient.EXPECT().RetrieveDNSRecordsByNameType(
				gomock.Any(), "test.com", tc.recordType, "test",
			).Return(existingRecordsResponse(tc.recordType), nil)
			mockClient.EXPECT().EditDNSRecordByNameType(
				gomock.Any(), "test.com", tc.recordType, "test", gomock.Any(),
			).Return(nil, errors.New("edit failed"))
			service := porkbunDDNSService{client: mockClient}

			err := tc.update(&service, context.Background(), "test", "test.com", tc.ip)

			if err == nil {
				t.Errorf("expected error but none found")
			}
		})
	}
}

func TestUpdateHost_FailsWhenMultipleRecords(t *testing.T) {
	for _, tc := range updateHostCases {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			mockClient := mocks.NewMockPorkbunClient(ctrl)
			mockClient.EXPECT().RetrieveDNSRecordsByNameType(
				gomock.Any(), "test.com", tc.recordType, "test",
			).Return(multipleRecordsResponse(tc.recordType), nil)
			mockClient.EXPECT().EditDNSRecordByNameType(
				gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(),
			).Times(0)
			mockClient.EXPECT().CreateDNSRecord(
				gomock.Any(), gomock.Any(), gomock.Any(),
			).Times(0)
			service := porkbunDDNSService{client: mockClient}

			err := tc.update(&service, context.Background(), "test", "test.com", tc.ip)

			if err == nil {
				t.Errorf("expected error but none found")
			}
		})
	}
}

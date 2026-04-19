package messaging

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/logistics"
)

type fakeRecipientRepository struct {
	recipients []access.UserAccount
	err        error
}

func (f fakeRecipientRepository) ListCentralAdminsByHeadquarters(_ context.Context, headquartersID int64) ([]access.UserAccount, error) {
	if f.err != nil {
		return nil, f.err
	}

	return append([]access.UserAccount(nil), f.recipients...), nil
}

type fakeVKTransport struct {
	sent map[int64]string
	errs map[int64]error
}

func (f *fakeVKTransport) SendMessage(_ context.Context, peerID int64, message string) error {
	if err := f.errs[peerID]; err != nil {
		return err
	}
	if f.sent == nil {
		f.sent = make(map[int64]string)
	}
	f.sent[peerID] = message
	return nil
}

func TestDiscrepancyNotifierDeliversToAllReachableRecipients(t *testing.T) {
	peer1 := int64(101)
	peer2 := int64(102)
	transport := &fakeVKTransport{}
	notifier := NewDiscrepancyNotifier(
		fakeRecipientRepository{
			recipients: []access.UserAccount{
				{ID: 1, Login: "central-1", VKPeerID: &peer1},
				{ID: 2, Login: "central-2", VKPeerID: &peer2},
			},
		},
		transport,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	report, err := notifier.NotifyShipmentDiscrepancy(context.Background(), logistics.ShipmentDiscrepancyEvent{
		ShipmentID:                501,
		OriginHeadquartersID:      1,
		OriginHeadquartersName:    "Центральный штаб",
		DestinationHeadquartersID: 7,
		Lines: []logistics.ShipmentDiscrepancyLine{
			{CategoryName: "Rice", UnitOfMeasure: "kg", ExpectedQuantity: 25, ActualQuantity: 20},
		},
	})
	if err != nil {
		t.Fatalf("NotifyShipmentDiscrepancy() error = %v, want nil", err)
	}
	if report.Delivered != 2 || report.SkippedMissingBinding != 0 || report.FailedDelivery != 0 {
		t.Fatalf("notification report = %+v, want delivered=2 only", report)
	}
	if len(transport.sent) != 2 {
		t.Fatalf("sent messages = %d, want 2", len(transport.sent))
	}
}

func TestDiscrepancyNotifierReportsPartialRecipientCoverage(t *testing.T) {
	peer1 := int64(101)
	peer2 := int64(102)
	transport := &fakeVKTransport{
		errs: map[int64]error{
			peer2: errors.New("vk unavailable"),
		},
	}
	notifier := NewDiscrepancyNotifier(
		fakeRecipientRepository{
			recipients: []access.UserAccount{
				{ID: 1, Login: "central-1", VKPeerID: &peer1},
				{ID: 2, Login: "central-2", VKPeerID: &peer2},
				{ID: 3, Login: "central-3"},
			},
		},
		transport,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	report, err := notifier.NotifyShipmentDiscrepancy(context.Background(), logistics.ShipmentDiscrepancyEvent{
		ShipmentID:                501,
		OriginHeadquartersID:      1,
		OriginHeadquartersName:    "Центральный штаб",
		DestinationHeadquartersID: 7,
		Lines: []logistics.ShipmentDiscrepancyLine{
			{CategoryName: "Rice", UnitOfMeasure: "kg", ExpectedQuantity: 25, ActualQuantity: 20},
		},
	})
	if err == nil {
		t.Fatal("NotifyShipmentDiscrepancy() error = nil, want partial delivery error")
	}
	if report.Delivered != 1 || report.SkippedMissingBinding != 1 || report.FailedDelivery != 1 {
		t.Fatalf("notification report = %+v, want delivered=1 skipped=1 failed=1", report)
	}
}

func TestDiscrepancyNotifierAllowsNoReachableRecipientsWhenBindingsMissing(t *testing.T) {
	notifier := NewDiscrepancyNotifier(
		fakeRecipientRepository{
			recipients: []access.UserAccount{
				{ID: 1, Login: "central-1"},
				{ID: 2, Login: "central-2"},
			},
		},
		&fakeVKTransport{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	report, err := notifier.NotifyShipmentDiscrepancy(context.Background(), logistics.ShipmentDiscrepancyEvent{
		ShipmentID:                501,
		OriginHeadquartersID:      1,
		OriginHeadquartersName:    "Центральный штаб",
		DestinationHeadquartersID: 7,
		Lines: []logistics.ShipmentDiscrepancyLine{
			{CategoryName: "Rice", UnitOfMeasure: "kg", ExpectedQuantity: 25, ActualQuantity: 20},
		},
	})
	if err != nil {
		t.Fatalf("NotifyShipmentDiscrepancy() error = %v, want nil for missing bindings only", err)
	}
	if report.Delivered != 0 || report.SkippedMissingBinding != 2 || report.FailedDelivery != 0 {
		t.Fatalf("notification report = %+v, want skipped=2 only", report)
	}
}

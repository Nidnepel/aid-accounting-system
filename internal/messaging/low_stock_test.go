package messaging

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
	"github.com/Nidnepel/aid-accounting-system/internal/distribution"
)

type fakeRegionalRecipientRepository struct {
	recipients []access.UserAccount
	err        error
}

func (f fakeRegionalRecipientRepository) ListRegionalAdminsByHeadquarters(_ context.Context, headquartersID int64) ([]access.UserAccount, error) {
	if f.err != nil {
		return nil, f.err
	}

	return append([]access.UserAccount(nil), f.recipients...), nil
}

func TestLowStockNotifierDeliversToAllReachableRecipients(t *testing.T) {
	peer1 := int64(201)
	peer2 := int64(202)
	transport := &fakeVKTransport{}
	notifier := NewLowStockNotifier(
		fakeRegionalRecipientRepository{
			recipients: []access.UserAccount{
				{ID: 1, Login: "regional-1", VKPeerID: &peer1},
				{ID: 2, Login: "regional-2", VKPeerID: &peer2},
			},
		},
		transport,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	report, err := notifier.NotifyLowStock(context.Background(), distribution.LowStockAlertEvent{
		HeadquartersID: 7,
		Lines: []distribution.LowStockAlertLine{
			{CategoryName: "Rice", UnitOfMeasure: "kg", CurrentQuantity: 4, ThresholdQuantity: 6},
		},
	})
	if err != nil {
		t.Fatalf("NotifyLowStock() error = %v, want nil", err)
	}
	if report.Delivered != 2 || report.SkippedMissingBinding != 0 || report.FailedDelivery != 0 {
		t.Fatalf("notification report = %+v, want delivered=2 only", report)
	}
}

func TestLowStockNotifierReportsPartialRecipientCoverage(t *testing.T) {
	peer1 := int64(201)
	peer2 := int64(202)
	transport := &fakeVKTransport{
		errs: map[int64]error{
			peer2: errors.New("vk unavailable"),
		},
	}
	notifier := NewLowStockNotifier(
		fakeRegionalRecipientRepository{
			recipients: []access.UserAccount{
				{ID: 1, Login: "regional-1", VKPeerID: &peer1},
				{ID: 2, Login: "regional-2", VKPeerID: &peer2},
				{ID: 3, Login: "regional-3"},
			},
		},
		transport,
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	report, err := notifier.NotifyLowStock(context.Background(), distribution.LowStockAlertEvent{
		HeadquartersID: 7,
		Lines: []distribution.LowStockAlertLine{
			{CategoryName: "Rice", UnitOfMeasure: "kg", CurrentQuantity: 4, ThresholdQuantity: 6},
		},
	})
	if err == nil {
		t.Fatal("NotifyLowStock() error = nil, want partial delivery error")
	}
	if report.Delivered != 1 || report.SkippedMissingBinding != 1 || report.FailedDelivery != 1 {
		t.Fatalf("notification report = %+v, want delivered=1 skipped=1 failed=1", report)
	}
}

func TestLowStockNotifierAllowsMissingBindingsOnly(t *testing.T) {
	notifier := NewLowStockNotifier(
		fakeRegionalRecipientRepository{
			recipients: []access.UserAccount{
				{ID: 1, Login: "regional-1"},
				{ID: 2, Login: "regional-2"},
			},
		},
		&fakeVKTransport{},
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	report, err := notifier.NotifyLowStock(context.Background(), distribution.LowStockAlertEvent{
		HeadquartersID: 7,
		Lines: []distribution.LowStockAlertLine{
			{CategoryName: "Rice", UnitOfMeasure: "kg", CurrentQuantity: 4, ThresholdQuantity: 6},
		},
	})
	if err != nil {
		t.Fatalf("NotifyLowStock() error = %v, want nil", err)
	}
	if report.Delivered != 0 || report.SkippedMissingBinding != 2 || report.FailedDelivery != 0 {
		t.Fatalf("notification report = %+v, want skipped=2 only", report)
	}
}

package messaging

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Nidnepel/aid-accounting-system/internal/access"
)

type fakeReplenishmentRecipientRepository struct {
	recipients []access.UserAccount
	err        error
	calls      int
}

func (f *fakeReplenishmentRecipientRepository) ListCentralAdminsAtCentralHeadquarters(_ context.Context) ([]access.UserAccount, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}

	return append([]access.UserAccount(nil), f.recipients...), nil
}

func TestReplenishmentSenderSendReplenishment(t *testing.T) {
	t.Parallel()

	line1 := ReplenishmentLine{
		CategoryID:    10,
		CategoryName:  "Rice",
		UnitOfMeasure: "kg",
		Quantity:      4,
	}
	line2 := ReplenishmentLine{
		CategoryID:    11,
		CategoryName:  "Water",
		UnitOfMeasure: "bottle",
		Quantity:      7,
	}
	command := SendReplenishmentCommand{
		RegionalHeadquartersID: 7,
		Lines:                  []ReplenishmentLine{line1, line2},
	}

	peer1 := int64(101)
	peer2 := int64(102)

	type deps struct {
		recipients *fakeReplenishmentRecipientRepository
		transport  *fakeVKTransport
	}

	tests := []struct {
		name    string
		command SendReplenishmentCommand
		mock    func(d *deps)
		check   func(t *testing.T, d *deps, result SendReplenishmentResult, err error)
	}{
		{
			name:    "delivers transient multi-line request to reachable central recipients",
			command: command,
			mock: func(d *deps) {
				d.recipients.recipients = []access.UserAccount{
					{ID: 1, Login: "central-1", VKPeerID: &peer1},
					{ID: 2, Login: "central-2", VKPeerID: &peer2},
				}
			},
			check: func(t *testing.T, d *deps, result SendReplenishmentResult, err error) {
				t.Helper()

				require.NoError(t, err)
				require.Equal(t, 1, d.recipients.calls)
				require.Equal(t, 2, result.TotalRecipients)
				require.Equal(t, 2, result.DeliveredRecipients)
				require.Zero(t, result.SkippedMissingBinding)
				require.Zero(t, result.FailedRecipients)
				require.Len(t, d.transport.sent, 2)
				require.Contains(t, d.transport.sent[peer1], "Запрос пополнения")
				require.Contains(t, d.transport.sent[peer1], "регионального штаба ID 7")
				require.Contains(t, d.transport.sent[peer1], "Rice")
				require.Contains(t, d.transport.sent[peer1], "Water")
			},
		},
		{
			name: "rejects empty request lines without recipient lookup",
			command: SendReplenishmentCommand{
				RegionalHeadquartersID: 7,
			},
			mock: func(d *deps) {},
			check: func(t *testing.T, d *deps, result SendReplenishmentResult, err error) {
				t.Helper()

				require.ErrorIs(t, err, ErrInvalidReplenishmentRequest)
				require.Zero(t, d.recipients.calls)
				require.Zero(t, result.TotalRecipients)
				require.Empty(t, d.transport.sent)
			},
		},
		{
			name: "rejects non-positive quantity without recipient lookup",
			command: SendReplenishmentCommand{
				RegionalHeadquartersID: 7,
				Lines: []ReplenishmentLine{
					{
						CategoryID:    10,
						CategoryName:  "Rice",
						UnitOfMeasure: "kg",
						Quantity:      0,
					},
				},
			},
			mock: func(d *deps) {},
			check: func(t *testing.T, d *deps, result SendReplenishmentResult, err error) {
				t.Helper()

				require.ErrorIs(t, err, ErrInvalidReplenishmentRequest)
				require.Zero(t, d.recipients.calls)
				require.Zero(t, result.TotalRecipients)
				require.Empty(t, d.transport.sent)
			},
		},
		{
			name:    "returns non-success when no reachable recipient bindings exist",
			command: command,
			mock: func(d *deps) {
				d.recipients.recipients = []access.UserAccount{
					{ID: 1, Login: "central-1"},
					{ID: 2, Login: "central-2"},
				}
			},
			check: func(t *testing.T, d *deps, result SendReplenishmentResult, err error) {
				t.Helper()

				require.ErrorIs(t, err, ErrNoReachableReplenishmentRecipients)
				require.Equal(t, 1, d.recipients.calls)
				require.Equal(t, 2, result.TotalRecipients)
				require.Zero(t, result.DeliveredRecipients)
				require.Equal(t, 2, result.SkippedMissingBinding)
				require.Zero(t, result.FailedRecipients)
				require.Empty(t, d.transport.sent)
			},
		},
		{
			name:    "returns non-success when vk delivery fails",
			command: command,
			mock: func(d *deps) {
				d.recipients.recipients = []access.UserAccount{
					{ID: 1, Login: "central-1", VKPeerID: &peer1},
					{ID: 2, Login: "central-2", VKPeerID: &peer2},
				}
				d.transport.errs = map[int64]error{
					peer2: errors.New("vk unavailable"),
				}
			},
			check: func(t *testing.T, d *deps, result SendReplenishmentResult, err error) {
				t.Helper()

				require.ErrorIs(t, err, ErrReplenishmentDeliveryFailed)
				require.Equal(t, 1, d.recipients.calls)
				require.Equal(t, 2, result.TotalRecipients)
				require.Equal(t, 1, result.DeliveredRecipients)
				require.Zero(t, result.SkippedMissingBinding)
				require.Equal(t, 1, result.FailedRecipients)
				require.Len(t, d.transport.sent, 1)
				require.Contains(t, d.transport.sent[peer1], "Rice")
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := &deps{
				recipients: &fakeReplenishmentRecipientRepository{},
				transport: &fakeVKTransport{
					sent: make(map[int64]string),
				},
			}
			tt.mock(d)

			sut := NewReplenishmentSender(
				d.recipients,
				d.transport,
				slog.New(slog.NewTextHandler(io.Discard, nil)),
			)

			result, err := sut.SendReplenishment(context.Background(), tt.command)

			tt.check(t, d, result, err)
		})
	}
}

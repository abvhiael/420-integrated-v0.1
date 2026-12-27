package integrations

import (
	"context"
	"errors"
	"github.com/420integrated/420-integrated/grow/security"
	"testing"
	"time"
)

type r02NotificationSpy struct{ calls int }

func (s *r02NotificationSpy) Send(_ context.Context, _ Delivery) (Receipt, error) {
	s.calls++
	return Receipt{}, nil
}

func TestR02DispatchRejectsAuthorityBearingStoredEvents(t *testing.T) {
	now := time.Date(2026, 10, 9, 0, 0, 0, 0, time.UTC)
	for _, kind := range []string{"PAY", "SETTLE", "CHAIN_WRITE", "OWNERSHIP_CLAIM", "PUBLISH_PUBLIC", "EXECUTE_HVAC", ""} {
		t.Run(kind, func(t *testing.T) {
			e := Event{TenantID: "a", FacilityID: "f", ZoneID: "z", ID: "event", SourceID: "source", Kind: kind, CreatedAt: now}
			// Deliberately bypass Queue: prove dispatch validates a corrupted adapter result.
			store := &fakeStore{enabled: true, queued: map[string]Event{"event": e}}
			spy := &r02NotificationSpy{}
			svc := Service{Store: store, Worker: fakeWorker{}, Notifier: spy}
			if err := svc.Queue(context.Background(), owner("a", security.Owner), e, now); !errors.Is(err, ErrInvalid) {
				t.Fatalf("queue: %v", err)
			}
			if err := svc.Dispatch(context.Background(), "a", "worker", now); !errors.Is(err, ErrDenied) || spy.calls != 0 || store.sent {
				t.Fatalf("unsafe dispatch: err=%v calls=%d accepted=%v", err, spy.calls, store.sent)
			}
		})
	}
}

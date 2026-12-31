package reeferreview

import (
	"context"
	"errors"
	"sort"
)

// Pending notifications are committed with publication state, not after the
// external callback. This closes the publish/queue crash window for RR-R08.
func (s *DurableStore) CompleteNotification(ctx context.Context, id string, revision int) error {
	return s.update(ctx, func(d *durableStoreData) error {
		if d.NotificationPending[id] == revision {
			delete(d.NotificationPending, id)
		}
		return nil
	})
}
func (s *DurableStore) PendingNotifications(ctx context.Context) ([]Publication, error) {
	out := []Publication{}
	err := s.view(ctx, func(d durableStoreData) error {
		for id := range d.NotificationPending {
			out = append(out, d.Publications[id])
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, err
}
func (s Service) ReconcileNotifications(ctx context.Context) error {
	store, ok := s.Store.(*DurableStore)
	if !ok {
		return ErrIntegrationConfiguration
	}
	rows, e := store.PendingNotifications(ctx)
	if e != nil {
		return e
	}
	var errs []error
	for _, p := range rows {
		if e = ctx.Err(); e != nil {
			return errors.Join(append(errs, e)...)
		}
		e = s.VerifyPublicationRights(ctx, p)
		if errors.Is(e, ErrRightsInvalidated) {
			e = store.CompleteNotification(ctx, p.ID, p.Revision)
		} else if e == nil {
			e = s.Notifications.Published(ctx, p)
			if e == nil {
				e = store.CompleteNotification(ctx, p.ID, p.Revision)
			}
		}
		if e != nil {
			errs = append(errs, e)
		}
	}
	return errors.Join(errs...)
}

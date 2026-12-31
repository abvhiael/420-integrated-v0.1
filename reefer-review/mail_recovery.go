package reeferreview

import (
	"context"
	"errors"
	"sort"
)

func (s *DurableStore) CompleteMail(ctx context.Context, id string, revision int) error {
	return s.update(ctx, func(d *durableStoreData) error {
		if d.MailPending[id] == revision {
			delete(d.MailPending, id)
		}
		return nil
	})
}
func (s *DurableStore) PendingMail(ctx context.Context) ([]Publication, error) {
	out := []Publication{}
	err := s.view(ctx, func(d durableStoreData) error {
		for id := range d.MailPending {
			out = append(out, d.Publications[id])
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, err
}
func (s Service) ReconcileMail(ctx context.Context) error {
	store, ok := s.Store.(*DurableStore)
	if !ok {
		return ErrIntegrationConfiguration
	}
	rows, e := store.PendingMail(ctx)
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
			e = store.CompleteMail(ctx, p.ID, p.Revision)
		} else if e == nil {
			e = s.Mail.Published(ctx, p)
			if e == nil {
				e = store.CompleteMail(ctx, p.ID, p.Revision)
			}
		}
		if e != nil {
			errs = append(errs, e)
		}
	}
	return errors.Join(errs...)
}

package reeferreview

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sort"
)

type durableIntegrationState struct {
	publication         Publication
	exists              bool
	search              uint64
	notifications, mail int
}

func (s *DurableStore) integrationState(ctx context.Context, id string) (durableIntegrationState, error) {
	var v durableIntegrationState
	err := s.view(ctx, func(d durableStoreData) error {
		v.publication, v.exists = d.Publications[id]
		v.search = d.SearchPending[id]
		v.notifications = d.NotificationPending[id]
		v.mail = d.MailPending[id]
		return nil
	})
	return v, err
}
func (s *DurableStore) CompleteSearch(ctx context.Context, id string, generation uint64) error {
	if generation == 0 {
		return nil
	}
	return s.update(ctx, func(d *durableStoreData) error {
		if d.SearchPending[id] == generation {
			delete(d.SearchPending, id)
		}
		return nil
	})
}
func (v durableIntegrationState) public() bool {
	return v.exists && v.publication.Status == StatusPublished && v.publication.Visibility == VisibilityPublic
}
func (v durableIntegrationState) communication(kind IntegrationOperationKind) int {
	if kind == IntegrationMail {
		return v.mail
	}
	return v.notifications
}

// Direct callbacks are opportunistic. Durable intent is recorded in the
// publication transaction before any network call. A late acknowledgement
// cannot clear the intent of a newer visibility transition or revision.
func (s Service) syncSearch(ctx context.Context, p Publication, remove bool) error {
	store, durable := s.Store.(*DurableStore)
	_, strict := s.Rights.(RevisionRightsProvider)
	if !durable {
		if remove {
			return s.Search.Delete(ctx, p.ID)
		}
		return s.Search.Upsert(ctx, p)
	}
	v, e := store.integrationState(ctx, p.ID)
	if e != nil {
		return e
	}
	if !v.exists || !reflect.DeepEqual(v.publication, p) {
		return nil
	}
	if v.search == 0 {
		if strict {
			return nil
		}
		if remove {
			return s.Search.Delete(ctx, p.ID)
		}
		return s.Search.Upsert(ctx, p)
	}
	if v.public() {
		e = s.Search.Upsert(ctx, v.publication)
	} else {
		e = s.Search.Delete(ctx, p.ID)
	}
	if e != nil {
		return e
	}
	return store.CompleteSearch(ctx, p.ID, v.search)
}
func (s Service) communicationCurrent(ctx context.Context, p Publication, kind IntegrationOperationKind) (bool, error) {
	store, durable := s.Store.(*DurableStore)
	_, strict := s.Rights.(RevisionRightsProvider)
	if !durable || !strict {
		return true, nil
	}
	v, e := store.integrationState(ctx, p.ID)
	if e != nil {
		return false, e
	}
	return v.public() && v.communication(kind) == p.Revision && reflect.DeepEqual(v.publication, p), nil
}
func (s Service) syncCommunication(ctx context.Context, p Publication, kind IntegrationOperationKind) error {
	ok, e := s.communicationCurrent(ctx, p, kind)
	if e != nil || !ok {
		return e
	}
	if kind == IntegrationMail {
		e = s.Mail.Published(ctx, p)
	} else {
		e = s.Notifications.Published(ctx, p)
	}
	if e != nil {
		return e
	}
	if store, ok := s.Store.(*DurableStore); ok {
		return completeCommunicationIntent(ctx, store, IntegrationOperation{Kind: kind, PublicationID: p.ID, Revision: p.Revision})
	}
	return nil
}

type durableWorkKey struct {
	publication string
	kind        IntegrationOperationKind
}
type durableWork struct {
	key    durableWorkKey
	queued []string
}

func groupIntegrationKind(k IntegrationOperationKind) IntegrationOperationKind {
	if k == IntegrationSearchDelete {
		return IntegrationSearchUpsert
	}
	return k
}

// Both durable intent and the legacy transport queue describe one unit of
// work. The worker folds them by publication/channel, selects current state
// on each attempt, and never executes two retries for the same unit in a pass.
func (r IntegrationReconciler) reconcileDurable(ctx context.Context, store *DurableStore) (IntegrationReconcileReport, error) {
	report := IntegrationReconcileReport{}
	queued, e := r.Outbox.Pending(ctx)
	if e != nil {
		return report, e
	}
	groups := map[durableWorkKey]*durableWork{}
	add := func(id string, kind IntegrationOperationKind) *durableWork {
		k := durableWorkKey{id, groupIntegrationKind(kind)}
		if groups[k] == nil {
			groups[k] = &durableWork{key: k}
		}
		return groups[k]
	}
	for _, op := range queued {
		w := add(op.PublicationID, op.Kind)
		w.queued = append(w.queued, op.ID)
	}
	if e = store.view(ctx, func(d durableStoreData) error {
		for id := range d.SearchPending {
			add(id, IntegrationSearchUpsert)
		}
		for id := range d.NotificationPending {
			add(id, IntegrationNotifications)
		}
		for id := range d.MailPending {
			add(id, IntegrationMail)
		}
		return nil
	}); e != nil {
		return report, e
	}
	work := make([]*durableWork, 0, len(groups))
	for _, v := range groups {
		work = append(work, v)
	}
	sort.Slice(work, func(i, j int) bool {
		if work[i].key.publication != work[j].key.publication {
			return work[i].key.publication < work[j].key.publication
		}
		return work[i].key.kind < work[j].key.kind
	})
	var errs []error
	for _, w := range work {
		if e = ctx.Err(); e != nil {
			return report, errors.Join(append(errs, e)...)
		}
		report.Attempted++
		e = r.deliverCurrent(ctx, store, w.key)
		if e == nil {
			for _, id := range w.queued {
				if err := r.Outbox.Complete(ctx, id); err != nil {
					e = errors.Join(e, err)
				}
			}
		}
		if e != nil {
			report.Failed++
			for _, id := range w.queued {
				_ = r.Outbox.MarkFailed(ctx, id, e)
			}
			errs = append(errs, fmt.Errorf("%s/%s: %w", w.key.publication, w.key.kind, e))
			continue
		}
		report.Completed++
	}
	return report, errors.Join(errs...)
}

func (r IntegrationReconciler) deliverCurrent(ctx context.Context, store *DurableStore, k durableWorkKey) error {
	v, e := store.integrationState(ctx, k.publication)
	if e != nil {
		return e
	}
	isSearch := k.kind == IntegrationSearchUpsert
	if !isSearch {
		// No current atomic intent means the initial event was completed,
		// superseded or withdrawn. A legacy queue alone cannot resurrect it.
		if !v.public() || v.communication(k.kind) != v.publication.Revision {
			return nil
		}
	}
	eligible := v.public()
	if eligible {
		e = r.VerifyRights(ctx, v.publication)
		if errors.Is(e, ErrRightsInvalidated) {
			eligible = false
		} else if e != nil {
			return e
		}
	}
	fresh, e := store.integrationState(ctx, k.publication)
	if e != nil {
		return e
	}
	if !reflect.DeepEqual(v, fresh) {
		return ErrConflict
	}
	if isSearch {
		if eligible {
			e = r.Search.Upsert(ctx, v.publication)
		} else {
			e = r.Search.Delete(ctx, k.publication)
		}
		if e != nil {
			return e
		}
		return store.CompleteSearch(ctx, k.publication, v.search)
	}
	op := IntegrationOperation{Kind: k.kind, PublicationID: k.publication, Revision: v.publication.Revision}
	if eligible {
		switch k.kind {
		case IntegrationNotifications:
			e = r.Notifications.Published(ctx, v.publication)
		case IntegrationMail:
			e = r.Mail.Published(ctx, v.publication)
		default:
			e = ErrIntegrationConfiguration
		}
		if e != nil {
			return e
		}
	}
	return completeCommunicationIntent(ctx, store, op)
}

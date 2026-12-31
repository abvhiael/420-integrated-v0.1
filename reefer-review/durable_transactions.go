package reeferreview

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
)

// Readiness validates the committed snapshot without creating or repairing it.
func (s *DurableStore) Check(ctx context.Context) error {
	return s.view(ctx, func(durableStoreData) error { return nil })
}

// Check both the historical fingerprint and the original summary. The old
// fingerprint excluded summary; committed v1 requests remain replayable.
func draftReplay(d durableStoreData, actor string, req CreateDraftRequest, fingerprint string) (Publication, bool, error) {
	record, ok := d.Idempotency[durableIdemKey(actor, req.IdempotencyKey)]
	if !ok {
		if _, exists := d.Publications[stableID(actor, req.IdempotencyKey)]; exists {
			return Publication{}, false, ErrConflict
		}
		return Publication{}, false, nil
	}
	if record.Fingerprint != fingerprint {
		return Publication{}, false, ErrConflict
	}
	p, exists := d.Publications[record.ID]
	if !exists {
		// Legacy reservation may exist without a committed publication.
		// If an interrupted draft contains the original summary, preserve
		// that part of the request identity as well.
		if rows := d.InterruptedRevisions[record.ID]; len(rows) > 0 && rows[0].Summary != strings.TrimSpace(req.Summary) {
			return Publication{}, false, ErrConflict
		}
		return Publication{}, false, nil
	}
	if p.Author != actor || len(d.Revisions[p.ID]) == 0 || d.Revisions[p.ID][0].Summary != strings.TrimSpace(req.Summary) {
		return Publication{}, false, ErrConflict
	}
	return p, true, nil
}

func (s Service) createDurableDraft(ctx context.Context, store *DurableStore, actor string, req CreateDraftRequest, digest, fingerprint string) (Publication, error) {
	var result Publication
	var found bool
	err := store.view(ctx, func(d durableStoreData) error {
		var e error
		result, found, e = draftReplay(d, actor, req, fingerprint)
		return e
	})
	if err != nil || found {
		return result, err
	}
	ref, err := s.putBody(ctx, actor, digest, []byte(req.Body))
	if err != nil {
		return Publication{}, err
	}
	now := s.now()
	id := stableID(actor, req.IdempotencyKey)
	revision := PublicationRevision{
		ID: fmt.Sprintf("rev_%s_%06d", id, 1), PublicationID: id, Number: 1, Editor: actor,
		Title: req.Title, Summary: strings.TrimSpace(req.Summary), BodyRef: ref, BodyDigest: digest,
		Visibility: req.Visibility, CreatedAt: now,
	}
	p := Publication{
		ID: id, Namespace: ServiceID, Version: "v2", Author: actor,
		Title: revision.Title, Summary: revision.Summary, BodyRef: ref, BodyDigest: digest,
		Visibility: req.Visibility, Status: StatusDraft, Source: "USER_AUTHORED",
		CurrentRevisionID: revision.ID, Revision: 1, CreatedAt: now, UpdatedAt: now,
	}
	err = store.update(ctx, func(d *durableStoreData) error {
		var e error
		result, found, e = draftReplay(*d, actor, req, fingerprint)
		if e != nil {
			return e
		}
		if found {
			return nil
		}
		d.Idempotency[durableIdemKey(actor, req.IdempotencyKey)] = durableIdempotencyRecord{ID: id, Fingerprint: fingerprint}
		d.Revisions[id] = []PublicationRevision{revision}
		d.Publications[id] = p
		result = p
		return nil
	})
	if err != nil {
		return Publication{}, err
	}
	return result, nil
}

// Compare the complete original committed publication, not merely its
// revision number: publish, hide, restore and tombstone do not increment it.
// External blob and Rights operations happen before this atomic local commit.
func (s *DurableStore) commitChange(ctx context.Context, before, after Publication, revision *PublicationRevision, event *ModerationEvent, additional ...func(*durableStoreData) error) error {
	return s.update(ctx, func(d *durableStoreData) error {
		current, ok := d.Publications[before.ID]
		if !ok {
			return ErrNotFound
		}
		if !reflect.DeepEqual(current, before) {
			return ErrConflict
		}
		if after.ID != before.ID || after.Author != before.Author || after.Revision < before.Revision {
			return ErrInvalidInput
		}
		rows := d.Revisions[before.ID]
		if revision != nil {
			switch {
			case after.Revision == before.Revision+1 && revision.Number == after.Revision:
				rows = append(rows, *revision)
			case after.Revision == before.Revision && before.Status == StatusDraft && after.Status == StatusPublished && revision.ID == before.CurrentRevisionID:
				rows[len(rows)-1] = *revision
			default:
				return errors.New("invalid atomic revision transition")
			}
			d.Revisions[before.ID] = rows
		}
		if event != nil {
			events := d.Moderation[before.ID]
			event.ID = fmt.Sprintf("mod_%s_%06d", before.ID, len(events)+1)
			d.Moderation[before.ID] = append(events, *event)
		}
		d.Publications[before.ID] = after
		if before.Status == StatusPublished && before.Visibility == VisibilityPublic || after.Status == StatusPublished && after.Visibility == VisibilityPublic || d.SearchPending[after.ID] != 0 {
			if d.SearchGeneration == ^uint64(0) {
				return ErrIntegrationConfiguration
			}
			d.SearchGeneration++
			if d.SearchPending == nil {
				d.SearchPending = map[string]uint64{}
			}
			d.SearchPending[after.ID] = d.SearchGeneration
		}
		if after.Status != StatusPublished || after.Visibility != VisibilityPublic || after.Revision != before.Revision {
			delete(d.NotificationPending, after.ID)
			delete(d.MailPending, after.ID)
		}
		if before.Status == StatusDraft && after.Status == StatusPublished && after.Visibility == VisibilityPublic && after.RightsProvenance != nil && ValidateRevisionRights(RightsRequestFromEvidence(*after.RightsProvenance), *after.RightsProvenance) == nil {
			if d.NotificationPending == nil {
				d.NotificationPending = map[string]int{}
			}
			d.NotificationPending[after.ID] = after.Revision
			if d.MailPending == nil {
				d.MailPending = map[string]int{}
			}
			d.MailPending[after.ID] = after.Revision
		}
		for _, apply := range additional {
			if err := apply(d); err != nil {
				return err
			}
		}
		return nil
	})
}

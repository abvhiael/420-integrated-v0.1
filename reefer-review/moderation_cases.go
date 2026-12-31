package reeferreview

import (
	"context"
	"fmt"
	"reflect"
	"sort"
	"strings"
)

func caseID(kind, pid, submitter string, rev int, event string) string {
	return "case_" + bodyDigest(fmt.Sprintf("%s\x00%s\x00%s\x00%d\x00%s", kind, pid, submitter, rev, event))[:32]
}
func caseReason(s string) bool {
	return strings.TrimSpace(s) == s && s != "" && len(s) <= 2000 && !strings.ContainsRune(s, 0)
}
func latestModeration(d durableStoreData, pid string) ModerationEvent {
	rows := d.Moderation[pid]
	if len(rows) == 0 {
		return ModerationEvent{}
	}
	return rows[len(rows)-1]
}
func moderationEvent(d durableStoreData, pid, id string) (ModerationEvent, bool) {
	for _, e := range d.Moderation[pid] {
		if e.ID == id {
			return e, true
		}
	}
	return ModerationEvent{}, false
}
func caseDecision(kind, decision string) bool {
	switch kind {
	case "REPORT":
		return decision == "REVIEWED" || decision == "DISMISS"
	case "APPEAL":
		return decision == "UPHOLD" || decision == "RESTORE"
	}
	return false
}
func validateModerationCases(d *durableStoreData) error {
	for id, c := range d.Cases {
		p, ok := d.Publications[c.PublicationID]
		if !ok || id != c.ID || c.Submitter == "" || strings.ContainsRune(c.Submitter, 0) || c.Revision < 1 || c.Revision > p.Revision || !caseReason(c.Reason) || c.CreatedAt.IsZero() || id != caseID(c.Kind, c.PublicationID, c.Submitter, c.Revision, c.TargetEventID) {
			return fmt.Errorf("invalid moderation case %q", id)
		}
		switch c.Kind {
		case "REPORT":
			if c.TargetEventID != "" {
				return ErrInvalidInput
			}
		case "APPEAL":
			e, ok := moderationEvent(*d, c.PublicationID, c.TargetEventID)
			if !ok || e.Action != "HIDE" || (e.Revision != 0 && e.Revision != c.Revision) || c.Submitter != p.Author || c.CreatedAt.Before(e.CreatedAt) {
				return ErrInvalidInput
			}
		default:
			return ErrInvalidInput
		}
		switch c.Status {
		case "OPEN":
			if c.Decision != "" || c.Reviewer != "" || c.DecisionReason != "" || c.ResolvedAt != nil || c.ResolvedEventID != "" {
				return ErrInvalidInput
			}
		case "RESOLVED":
			if !caseDecision(c.Kind, c.Decision) || c.Reviewer == "" || c.Reviewer == c.Submitter || !caseReason(c.DecisionReason) || c.ResolvedAt == nil || c.ResolvedAt.Before(c.CreatedAt) {
				return ErrInvalidInput
			}
			if c.Kind == "APPEAL" {
				hide, _ := moderationEvent(*d, c.PublicationID, c.TargetEventID)
				if hide.Actor == c.Reviewer {
					return ErrInvalidInput
				}
			}
			if c.Decision == "RESTORE" {
				e, ok := moderationEvent(*d, c.PublicationID, c.ResolvedEventID)
				if !ok || e.Action != "RESTORE" || e.Actor != c.Reviewer || e.Reason != c.DecisionReason || !e.CreatedAt.Equal(*c.ResolvedAt) {
					return ErrInvalidInput
				}
			} else if c.ResolvedEventID != "" {
				return ErrInvalidInput
			}
		default:
			return ErrInvalidInput
		}
	}
	return nil
}
func (s Service) SubmitModerationCase(ctx context.Context, actor, pid string, req SubmitModerationCaseRequest) (ModerationCase, error) {
	if err := s.validate(); err != nil {
		return ModerationCase{}, err
	}
	actor, err := s.requireActiveActor(ctx, actor)
	if err != nil {
		return ModerationCase{}, err
	}
	store, ok := s.Store.(*DurableStore)
	if !ok {
		return ModerationCase{}, ErrIntegrationConfiguration
	}
	req.Kind = strings.ToUpper(strings.TrimSpace(req.Kind))
	req.Reason = strings.TrimSpace(req.Reason)
	if !caseReason(req.Reason) || req.ExpectedRevision < 1 || strings.ContainsRune(actor, 0) || (req.Kind != "REPORT" && req.Kind != "APPEAL") {
		return ModerationCase{}, ErrInvalidInput
	}
	if (req.Kind == "REPORT" && req.TargetEventID != "") || (req.Kind == "APPEAL" && req.TargetEventID == "") {
		return ModerationCase{}, ErrInvalidInput
	}
	p, err := store.Get(ctx, pid)
	if err != nil {
		return ModerationCase{}, err
	}
	if req.Kind == "REPORT" {
		allowed, e := s.Auth.CanRead(ctx, actor, p)
		if e != nil {
			return ModerationCase{}, e
		}
		if !allowed {
			return ModerationCase{}, ErrNotFound
		}
	} else {
		if p.Author != actor {
			return ModerationCase{}, ErrUnauthorized
		}
		allowed, e := s.Auth.CanEdit(ctx, actor, p)
		if e != nil {
			return ModerationCase{}, e
		}
		if !allowed {
			return ModerationCase{}, ErrUnauthorized
		}
	}
	id := caseID(req.Kind, pid, actor, req.ExpectedRevision, req.TargetEventID)
	result := ModerationCase{ID: id, PublicationID: pid, Revision: req.ExpectedRevision, Kind: req.Kind, Submitter: actor, Reason: req.Reason, TargetEventID: req.TargetEventID, CreatedAt: s.now(), Status: "OPEN"}
	if req.Kind == "REPORT" && p.Status == StatusPublished {
		if e := s.verifyPublishedRights(ctx, p); e != nil {
			return ModerationCase{}, e
		}
	}
	err = store.update(ctx, func(d *durableStoreData) error {
		current, ok := d.Publications[pid]
		if !ok {
			return ErrNotFound
		}
		if !reflect.DeepEqual(current, p) {
			return ErrConflict
		}
		if old, ok := d.Cases[id]; ok {
			if old.Reason != req.Reason {
				return ErrConflict
			}
			result = old
			return nil
		}
		if p.Revision != req.ExpectedRevision {
			return ErrConflict
		}
		if req.Kind == "REPORT" {
			if p.Status != StatusPublished {
				return ErrConflict
			}
		} else {
			event := latestModeration(*d, pid)
			if p.Status != StatusHidden || event.Action != "HIDE" || event.ID != req.TargetEventID {
				return ErrConflict
			}
		}
		if d.Cases == nil {
			d.Cases = map[string]ModerationCase{}
		}
		d.Cases[id] = result
		return nil
	})
	if err != nil {
		return ModerationCase{}, err
	}
	return result, nil
}
func (s Service) ListModerationCases(ctx context.Context, actor, pid string, offset, limit int) ([]ModerationCase, int, error) {
	if err := s.validate(); err != nil {
		return nil, 0, err
	}
	actor, err := s.requireActiveActor(ctx, actor)
	if err != nil {
		return nil, 0, err
	}
	if offset < 0 || limit < 1 || limit > 100 {
		return nil, 0, ErrInvalidInput
	}
	store, ok := s.Store.(*DurableStore)
	if !ok {
		return nil, 0, ErrIntegrationConfiguration
	}
	rows := []ModerationCase{}
	err = store.view(ctx, func(d durableStoreData) error {
		if pid != "" {
			p, ok := d.Publications[pid]
			if !ok {
				return ErrNotFound
			}
			own := false
			for _, c := range d.Cases {
				if c.PublicationID == pid && c.Submitter == actor {
					own = true
					break
				}
			}
			if !own {
				read, e := s.Auth.CanRead(ctx, actor, p)
				if e != nil {
					return e
				}
				moderate, e := s.Auth.CanModerate(ctx, actor, p)
				if e != nil {
					return e
				}
				if !read && !moderate && p.Author != actor {
					return ErrNotFound
				}
			}
		}
		if pid == "" {
			allowed, e := s.Auth.CanModerate(ctx, actor, Publication{})
			if e != nil {
				return e
			}
			if !allowed {
				return ErrUnauthorized
			}
		}
		for _, c := range d.Cases {
			if pid != "" && c.PublicationID != pid {
				continue
			}
			if c.Submitter != actor {
				allowed, e := s.Auth.CanModerate(ctx, actor, d.Publications[c.PublicationID])
				if e != nil {
					return e
				}
				if !allowed {
					continue
				}
			}
			rows = append(rows, c)
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].CreatedAt.Equal(rows[j].CreatedAt) {
			return rows[i].ID < rows[j].ID
		}
		return rows[i].CreatedAt.After(rows[j].CreatedAt)
	})
	total := len(rows)
	if offset >= total {
		return []ModerationCase{}, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return rows[offset:end], total, nil
}
func (s Service) ResolveModerationCase(ctx context.Context, actor, id string, req ResolveModerationCaseRequest) (ModerationCase, error) {
	if err := s.validate(); err != nil {
		return ModerationCase{}, err
	}
	actor, err := s.requireActiveActor(ctx, actor)
	if err != nil {
		return ModerationCase{}, err
	}
	store, ok := s.Store.(*DurableStore)
	if !ok {
		return ModerationCase{}, ErrIntegrationConfiguration
	}
	req.Decision = strings.ToUpper(strings.TrimSpace(req.Decision))
	req.Reason = strings.TrimSpace(req.Reason)
	if !caseReason(req.Reason) {
		return ModerationCase{}, ErrInvalidInput
	}
	var c ModerationCase
	var p Publication
	var hide ModerationEvent
	err = store.view(ctx, func(d durableStoreData) error {
		var found bool
		c, found = d.Cases[id]
		if !found {
			return ErrNotFound
		}
		p = d.Publications[c.PublicationID]
		hide, _ = moderationEvent(d, p.ID, c.TargetEventID)
		return nil
	})
	if err != nil {
		return ModerationCase{}, err
	}
	allowed, err := s.Auth.CanModerate(ctx, actor, p)
	if err != nil {
		return ModerationCase{}, err
	}
	if !allowed || actor == c.Submitter || (c.Kind == "APPEAL" && actor == hide.Actor) {
		return ModerationCase{}, ErrUnauthorized
	}
	if !caseDecision(c.Kind, req.Decision) {
		return ModerationCase{}, ErrInvalidInput
	}
	if c.Status != "OPEN" {
		if c.Reviewer == actor && c.Decision == req.Decision && c.DecisionReason == req.Reason {
			return c, nil
		}
		return ModerationCase{}, ErrConflict
	}
	result := c
	now := s.now()
	result.Status = "RESOLVED"
	result.Decision = req.Decision
	result.DecisionReason = req.Reason
	result.Reviewer = actor
	result.ResolvedAt = &now
	if req.Decision == "RESTORE" {
		if p.Status != StatusHidden || p.Revision != c.Revision {
			return ModerationCase{}, ErrConflict
		}
		if err := s.verifyPublishedRights(ctx, p); err != nil {
			return ModerationCase{}, err
		}
		if _, err := s.getBody(ctx, p); err != nil {
			return ModerationCase{}, err
		}
		after := p
		after.Status = StatusPublished
		after.UpdatedAt = now
		event := ModerationEvent{PublicationID: p.ID, Revision: p.Revision, Actor: actor, Action: "RESTORE", Reason: req.Reason, FromStatus: StatusHidden, ToStatus: StatusPublished, CreatedAt: now}
		err = store.commitChange(ctx, p, after, nil, &event, func(d *durableStoreData) error {
			if !reflect.DeepEqual(d.Cases[id], c) {
				return ErrConflict
			}
			rows := d.Moderation[p.ID]
			if len(rows) < 2 || rows[len(rows)-2].ID != c.TargetEventID {
				return ErrConflict
			}
			result.ResolvedEventID = event.ID
			d.Cases[id] = result
			return nil
		})
		if err != nil {
			return ModerationCase{}, err
		}
		if after.Visibility == VisibilityPublic {
			_ = s.syncSearch(ctx, after, false)
		}
	} else {
		err = store.update(ctx, func(d *durableStoreData) error {
			if !reflect.DeepEqual(d.Cases[id], c) {
				return ErrConflict
			}
			d.Cases[id] = result
			return nil
		})
		if err != nil {
			return ModerationCase{}, err
		}
	}
	return result, nil
}

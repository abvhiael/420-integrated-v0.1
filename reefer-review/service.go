package reeferreview

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"
)

var (
	ErrInvalidInput = errors.New("invalid input")
	ErrUnauthorized = errors.New("unauthorized")
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
)

type Identity interface {
	Active(context.Context, string) (bool, error)
}

type Authorizer interface {
	CanPublish(context.Context, string, Publication) (bool, error)
	CanModerate(context.Context, string, Publication) (bool, error)
	CanEdit(context.Context, string, Publication) (bool, error)
	CanTombstone(context.Context, string, Publication) (bool, error)
	CanRead(context.Context, string, Publication) (bool, error)
}

type Rights interface {
	Assert(context.Context, string, string) (string, error)
}

type BlobStore interface {
	Put(context.Context, string, []byte) (string, error)
	Get(context.Context, string) ([]byte, error)
}

type Store interface {
	Put(context.Context, Publication) error
	Get(context.Context, string) (Publication, error)
	List(context.Context, int, int) ([]Publication, int, error)
	ListAll(context.Context) ([]Publication, error)
	BindIdempotency(context.Context, string, string, string) (string, error)
	AppendRevision(context.Context, PublicationRevision) (PublicationRevision, error)
	UpdateRevision(context.Context, PublicationRevision) error
	GetRevision(context.Context, string, string) (PublicationRevision, error)
	ListRevisions(context.Context, string) ([]PublicationRevision, error)
	AppendModerationEvent(context.Context, ModerationEvent) (ModerationEvent, error)
	ListModerationEvents(context.Context, string) ([]ModerationEvent, error)
}

type Search interface {
	Upsert(context.Context, Publication) error
	Delete(context.Context, string) error
}

type Notifications interface {
	Published(context.Context, Publication) error
}

type Mail interface {
	Published(context.Context, Publication) error
}

type Service struct {
	Identity      Identity
	Auth          Authorizer
	Rights        Rights
	Blobs         BlobStore
	Store         Store
	Search        Search
	Notifications Notifications
	Mail          Mail
	Now           func() time.Time
}

func (s Service) validate() error {
	if s.Identity == nil || s.Auth == nil || s.Rights == nil || s.Blobs == nil || s.Store == nil || s.Search == nil || s.Notifications == nil || s.Mail == nil {
		return errors.New("reefer review dependencies incomplete")
	}
	return nil
}

func validVisibility(v Visibility) bool {
	switch v {
	case VisibilityPublic, VisibilityUnlisted, VisibilityFollowers, VisibilityCommunityOnly, VisibilityPrivate, VisibilityOrganizationMembers, VisibilityModerators, VisibilityAdmins:
		return true
	default:
		return false
	}
}

func (s Service) now() time.Time {
	if s.Now != nil {
		return s.Now().UTC()
	}
	return time.Now().UTC()
}

func (s Service) requireActiveActor(ctx context.Context, actor string) (string, error) {
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return "", ErrUnauthorized
	}
	active, err := s.Identity.Active(ctx, actor)
	if err != nil {
		return "", err
	}
	if !active {
		return "", ErrUnauthorized
	}
	return actor, nil
}

func bodyDigest(body string) string {
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:])
}

func (s Service) putBody(ctx context.Context, owner, digest string, body []byte) (string, error) {
	if scoped, ok := s.Blobs.(OwnerScopedBlobStore); ok {
		ref, err := scoped.PutForOwner(ctx, owner, digest, body)
		if err != nil {
			return "", err
		}
		if strings.TrimSpace(ref) == "" {
			return "", ErrStorageIntegrity
		}
		return ref, nil
	}
	ref, err := s.Blobs.Put(ctx, digest, body)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(ref) == "" {
		return "", ErrStorageIntegrity
	}
	return ref, nil
}

func (s Service) getBody(ctx context.Context, p Publication) ([]byte, error) {
	if p.Status == StatusPublished {
		if err := s.verifyPublishedRights(ctx, p); err != nil {
			return nil, err
		}
	}
	var (
		body []byte
		err  error
	)
	if scoped, ok := s.Blobs.(OwnerScopedBlobStore); ok {
		body, err = scoped.GetForOwner(ctx, p.Author, p.BodyRef)
	} else {
		body, err = s.Blobs.Get(ctx, p.BodyRef)
	}
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(bodyDigest(string(body)), p.BodyDigest) {
		return nil, ErrStorageIntegrity
	}
	return body, nil
}

func (s Service) assertRights(ctx context.Context, actor string, p Publication, digest string, revision int) (string, *RightsProvenance, error) {
	if provider, ok := s.Rights.(RevisionRightsProvider); ok {
		claims, valid := sessionForActor(ctx, actor)
		if !valid {
			return "", nil, ErrSessionRequired
		}
		req := RightsAssertionRequest{Actor: actor, Wallet: strings.ToLower(claims.Wallet), PublicationID: p.ID, BodyDigest: digest, Revision: revision, ChainID: claims.ChainID, Network: claims.Network}
		evidence, err := provider.AssertProvenance(ctx, req)
		if err != nil {
			return "", nil, err
		}
		if err := ValidateRevisionRights(req, evidence); err != nil {
			return "", nil, err
		}
		return evidence.RightID, &evidence, nil
	}
	if _, ok := s.Rights.(RightsProvenanceProvider); ok {
		evidence, err := validateRightsProvenance(ctx, actor, p.ID, digest, s.Rights)
		if err != nil {
			return "", nil, err
		}
		return evidence.RightID, &evidence, nil
	}
	claim, err := s.Rights.Assert(ctx, actor, digest)
	if err != nil {
		return "", nil, err
	}
	if strings.TrimSpace(claim) == "" {
		return "", nil, fmt.Errorf("rights assertion empty")
	}
	return claim, nil, nil
}

func (s Service) CreateDraft(ctx context.Context, actor string, req CreateDraftRequest) (Publication, error) {
	if err := s.validate(); err != nil {
		return Publication{}, err
	}
	actor = strings.TrimSpace(actor)
	if actor == "" {
		return Publication{}, ErrInvalidInput
	}
	var err error
	actor, err = s.requireActiveActor(ctx, actor)
	if err != nil {
		return Publication{}, err
	}
	req.Title = strings.TrimSpace(req.Title)
	req.IdempotencyKey = strings.TrimSpace(req.IdempotencyKey)
	if req.IdempotencyKey == "" || strings.ContainsRune(req.IdempotencyKey, 0) || strings.ContainsRune(actor, 0) || req.Title == "" || strings.TrimSpace(req.Body) == "" || !validVisibility(req.Visibility) {
		return Publication{}, ErrInvalidInput
	}

	digest := bodyDigest(req.Body)
	fpSum := sha256.Sum256([]byte(req.Title + "\x00" + digest + "\x00" + string(req.Visibility)))
	fingerprint := hex.EncodeToString(fpSum[:])
	if store, ok := s.Store.(*DurableStore); ok {
		return s.createDurableDraft(ctx, store, actor, req, digest, fingerprint)
	}
	proposed := stableID(actor, req.IdempotencyKey)
	id, err := s.Store.BindIdempotency(ctx, actor, req.IdempotencyKey, fingerprint)
	if err != nil {
		return Publication{}, err
	}
	if id != "" && id != proposed {
		p, e := s.Store.Get(ctx, id)
		return p, e
	}
	if id == proposed {
		if existing, e := s.Store.Get(ctx, proposed); e == nil {
			return existing, nil
		}
	}

	ref, err := s.putBody(ctx, actor, digest, []byte(req.Body))
	if err != nil {
		return Publication{}, err
	}
	now := s.now()
	revision, err := s.Store.AppendRevision(ctx, PublicationRevision{
		PublicationID: proposed,
		Editor:        actor,
		Title:         req.Title,
		Summary:       strings.TrimSpace(req.Summary),
		BodyRef:       ref,
		BodyDigest:    digest,
		Visibility:    req.Visibility,
		CreatedAt:     now,
	})
	if err != nil {
		return Publication{}, err
	}
	p := Publication{
		ID: proposed, Namespace: ServiceID, Version: "v2", Author: actor,
		Title: req.Title, Summary: strings.TrimSpace(req.Summary), BodyRef: ref, BodyDigest: digest,
		Visibility: req.Visibility, Status: StatusDraft, Source: "USER_AUTHORED",
		CurrentRevisionID: revision.ID, Revision: revision.Number,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := s.Store.Put(ctx, p); err != nil {
		return Publication{}, err
	}
	return p, nil
}

func stableID(actor, key string) string {
	h := sha256.Sum256([]byte(ServiceID + "\x00" + actor + "\x00" + key))
	return "pub_" + hex.EncodeToString(h[:12])
}

func (s Service) Publish(ctx context.Context, actor, id string) (Publication, []string, error) {
	return s.publish(ctx, actor, id, 0)
}
func (s Service) PublishAtRevision(ctx context.Context, actor, id string, expected int) (Publication, []string, error) {
	if expected < 1 {
		return Publication{}, nil, ErrInvalidInput
	}
	return s.publish(ctx, actor, id, expected)
}
func (s Service) publish(ctx context.Context, actor, id string, expected int) (Publication, []string, error) {
	if err := s.validate(); err != nil {
		return Publication{}, nil, err
	}
	var err error
	actor, err = s.requireActiveActor(ctx, actor)
	if err != nil {
		return Publication{}, nil, err
	}
	p, err := s.Store.Get(ctx, id)
	if err != nil {
		return Publication{}, nil, err
	}
	before := p
	if p.Status != StatusDraft || (expected > 0 && expected != p.Revision) {
		return Publication{}, nil, ErrConflict
	}
	ok, err := s.Auth.CanPublish(ctx, actor, p)
	if err != nil {
		return Publication{}, nil, err
	}
	if !ok {
		return Publication{}, nil, ErrUnauthorized
	}
	// A durable draft reference is not proof that its Storage object remains
	// retrievable. Do not publish a missing or corrupted article.
	if _, scoped := s.Blobs.(OwnerScopedBlobStore); scoped {
		if _, err := s.getBody(ctx, p); err != nil {
			return Publication{}, nil, err
		}
	}
	claim, provenance, err := s.assertRights(ctx, actor, p, p.BodyDigest, p.Revision)
	if err != nil {
		return Publication{}, nil, err
	}
	now := s.now()
	p.RightsClaim = claim
	p.RightsProvenance = provenance
	p.Status = StatusPublished
	p.PublishedAt = &now
	p.UpdatedAt = now
	revision, err := s.Store.GetRevision(ctx, p.ID, p.CurrentRevisionID)
	if err != nil {
		return Publication{}, nil, err
	}
	revision.RightsClaim = claim
	revision.RightsProvenance = provenance
	if store, durable := s.Store.(*DurableStore); durable {
		if err := store.commitChange(ctx, before, p, &revision, nil); err != nil {
			return Publication{}, nil, err
		}
	} else {
		if err := s.Store.Put(ctx, p); err != nil {
			return Publication{}, nil, err
		}
		if err := s.Store.UpdateRevision(ctx, revision); err != nil {
			return Publication{}, nil, err
		}
	}
	return p, s.publishProjections(ctx, p), nil
}

func (s Service) publishProjections(ctx context.Context, p Publication) []string {
	warnings := []string{}
	if p.Visibility == VisibilityPublic {
		if err := s.syncSearch(ctx, p, false); err != nil {
			warnings = append(warnings, "search:"+err.Error())
		}
	}
	if p.Visibility == VisibilityPublic {
		if err := s.syncCommunication(ctx, p, IntegrationNotifications); err != nil {
			warnings = append(warnings, "notifications:"+err.Error())
		}
		if err := s.syncCommunication(ctx, p, IntegrationMail); err != nil {
			warnings = append(warnings, "mail:"+err.Error())
		}
	}
	return warnings
}

func (s Service) Update(ctx context.Context, actor, id string, req UpdatePublicationRequest) (Publication, []string, error) {
	if err := s.validate(); err != nil {
		return Publication{}, nil, err
	}
	var err error
	actor, err = s.requireActiveActor(ctx, actor)
	if err != nil {
		return Publication{}, nil, err
	}
	p, err := s.Store.Get(ctx, id)
	if err != nil {
		return Publication{}, nil, err
	}
	before := p
	if p.Status != StatusDraft && p.Status != StatusPublished {
		return Publication{}, nil, ErrConflict
	}
	ok, err := s.Auth.CanEdit(ctx, actor, p)
	if err != nil {
		return Publication{}, nil, err
	}
	if !ok {
		return Publication{}, nil, ErrUnauthorized
	}
	if req.ExpectedRevision < 0 {
		return Publication{}, nil, ErrInvalidInput
	}
	if req.ExpectedRevision > 0 && req.ExpectedRevision != p.Revision {
		return Publication{}, nil, ErrConflict
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" || strings.TrimSpace(req.Body) == "" || !validVisibility(req.Visibility) {
		return Publication{}, nil, ErrInvalidInput
	}

	digest := bodyDigest(req.Body)
	ref, err := s.putBody(ctx, p.Author, digest, []byte(req.Body))
	if err != nil {
		return Publication{}, nil, err
	}
	now := s.now()
	revision := PublicationRevision{
		PublicationID: p.ID, Editor: actor, Title: req.Title, Summary: strings.TrimSpace(req.Summary),
		BodyRef: ref, BodyDigest: digest, Visibility: req.Visibility, CreatedAt: now,
	}
	if p.Status == StatusPublished {
		claim, provenance, e := s.assertRights(ctx, actor, p, digest, p.Revision+1)
		if e != nil {
			return Publication{}, nil, e
		}
		revision.RightsClaim = claim
		revision.RightsProvenance = provenance
	}
	store, durable := s.Store.(*DurableStore)
	if durable {
		revision.Number = before.Revision + 1
		revision.ID = fmt.Sprintf("rev_%s_%06d", p.ID, revision.Number)
	} else {
		revision, err = s.Store.AppendRevision(ctx, revision)
		if err != nil {
			return Publication{}, nil, err
		}
	}

	wasPublic := p.Status == StatusPublished && p.Visibility == VisibilityPublic
	p.Title = revision.Title
	p.Summary = revision.Summary
	p.BodyRef = revision.BodyRef
	p.BodyDigest = revision.BodyDigest
	p.Visibility = revision.Visibility
	p.RightsClaim = revision.RightsClaim
	p.RightsProvenance = revision.RightsProvenance
	p.CurrentRevisionID = revision.ID
	p.Revision = revision.Number
	p.UpdatedAt = now
	if durable {
		if err := store.commitChange(ctx, before, p, &revision, nil); err != nil {
			return Publication{}, nil, err
		}
	} else if err := s.Store.Put(ctx, p); err != nil {
		return Publication{}, nil, err
	}

	warnings := []string{}
	if p.Status == StatusPublished {
		if wasPublic && p.Visibility != VisibilityPublic {
			if err := s.syncSearch(ctx, p, true); err != nil {
				warnings = append(warnings, "search-delete:"+err.Error())
			}
		}
		if p.Visibility == VisibilityPublic {
			if err := s.syncSearch(ctx, p, false); err != nil {
				warnings = append(warnings, "search:"+err.Error())
			}
		}
	}
	return p, warnings, nil
}

func (s Service) Moderate(ctx context.Context, actor, id, action, reason string) (Publication, ModerationEvent, error) {
	if err := s.validate(); err != nil {
		return Publication{}, ModerationEvent{}, err
	}
	var err error
	actor, err = s.requireActiveActor(ctx, actor)
	if err != nil {
		return Publication{}, ModerationEvent{}, err
	}
	p, err := s.Store.Get(ctx, id)
	if err != nil {
		return Publication{}, ModerationEvent{}, err
	}
	before := p
	ok, err := s.Auth.CanModerate(ctx, actor, p)
	if err != nil {
		return Publication{}, ModerationEvent{}, err
	}
	if !ok {
		return Publication{}, ModerationEvent{}, ErrUnauthorized
	}
	from := p.Status
	action = strings.ToUpper(strings.TrimSpace(action))
	switch action {
	case "HIDE":
		if p.Status != StatusPublished {
			return Publication{}, ModerationEvent{}, ErrConflict
		}
		p.Status = StatusHidden
	case "RESTORE":
		if p.Status != StatusHidden {
			return Publication{}, ModerationEvent{}, ErrConflict
		}
		if err := s.verifyPublishedRights(ctx, p); err != nil {
			return Publication{}, ModerationEvent{}, err
		}
		if _, err := s.getBody(ctx, p); err != nil {
			return Publication{}, ModerationEvent{}, err
		}
		p.Status = StatusPublished
	default:
		return Publication{}, ModerationEvent{}, ErrInvalidInput
	}
	now := s.now()
	p.UpdatedAt = now
	event := ModerationEvent{
		PublicationID: p.ID, Revision: p.Revision, Actor: actor, Action: action, Reason: strings.TrimSpace(reason),
		FromStatus: from, ToStatus: p.Status, CreatedAt: now,
	}
	if store, durable := s.Store.(*DurableStore); durable {
		if err := store.commitChange(ctx, before, p, nil, &event); err != nil {
			return Publication{}, ModerationEvent{}, err
		}
	} else {
		if err := s.Store.Put(ctx, p); err != nil {
			return Publication{}, ModerationEvent{}, err
		}
		event, err = s.Store.AppendModerationEvent(ctx, event)
		if err != nil {
			return Publication{}, ModerationEvent{}, err
		}
	}
	if p.Status != StatusPublished {
		_ = s.syncSearch(ctx, p, true)
	} else if p.Visibility == VisibilityPublic {
		_ = s.syncSearch(ctx, p, false)
	}
	return p, event, nil
}

func (s Service) Tombstone(ctx context.Context, actor, id, reason string) (Publication, ModerationEvent, error) {
	if err := s.validate(); err != nil {
		return Publication{}, ModerationEvent{}, err
	}
	var err error
	actor, err = s.requireActiveActor(ctx, actor)
	if err != nil {
		return Publication{}, ModerationEvent{}, err
	}
	p, err := s.Store.Get(ctx, id)
	if err != nil {
		return Publication{}, ModerationEvent{}, err
	}
	before := p
	if p.Status == StatusTombstoned {
		return Publication{}, ModerationEvent{}, ErrConflict
	}
	ok, err := s.Auth.CanTombstone(ctx, actor, p)
	if err != nil {
		return Publication{}, ModerationEvent{}, err
	}
	if !ok {
		return Publication{}, ModerationEvent{}, ErrUnauthorized
	}
	from := p.Status
	p.Status = StatusTombstoned
	p.UpdatedAt = s.now()
	event := ModerationEvent{
		PublicationID: p.ID, Revision: p.Revision, Actor: actor, Action: "TOMBSTONE", Reason: strings.TrimSpace(reason),
		FromStatus: from, ToStatus: StatusTombstoned, CreatedAt: p.UpdatedAt,
	}
	if store, durable := s.Store.(*DurableStore); durable {
		if err := store.commitChange(ctx, before, p, nil, &event); err != nil {
			return Publication{}, ModerationEvent{}, err
		}
	} else {
		if err := s.Store.Put(ctx, p); err != nil {
			return Publication{}, ModerationEvent{}, err
		}
		event, err = s.Store.AppendModerationEvent(ctx, event)
		if err != nil {
			return Publication{}, ModerationEvent{}, err
		}
	}
	if p.Status != StatusPublished {
		_ = s.syncSearch(ctx, p, true)
	} else if p.Visibility == VisibilityPublic {
		_ = s.syncSearch(ctx, p, false)
	}
	return p, event, nil
}

func (s Service) Get(ctx context.Context, id string) (Publication, []byte, error) {
	p, err := s.Store.Get(ctx, id)
	if err != nil {
		return Publication{}, nil, err
	}
	body, err := s.getBody(ctx, p)
	return p, body, err
}

func (s Service) GetPublic(ctx context.Context, id string) (Publication, []byte, error) {
	p, err := s.Store.Get(ctx, id)
	if err != nil {
		return Publication{}, nil, err
	}
	if p.Status != StatusPublished || p.Visibility != VisibilityPublic {
		return Publication{}, nil, ErrNotFound
	}
	body, err := s.getBody(ctx, p)
	return p, body, err
}

func (s Service) GetForActor(ctx context.Context, actor, id string) (Publication, []byte, error) {
	if err := s.validate(); err != nil {
		return Publication{}, nil, err
	}
	p, err := s.Store.Get(ctx, id)
	if err != nil {
		return Publication{}, nil, err
	}
	actor = strings.TrimSpace(actor)
	if actor == "" {
		if p.Status != StatusPublished || (p.Visibility != VisibilityPublic && p.Visibility != VisibilityUnlisted) {
			return Publication{}, nil, ErrNotFound
		}
		return s.readCurrentBody(ctx, p)
	}
	if _, err := s.requireActiveActor(ctx, actor); err != nil {
		return Publication{}, nil, err
	}
	ok, err := s.Auth.CanRead(ctx, actor, p)
	if err != nil {
		return Publication{}, nil, err
	}
	if !ok {
		return Publication{}, nil, ErrNotFound
	}
	return s.readCurrentBody(ctx, p)
}

// Refuse a stale authorized snapshot if publication state changes during
// dependency verification or body retrieval.
func (s Service) readCurrentBody(ctx context.Context, p Publication) (Publication, []byte, error) {
	body, err := s.getBody(ctx, p)
	if err != nil {
		return Publication{}, nil, err
	}
	fresh, err := s.Store.Get(ctx, p.ID)
	if err != nil {
		return Publication{}, nil, err
	}
	if !reflect.DeepEqual(p, fresh) {
		return Publication{}, nil, ErrConflict
	}
	return p, body, nil
}

func (s Service) List(ctx context.Context, offset, limit int) ([]Publication, int, error) {
	if limit < 1 || limit > 100 {
		return nil, 0, ErrInvalidInput
	}
	if _, strict := s.Rights.(RevisionRightsProvider); !strict {
		return s.Store.List(ctx, offset, limit)
	}
	all, err := s.Store.ListAll(ctx)
	if err != nil {
		return nil, 0, err
	}
	visible := make([]Publication, 0, len(all))
	for _, p := range all {
		if p.Status != StatusPublished || p.Visibility != VisibilityPublic {
			continue
		}
		if err := s.verifyPublishedRights(ctx, p); err != nil {
			if errors.Is(err, ErrRightsInvalidated) {
				continue
			}
			return nil, 0, err
		}
		visible = append(visible, p)
	}
	total := len(visible)
	if offset < 0 {
		return nil, 0, ErrInvalidInput
	}
	if offset >= total {
		return []Publication{}, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return visible[offset:end], total, nil
}

func (s Service) ListEditorial(ctx context.Context, actor string, offset, limit int) ([]Publication, int, error) {
	if limit < 1 || limit > 100 || offset < 0 {
		return nil, 0, ErrInvalidInput
	}
	var err error
	actor, err = s.requireActiveActor(ctx, actor)
	if err != nil {
		return nil, 0, err
	}
	all, err := s.Store.ListAll(ctx)
	if err != nil {
		return nil, 0, err
	}
	visible := make([]Publication, 0, len(all))
	for _, p := range all {
		if actor == p.Author {
			visible = append(visible, p)
			continue
		}
		ok, e := s.Auth.CanModerate(ctx, actor, p)
		if e != nil {
			return nil, 0, e
		}
		if ok {
			visible = append(visible, p)
		}
	}
	total := len(visible)
	if offset > total {
		return nil, total, ErrInvalidInput
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return append([]Publication(nil), visible[offset:end]...), total, nil
}

func (s Service) ListRevisions(ctx context.Context, actor, id string) ([]PublicationRevision, error) {
	if err := s.validate(); err != nil {
		return nil, err
	}
	actor, err := s.requireActiveActor(ctx, actor)
	if err != nil {
		return nil, err
	}
	p, err := s.Store.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	allowed := actor == p.Author
	if !allowed {
		allowed, err = s.Auth.CanEdit(ctx, actor, p)
		if err != nil {
			return nil, err
		}
	}
	if !allowed {
		allowed, err = s.Auth.CanModerate(ctx, actor, p)
		if err != nil {
			return nil, err
		}
	}
	if !allowed {
		return nil, ErrUnauthorized
	}
	return s.Store.ListRevisions(ctx, id)
}

func (s Service) ListModerationHistory(ctx context.Context, actor, id string) ([]ModerationEvent, error) {
	if err := s.validate(); err != nil {
		return nil, err
	}
	actor, err := s.requireActiveActor(ctx, actor)
	if err != nil {
		return nil, err
	}
	p, err := s.Store.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	allowed := actor == p.Author
	if !allowed {
		allowed, err = s.Auth.CanModerate(ctx, actor, p)
		if err != nil {
			return nil, err
		}
	}
	if !allowed {
		return nil, ErrUnauthorized
	}
	return s.Store.ListModerationEvents(ctx, id)
}

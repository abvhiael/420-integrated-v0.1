package reeferreview

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"syscall"
	"time"
)

const DurableStoreSchemaVersion = 2

var (
	ErrDurableStoreCorrupt   = errors.New("reefer review: durable store corrupt")
	ErrDurableStoreSchemaNew = errors.New("reefer review: durable store schema too new")
)

type durableIdempotencyRecord struct {
	ID          string `json:"id"`
	Fingerprint string `json:"fingerprint"`
}

type durableStoreData struct {
	SchemaVersion        int                                 `json:"schema_version"`
	Publications         map[string]Publication              `json:"publications"`
	Idempotency          map[string]durableIdempotencyRecord `json:"idempotency"`
	Revisions            map[string][]PublicationRevision    `json:"revisions"`
	Moderation           map[string][]ModerationEvent        `json:"moderation"`
	Cases                map[string]ModerationCase           `json:"moderation_cases,omitempty"`
	InterruptedRevisions map[string][]PublicationRevision    `json:"interrupted_revisions,omitempty"`
	SearchGeneration     uint64                              `json:"search_generation,omitempty"`
	SearchPending        map[string]uint64                   `json:"search_pending,omitempty"`
	MailPending          map[string]int                      `json:"mail_pending,omitempty"`
	NotificationPending  map[string]int                      `json:"notification_pending,omitempty"`
}

type DurableStore struct {
	path     string
	lockPath string
}

func OpenDurableStore(path string) (*DurableStore, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, errors.New("reefer review: durable store path required")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
		return nil, err
	}
	s := &DurableStore{path: abs, lockPath: abs + ".lock"}
	if err := s.initialize(context.Background()); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *DurableStore) Durable() bool { return true }
func (s *DurableStore) Path() string  { return s.path }

func newDurableStoreData() durableStoreData {
	return durableStoreData{
		SchemaVersion: DurableStoreSchemaVersion,
		Publications:  map[string]Publication{},
		Idempotency:   map[string]durableIdempotencyRecord{},
		Revisions:     map[string][]PublicationRevision{},
		Moderation:    map[string][]ModerationEvent{},
	}
}

func normalizeDurableStoreData(d *durableStoreData) {
	if d.Publications == nil {
		d.Publications = map[string]Publication{}
	}
	if d.Idempotency == nil {
		d.Idempotency = map[string]durableIdempotencyRecord{}
	}
	if d.Revisions == nil {
		d.Revisions = map[string][]PublicationRevision{}
	}
	if d.Moderation == nil {
		d.Moderation = map[string][]ModerationEvent{}
	}
}

func (s *DurableStore) initialize(ctx context.Context) error {
	return s.withLock(ctx, true, func() error {
		d, missing, migrated, err := s.loadUnlocked()
		if err != nil {
			return err
		}
		if missing || migrated {
			if err := s.writeUnlocked(d); err != nil {
				return err
			}
		}
		// Never promote a temp file left by an interrupted writer. Under
		// the same exclusive lock no cooperating writer can own these files.
		dir := filepath.Dir(s.path)
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		prefix := "." + filepath.Base(s.path) + ".reefer-review-store-"
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), prefix) && entry.Type().IsRegular() {
				if err := os.Remove(filepath.Join(dir, entry.Name())); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (s *DurableStore) withLock(ctx context.Context, exclusive bool, fn func() error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f, err := os.OpenFile(s.lockPath, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()

	mode := syscall.LOCK_SH
	if exclusive {
		mode = syscall.LOCK_EX
	}
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return ErrDurableStoreCorrupt
	}
	for {
		err = syscall.Flock(int(f.Fd()), mode|syscall.LOCK_NB)
		if err == nil {
			break
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EINTR) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Millisecond):
		}
	}
	defer syscall.Flock(int(f.Fd()), syscall.LOCK_UN)

	if err := ctx.Err(); err != nil {
		return err
	}
	return fn()
}

func (s *DurableStore) loadUnlocked() (durableStoreData, bool, bool, error) {
	info, err := os.Lstat(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return newDurableStoreData(), true, false, nil
	}
	if err != nil {
		return durableStoreData{}, false, false, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > backupMaxFileSize {
		return durableStoreData{}, false, false, ErrDurableStoreCorrupt
	}
	raw, err := os.ReadFile(s.path)
	if err != nil {
		return durableStoreData{}, false, false, err
	}
	d, migrated, err := decodePublicationState(raw)
	return d, false, migrated, err
}

func decodePublicationState(raw []byte) (durableStoreData, bool, error) {
	var d durableStoreData
	if len(raw) == 0 || int64(len(raw)) > backupMaxFileSize || json.Unmarshal(raw, &d) != nil {
		return d, false, ErrDurableStoreCorrupt
	}
	if d.SchemaVersion > DurableStoreSchemaVersion {
		return d, false, ErrDurableStoreSchemaNew
	}
	if d.SchemaVersion < 0 || strings.TrimSpace(string(raw)) == "null" {
		return d, false, ErrDurableStoreCorrupt
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return d, false, ErrDurableStoreCorrupt
	}
	for _, name := range []string{"publications", "idempotency", "revisions", "moderation"} {
		if _, ok := fields[name]; !ok {
			return d, false, ErrDurableStoreCorrupt
		}
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&d); err != nil || decoder.Decode(new(any)) != io.EOF {
		return d, false, ErrDurableStoreCorrupt
	}
	normalizeDurableStoreData(&d)
	migrated := d.SchemaVersion < DurableStoreSchemaVersion
	if migrated {
		// Old writers committed append-before-pointer and publication-before-
		// Rights updates separately. Retain uncommitted revision rows for
		// operator recovery, but never expose them as committed history.
		if err := migratePublicationState(&d); err != nil {
			return d, false, fmt.Errorf("%w: %v", ErrDurableStoreCorrupt, err)
		}
	}
	if err := validateDurableStoreData(&d); err != nil {
		return d, false, fmt.Errorf("%w: %v", ErrDurableStoreCorrupt, err)
	}
	return d, migrated, nil
}

func migratePublicationState(d *durableStoreData) error {
	if d.InterruptedRevisions != nil {
		return errors.New("unexpected legacy recovery records")
	}
	for id, rows := range d.Revisions {
		for n, row := range rows {
			if row.PublicationID != id || row.Number != n+1 || row.ID == "" {
				return errors.New("invalid legacy revision sequence")
			}
		}
		p, exists := d.Publications[id]
		committed := 0
		if exists {
			if p.Revision < 1 || p.Revision > len(rows) || rows[p.Revision-1].ID != p.CurrentRevisionID {
				return errors.New("legacy publication pointer cannot be reconciled")
			}
			committed = p.Revision
			row := &rows[committed-1]
			// The publication is the old commit point for publish; recover
			// the matching current revision's Rights fields, not its content.
			if (row.RightsClaim != "" || row.RightsProvenance != nil) &&
				(row.RightsClaim != p.RightsClaim || !reflect.DeepEqual(row.RightsProvenance, p.RightsProvenance)) {
				return errors.New("conflicting legacy Rights provenance")
			}
			row.RightsClaim, row.RightsProvenance = p.RightsClaim, p.RightsProvenance
		}
		if len(rows) > committed {
			if d.InterruptedRevisions == nil {
				d.InterruptedRevisions = map[string][]PublicationRevision{}
			}
			d.InterruptedRevisions[id] = append([]PublicationRevision(nil), rows[committed:]...)
		}
		if committed == 0 {
			delete(d.Revisions, id)
		} else {
			d.Revisions[id] = rows[:committed]
		}
	}
	d.SchemaVersion = DurableStoreSchemaVersion
	return nil
}

func (s *DurableStore) writeUnlocked(d durableStoreData) error {
	return s.writeSnapshot(d, os.Rename)
}

// The replacement boundary is explicit so the process-termination test can
// stop a subprocess after the actual writer has fsynced the temporary file.
func (s *DurableStore) writeSnapshot(d durableStoreData, replace func(string, string) error) error {
	d.SchemaVersion = DurableStoreSchemaVersion
	normalizeDurableStoreData(&d)
	if err := validateDurableStoreData(&d); err != nil {
		return fmt.Errorf("%w: %v", ErrDurableStoreCorrupt, err)
	}
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	if int64(len(raw)) > backupMaxFileSize {
		return ErrInvalidInput
	}

	dir := filepath.Dir(s.path)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(s.path)+".reefer-review-store-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(name)
	}
	if err := tmp.Chmod(0o600); err != nil {
		cleanup()
		return err
	}
	if _, err := tmp.Write(raw); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := replace(name, s.path); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Chmod(s.path, 0o600); err != nil {
		return err
	}
	df, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer df.Close()
	return df.Sync()
}

func (s *DurableStore) view(ctx context.Context, fn func(durableStoreData) error) error {
	return s.withLock(ctx, false, func() error {
		d, missing, migrated, err := s.loadUnlocked()
		if err != nil {
			return err
		}
		if missing || migrated {
			return ErrDurableStoreCorrupt
		}
		return fn(d)
	})
}

func (s *DurableStore) update(ctx context.Context, fn func(*durableStoreData) error) error {
	return s.withLock(ctx, true, func() error {
		d, missing, migrated, err := s.loadUnlocked()
		if err != nil {
			return err
		}
		if missing || migrated {
			return ErrDurableStoreCorrupt
		}
		if err := fn(&d); err != nil {
			return err
		}
		return s.writeUnlocked(d)
	})
}

func validateDurableStoreData(d *durableStoreData) error {
	if err := validateModerationCases(d); err != nil {
		return err
	}
	for id, gen := range d.SearchPending {
		if _, ok := d.Publications[id]; !ok || gen == 0 || gen > d.SearchGeneration {
			return fmt.Errorf("invalid pending search %q", id)
		}
	}
	for id, rev := range d.MailPending {
		p, ok := d.Publications[id]
		if !ok || p.Revision != rev || p.Status != StatusPublished || p.Visibility != VisibilityPublic || p.PublishedAt == nil || p.RightsProvenance == nil || ValidateRevisionRights(RightsRequestFromEvidence(*p.RightsProvenance), *p.RightsProvenance) != nil {
			return fmt.Errorf("invalid pending mail %q", id)
		}
	}
	for id, rev := range d.NotificationPending {
		p, ok := d.Publications[id]
		if !ok || p.Revision != rev || p.Status != StatusPublished || p.Visibility != VisibilityPublic || p.PublishedAt == nil || p.RightsProvenance == nil || ValidateRevisionRights(RightsRequestFromEvidence(*p.RightsProvenance), *p.RightsProvenance) != nil {
			return fmt.Errorf("invalid pending notification %q", id)
		}
	}
	if d.SchemaVersion != DurableStoreSchemaVersion {
		return fmt.Errorf("schema version %d", d.SchemaVersion)
	}
	for id, p := range d.Publications {
		if id == "" || p.ID != id || p.Author == "" || p.CurrentRevisionID == "" || p.Revision < 1 || !validVisibility(p.Visibility) || !validPublicationStatus(p.Status) {
			return fmt.Errorf("invalid publication %q", id)
		}
		rows := d.Revisions[id]
		if len(rows) != p.Revision {
			return fmt.Errorf("publication %q revision gap", id)
		}
		found := false
		for i, r := range rows {
			if r.PublicationID != id || r.Number != i+1 || r.ID != fmt.Sprintf("rev_%s_%06d", id, i+1) {
				return fmt.Errorf("invalid revision sequence for %q", id)
			}
			if r.ID == p.CurrentRevisionID {
				if r.Number != p.Revision || r.BodyRef != p.BodyRef || r.BodyDigest != p.BodyDigest || r.Title != p.Title || r.Summary != p.Summary || r.Visibility != p.Visibility || r.RightsClaim != p.RightsClaim || !reflect.DeepEqual(r.RightsProvenance, p.RightsProvenance) {
					return fmt.Errorf("publication %q current revision mismatch", id)
				}
				found = true
			}
		}
		if !found {
			return fmt.Errorf("publication %q current revision missing", id)
		}
	}
	for id := range d.Revisions {
		if _, ok := d.Publications[id]; !ok {
			return fmt.Errorf("orphan committed revision %q", id)
		}
	}
	for key, r := range d.Idempotency {
		actor, idem, ok := strings.Cut(key, "\x00")
		if !ok || actor == "" || idem == "" || r.ID != stableID(actor, idem) || r.Fingerprint == "" {
			return fmt.Errorf("invalid idempotency record")
		}
		if p, exists := d.Publications[r.ID]; exists && p.Author != actor {
			return errors.New("idempotency owner mismatch")
		}
	}
	for pid, rows := range d.Moderation {
		p, exists := d.Publications[pid]
		if !exists {
			return errors.New("orphan moderation history")
		}
		for i, e := range rows {
			if e.PublicationID != pid || e.ID != fmt.Sprintf("mod_%s_%06d", pid, i+1) || e.Actor == "" || e.Revision < 0 || e.Revision > p.Revision || !validModerationTransition(e) {
				return fmt.Errorf("invalid moderation %q[%d]", pid, i)
			}
			if i > 0 && rows[i-1].ToStatus != e.FromStatus {
				return errors.New("moderation transition gap")
			}
		}
		if len(rows) > 0 && rows[len(rows)-1].ToStatus != p.Status {
			return errors.New("moderation status mismatch")
		}
	}
	for id, p := range d.Publications {
		if (p.Status == StatusHidden || p.Status == StatusTombstoned) && len(d.Moderation[id]) == 0 {
			return errors.New("missing moderation history; manual recovery required")
		}
	}
	for id, rows := range d.InterruptedRevisions {
		for i, row := range rows {
			if row.PublicationID != id || row.ID == "" || row.Number < 1 || (i > 0 && row.Number != rows[i-1].Number+1) {
				return errors.New("invalid quarantined legacy revisions")
			}
		}
	}
	return nil
}

func validPublicationStatus(status Status) bool {
	switch status {
	case StatusDraft, StatusPublished, StatusHidden, StatusTombstoned:
		return true
	}
	return false
}

func validModerationTransition(e ModerationEvent) bool {
	switch e.Action {
	case "HIDE":
		return e.FromStatus == StatusPublished && e.ToStatus == StatusHidden
	case "RESTORE":
		return e.FromStatus == StatusHidden && e.ToStatus == StatusPublished
	case "TOMBSTONE":
		return validPublicationStatus(e.FromStatus) && e.FromStatus != StatusTombstoned && e.ToStatus == StatusTombstoned
	}
	return false
}

func durableIdemKey(actor, key string) string { return actor + "\x00" + key }

func (s *DurableStore) Put(ctx context.Context, p Publication) error {
	return s.update(ctx, func(d *durableStoreData) error {
		if strings.TrimSpace(p.ID) == "" {
			return ErrInvalidInput
		}
		d.Publications[p.ID] = p
		return nil
	})
}

func (s *DurableStore) Get(ctx context.Context, id string) (Publication, error) {
	var out Publication
	err := s.view(ctx, func(d durableStoreData) error {
		p, ok := d.Publications[id]
		if !ok {
			return ErrNotFound
		}
		out = p
		return nil
	})
	return out, err
}

func (s *DurableStore) List(ctx context.Context, offset, limit int) ([]Publication, int, error) {
	var out []Publication
	total := 0
	err := s.view(ctx, func(d durableStoreData) error {
		all := make([]Publication, 0, len(d.Publications))
		for _, p := range d.Publications {
			if p.Status == StatusPublished && p.Visibility == VisibilityPublic {
				all = append(all, p)
			}
		}
		sort.Slice(all, func(i, j int) bool {
			if all[i].CreatedAt.Equal(all[j].CreatedAt) {
				return all[i].ID < all[j].ID
			}
			return all[i].CreatedAt.After(all[j].CreatedAt)
		})
		total = len(all)
		if offset < 0 || offset > total || limit < 1 || limit > 100 {
			return ErrInvalidInput
		}
		end := offset + limit
		if end > total {
			end = total
		}
		out = append([]Publication(nil), all[offset:end]...)
		return nil
	})
	return out, total, err
}

func (s *DurableStore) ListAll(ctx context.Context) ([]Publication, error) {
	var out []Publication
	err := s.view(ctx, func(d durableStoreData) error {
		for _, p := range d.Publications {
			out = append(out, p)
		}
		sort.Slice(out, func(i, j int) bool {
			if out[i].UpdatedAt.Equal(out[j].UpdatedAt) {
				return out[i].ID < out[j].ID
			}
			return out[i].UpdatedAt.After(out[j].UpdatedAt)
		})
		return nil
	})
	return out, err
}

func (s *DurableStore) BindIdempotency(ctx context.Context, actor, key, fp string) (string, error) {
	var id string
	err := s.update(ctx, func(d *durableStoreData) error {
		k := durableIdemKey(actor, key)
		if r, ok := d.Idempotency[k]; ok {
			if r.Fingerprint != fp {
				return ErrConflict
			}
			id = r.ID
			return nil
		}
		id = stableID(actor, key)
		d.Idempotency[k] = durableIdempotencyRecord{ID: id, Fingerprint: fp}
		return nil
	})
	return id, err
}

func sameDurableRevision(a, b PublicationRevision) bool {
	return a.PublicationID == b.PublicationID &&
		a.Editor == b.Editor &&
		a.Title == b.Title &&
		a.Summary == b.Summary &&
		a.BodyRef == b.BodyRef &&
		a.BodyDigest == b.BodyDigest &&
		a.RightsClaim == b.RightsClaim &&
		a.Visibility == b.Visibility
}

func (s *DurableStore) AppendRevision(ctx context.Context, r PublicationRevision) (PublicationRevision, error) {
	var out PublicationRevision
	err := s.update(ctx, func(d *durableStoreData) error {
		rows := d.Revisions[r.PublicationID]
		if len(rows) > 0 && sameDurableRevision(rows[len(rows)-1], r) {
			out = rows[len(rows)-1]
			return nil
		}
		r.Number = len(rows) + 1
		r.ID = fmt.Sprintf("rev_%s_%06d", r.PublicationID, r.Number)
		d.Revisions[r.PublicationID] = append(rows, r)
		out = r
		return nil
	})
	return out, err
}

func (s *DurableStore) UpdateRevision(ctx context.Context, r PublicationRevision) error {
	return s.update(ctx, func(d *durableStoreData) error {
		rows := d.Revisions[r.PublicationID]
		for i := range rows {
			if rows[i].ID == r.ID {
				rows[i] = r
				d.Revisions[r.PublicationID] = rows
				return nil
			}
		}
		return ErrNotFound
	})
}

func (s *DurableStore) GetRevision(ctx context.Context, pid, rid string) (PublicationRevision, error) {
	var out PublicationRevision
	err := s.view(ctx, func(d durableStoreData) error {
		for _, r := range d.Revisions[pid] {
			if r.ID == rid {
				out = r
				return nil
			}
		}
		return ErrNotFound
	})
	return out, err
}

func (s *DurableStore) ListRevisions(ctx context.Context, pid string) ([]PublicationRevision, error) {
	var out []PublicationRevision
	err := s.view(ctx, func(d durableStoreData) error {
		out = append([]PublicationRevision(nil), d.Revisions[pid]...)
		sort.Slice(out, func(i, j int) bool { return out[i].Number > out[j].Number })
		return nil
	})
	return out, err
}

func (s *DurableStore) AppendModerationEvent(ctx context.Context, e ModerationEvent) (ModerationEvent, error) {
	var out ModerationEvent
	err := s.update(ctx, func(d *durableStoreData) error {
		rows := d.Moderation[e.PublicationID]
		e.ID = fmt.Sprintf("mod_%s_%06d", e.PublicationID, len(rows)+1)
		d.Moderation[e.PublicationID] = append(rows, e)
		out = e
		return nil
	})
	return out, err
}

func (s *DurableStore) ListModerationEvents(ctx context.Context, pid string) ([]ModerationEvent, error) {
	var out []ModerationEvent
	err := s.view(ctx, func(d durableStoreData) error {
		out = append([]ModerationEvent(nil), d.Moderation[pid]...)
		sort.Slice(out, func(i, j int) bool {
			if out[i].CreatedAt.Equal(out[j].CreatedAt) {
				return out[i].ID > out[j].ID
			}
			return out[i].CreatedAt.After(out[j].CreatedAt)
		})
		return nil
	})
	return out, err
}

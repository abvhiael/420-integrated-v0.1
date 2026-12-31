package reeferreview

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestRRR04AtomicConcurrentLifecycleAndBackup(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "state.json")
	provider := newRR5StorageProvider()
	first := rr5Service(t, path, provider, rr5Rights{})
	second := rr5Service(t, path, provider, rr5Rights{})
	req := CreateDraftRequest{IdempotencyKey: "concurrent", Title: "Initial", Summary: "Original summary", Body: "initial body", Visibility: VisibilityPublic}
	type result struct {
		p   Publication
		err error
	}
	results := make(chan result, 2)
	start := make(chan struct{})
	for _, svc := range []Service{first, second} {
		go func(s Service) {
			<-start
			p, err := s.CreateDraft(ctx, "writer.420", req)
			results <- result{p, err}
		}(svc)
	}
	close(start)
	a, b := <-results, <-results
	if a.err != nil || b.err != nil || a.p.ID != b.p.ID || a.p.Revision != 1 || b.p.Revision != 1 {
		t.Fatalf("concurrent draft replay: %+v %+v", a, b)
	}
	id := a.p.ID
	changed := req
	changed.Summary = "different summary"
	if _, err := first.CreateDraft(ctx, "writer.420", changed); !errors.Is(err, ErrConflict) {
		t.Fatal("changed summary reused idempotency key", err)
	}
	start = make(chan struct{})
	for n, svc := range []Service{first, second} {
		go func(n int, s Service) {
			<-start
			p, _, err := s.Update(ctx, "writer.420", id, UpdatePublicationRequest{
				Title: []string{"Edit A", "Edit B"}[n], Body: []string{"body A", "body B"}[n],
				Visibility: VisibilityPublic, ExpectedRevision: 1,
			})
			results <- result{p, err}
		}(n, svc)
	}
	close(start)
	a, b = <-results, <-results
	if !((a.err == nil && errors.Is(b.err, ErrConflict)) || (b.err == nil && errors.Is(a.err, ErrConflict))) {
		t.Fatalf("expected one revision conflict: %+v %+v", a, b)
	}
	current, err := first.Store.Get(ctx, id)
	if err != nil || current.Revision != 2 {
		t.Fatal("incorrect committed revision", current, err)
	}
	rows, err := first.Store.ListRevisions(ctx, id)
	if err != nil || len(rows) != 2 || rows[0].ID != current.CurrentRevisionID {
		t.Fatal("dangling or lost revision", rows, err)
	}
	if _, _, err := first.Publish(ctx, "writer.420", id); err != nil {
		t.Fatal(err)
	}
	if _, _, err := second.Moderate(ctx, "moderator.420", id, "HIDE", "review"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := first.Moderate(ctx, "moderator.420", id, "RESTORE", "resolved"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := second.Tombstone(ctx, "writer.420", id, "withdraw"); err != nil {
		t.Fatal(err)
	}
	key := bytes.Repeat([]byte{7}, 32)
	blob, err := BackupPublications(ctx, path, key)
	if err != nil {
		t.Fatal(err)
	}
	restoredPath, err := RestorePublications(blob, key, filepath.Join(t.TempDir(), "restored"))
	if err != nil {
		t.Fatal(err)
	}
	restored := rr5Service(t, restoredPath, provider, rr5Rights{})
	p, err := restored.Store.Get(ctx, id)
	if err != nil || p.Status != StatusTombstoned || p.Revision != 2 || p.RightsProvenance == nil {
		t.Fatal("restored lifecycle mismatch", p, err)
	}
	history, err := restored.ListModerationHistory(ctx, "writer.420", id)
	if err != nil || len(history) != 3 || history[0].Action != "TOMBSTONE" {
		t.Fatal("restored audit history mismatch", history, err)
	}
	replay, err := restored.CreateDraft(ctx, "writer.420", req)
	if err != nil || replay.ID != id || replay.Status != StatusTombstoned {
		t.Fatal("restored idempotency mismatch", replay, err)
	}
	if _, _, err := restored.GetPublic(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Fatal("restored tombstone disclosed", err)
	}
	if err := restored.Store.(*DurableStore).Check(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestRRR04LegacyMigrationAndFailClosed(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "state.json")
	provider := newRR5StorageProvider()
	svc := rr5Service(t, path, provider, rr5Rights{})
	req := CreateDraftRequest{IdempotencyKey: "legacy", Title: "Legacy", Body: "legacy body", Visibility: VisibilityPublic}
	draft, err := svc.CreateDraft(ctx, "writer.420", req)
	if err != nil {
		t.Fatal(err)
	}
	pub, _, err := svc.Publish(ctx, "writer.420", draft.ID)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var d durableStoreData
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatal(err)
	}
	d.SchemaVersion = 1
	rows := d.Revisions[pub.ID]
	rows[0].RightsClaim, rows[0].RightsProvenance = "", nil
	staged := rows[0]
	staged.Number, staged.ID, staged.Title = 2, "rev_"+pub.ID+"_000002", "Uncommitted"
	d.Revisions[pub.ID] = append(rows, staged)
	raw, err = json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	store, err := OpenDurableStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.view(ctx, func(state durableStoreData) error {
		if state.SchemaVersion != 2 || len(state.Revisions[pub.ID]) != 1 || len(state.InterruptedRevisions[pub.ID]) != 1 ||
			state.Revisions[pub.ID][0].RightsClaim != pub.RightsClaim || state.InterruptedRevisions[pub.ID][0].Title != "Uncommitted" {
			t.Fatal("migration lost committed or interrupted state")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	migrated, _ := os.ReadFile(path)
	if _, err := OpenDurableStore(path); err != nil {
		t.Fatal(err)
	}
	again, _ := os.ReadFile(path)
	if !bytes.Equal(migrated, again) {
		t.Fatal("migration not idempotent")
	}
	d.Publications[pub.ID] = func() Publication { p := pub; p.Status = StatusHidden; return p }()
	bad, _ := json.Marshal(d)
	if err := os.WriteFile(path, bad, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenDurableStore(path); !errors.Is(err, ErrDurableStoreCorrupt) {
		t.Fatal("legacy missing moderation event accepted", err)
	}
	retained, _ := os.ReadFile(path)
	if !bytes.Equal(bad, retained) {
		t.Fatal("failed migration changed source")
	}
}

func TestRRR04ProcessTerminationAndLockRecovery(t *testing.T) {
	// A real subprocess exits while holding the same interprocess lock and
	// before the authoritative rename. The next process sees the old snapshot.
	if path := os.Getenv("RRR04_CHILD_STATE"); path != "" {
		s, err := OpenDurableStore(path)
		if err != nil {
			os.Exit(70)
		}
		if os.Getenv("RRR04_CHILD_STAGE") == "after" {
			if _, err := s.BindIdempotency(context.Background(), "writer.420", "committed", "fp"); err != nil {
				os.Exit(71)
			}
			os.Exit(0)
		}
		_ = s.update(context.Background(), func(d *durableStoreData) error {
			d.Idempotency[durableIdemKey("writer.420", "interrupted")] = durableIdempotencyRecord{ID: stableID("writer.420", "interrupted"), Fingerprint: "fp"}
			f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".reefer-review-store-*")
			if err != nil {
				os.Exit(72)
			}
			if _, err := f.WriteString("{partial"); err != nil || f.Sync() != nil {
				os.Exit(73)
			}
			os.Exit(0)
			return nil
		})
		os.Exit(74)
	}
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "state.json")
	store, err := OpenDurableStore(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, stage := range []string{"before", "after"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestRRR04ProcessTerminationAndLockRecovery$")
		cmd.Env = append(os.Environ(), "RRR04_CHILD_STATE="+path, "RRR04_CHILD_STAGE="+stage)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("child %s: %v %s", stage, err, output)
		}
		store, err = OpenDurableStore(path)
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := store.view(ctx, func(d durableStoreData) error {
		if _, ok := d.Idempotency[durableIdemKey("writer.420", "interrupted")]; ok {
			t.Fatal("interrupted transaction became authoritative")
		}
		if _, ok := d.Idempotency[durableIdemKey("writer.420", "committed")]; !ok {
			t.Fatal("completed transaction lost")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	matches, err := filepath.Glob(filepath.Join(filepath.Dir(path), "."+filepath.Base(path)+".reefer-review-store-*"))
	if err != nil || len(matches) != 0 {
		t.Fatal("stale temp not removed", matches, err)
	}
	other, err := OpenDurableStore(path)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	wg.Add(1)
	held, release := make(chan struct{}), make(chan struct{})
	go func() {
		defer wg.Done()
		_ = store.withLock(ctx, true, func() error { close(held); <-release; return nil })
	}()
	<-held
	timeout, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	err = other.Check(timeout)
	cancel()
	close(release)
	wg.Wait()
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("lock wait ignored cancellation", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := other.BindIdempotency(ctx, "writer.420", "new", "fp"); !errors.Is(err, ErrDurableStoreCorrupt) {
		t.Fatal("missing live state silently recreated", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("missing state recreated", err)
	}
}

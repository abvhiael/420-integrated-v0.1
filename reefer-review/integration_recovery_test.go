package reeferreview

import (
	"context"
	"path/filepath"
	"testing"
)

// Same-revision hide/restore must not reuse a completion generation.
func TestRRR10SearchIntentGenerationAndCurrentState(t *testing.T) {
	ctx := context.Background()
	svc := rr5Service(t, filepath.Join(t.TempDir(), "publication.json"), newRR5StorageProvider(), rr5Rights{})
	store := svc.Store.(*DurableStore)
	out, e := OpenIntegrationOutbox(filepath.Join(t.TempDir(), "outbox.json"))
	if e != nil {
		t.Fatal(e)
	}
	search := &rr6ToggleSearch{fail: true}
	svc.Search = QueuedSearch{Outbox: out, Delegate: search}
	p, e := svc.CreateDraft(ctx, "writer.420", CreateDraftRequest{IdempotencyKey: "rr10", Title: "Article", Body: "body", Visibility: VisibilityPublic})
	if e != nil {
		t.Fatal(e)
	}
	p, _, e = svc.Publish(ctx, "writer.420", p.ID)
	if e != nil {
		t.Fatal(e)
	}
	first, e := store.integrationState(ctx, p.ID)
	if e != nil || first.search == 0 {
		t.Fatal("missing atomic projection intent", e)
	}
	if _, _, e = svc.Moderate(ctx, "moderator.420", p.ID, "HIDE", "withdraw"); e != nil {
		t.Fatal(e)
	}
	hidden, e := store.integrationState(ctx, p.ID)
	if e != nil || hidden.search <= first.search || hidden.public() {
		t.Fatal("withdrawal generation", e)
	}
	if _, _, e = svc.Moderate(ctx, "moderator.420", p.ID, "RESTORE", "restore"); e != nil {
		t.Fatal(e)
	}
	current, e := store.integrationState(ctx, p.ID)
	if e != nil || current.search <= hidden.search || current.publication.Revision != p.Revision || !current.public() {
		t.Fatal("restored generation", e)
	}
	if e = store.CompleteSearch(ctx, p.ID, first.search); e != nil {
		t.Fatal(e)
	}
	after, e := store.integrationState(ctx, p.ID)
	if e != nil || after.search != current.search {
		t.Fatal("obsolete acknowledgement removed latest intent", e)
	}
	reopened, e := OpenDurableStore(store.Path())
	if e != nil {
		t.Fatal(e)
	}
	search.fail = false
	beforeU, beforeD := search.upserts, search.deletes
	worker := IntegrationReconciler{Store: reopened, VerifyRights: func(context.Context, Publication) error { return nil }, Outbox: out, Search: search, Notifications: NoopNotifications{}, Mail: NoopMail{}}
	report, e := worker.ReconcileOnce(ctx)
	if e != nil || report.Attempted != 1 || report.Completed != 1 || search.upserts != beforeU+1 || search.deletes != beforeD {
		t.Fatalf("current-state collapse: %+v %v", report, e)
	}
	after, e = reopened.integrationState(ctx, p.ID)
	if e != nil || after.search != 0 {
		t.Fatal("search intent not cleared", e)
	}
	q, e := out.Pending(ctx)
	if e != nil || len(q) != 0 {
		t.Fatal("obsolete queued transitions retained", q, e)
	}
	report, e = worker.ReconcileOnce(ctx)
	if e != nil || report.Attempted != 0 {
		t.Fatal("completed work replayed", report, e)
	}
	// Lose the separate transport queue during an outage. The durable
	// publication intent alone still schedules the latest withdrawal.
	search.fail = true
	if _, _, e = svc.Tombstone(ctx, "writer.420", p.ID, "withdraw"); e != nil {
		t.Fatal(e)
	}
	q, e = out.Pending(ctx)
	if e != nil || len(q) != 1 {
		t.Fatal("expected delete queue", q, e)
	}
	if e = out.Complete(ctx, q[0].ID); e != nil {
		t.Fatal(e)
	}
	search.fail = false
	beforeD = search.deletes
	report, e = worker.ReconcileOnce(ctx)
	if e != nil || report.Attempted != 1 || search.deletes != beforeD+1 {
		t.Fatal("atomic withdrawal recovery failed", report, e)
	}
	after, e = reopened.integrationState(ctx, p.ID)
	if e != nil || after.search != 0 || after.publication.Status != StatusTombstoned {
		t.Fatal("downstream modified authority", after, e)
	}
}

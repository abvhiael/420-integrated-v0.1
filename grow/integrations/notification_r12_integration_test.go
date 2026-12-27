//go:build grow_notification_integration

package integrations

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	_ "github.com/lib/pq"

	"github.com/420integrated/420-integrated/grow/storage"
	"github.com/420integrated/420-integrated/notifications/grownotice"
)

const r12Tenant = "aaaaaaaa-1111-4111-8111-111111111111"
const r12Other = "bbbbbbbb-2222-4222-8222-222222222222"
const r12Facility = "aaaaaaaa-3333-4333-8333-333333333333"
const r12Zone = "aaaaaaaa-4444-4444-8444-444444444444"
const r12Device = "aaaaaaaa-0000-4000-8000-000000000912"

func r12DB(t *testing.T, name string) *sql.DB {
	t.Helper()
	dsn := os.Getenv(name)
	if dsn == "" {
		t.Fatal(name + " required")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err = db.Ping(); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestR12DurableNotificationDelivery(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	admin := r12DB(t, "GROW_R12_ADMIN_DSN")
	runtime := r12DB(t, "GROW_R12_RUNTIME_DSN")
	worker := r12DB(t, "GROW_R12_WORKER_DSN")
	store := SQLStore{DB: worker}
	if err := storage.VerifyRuntime(ctx, runtime); err != nil {
		t.Fatal(err)
	}
	if err := store.VerifyWorker(ctx, r12Tenant, "worker"); err != nil {
		t.Fatal(err)
	}
	if store.VerifyWorker(ctx, r12Other, "worker") == nil || (SQLStore{DB: runtime}).VerifyWorker(ctx, r12Tenant, "worker") == nil {
		t.Fatal("worker role/tenant boundary failed")
	}
	if _, err := worker.ExecContext(ctx, "SELECT * FROM grow_private.integration_outbox"); err == nil {
		t.Fatal("worker direct read admitted")
	}
	if _, err := runtime.ExecContext(ctx, "SELECT * FROM grow_private.notification_claim()"); err == nil {
		t.Fatal("dashboard worker function admitted")
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := admin.ExecContext(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO grow_private.equipment(tenant_id,facility_id,zone_id,device_id,device_type,safe_minimum,safe_maximum)
VALUES($1,$2,$3,$4,'sensor',0,100)`, r12Tenant, r12Facility, r12Zone, r12Device)
	id := func(n int) string { return fmt.Sprintf("aaaaaaaa-0000-4000-8000-%012d", n) }
	n := 1200
	mutate := func(op, target, kind string, request string) error {
		return (SQLStore{DB: runtime}).tx(ctx, r12Tenant, func(tx *sql.Tx) error {
			var ok bool
			err := tx.QueryRowContext(ctx, `SELECT grow_private.dashboard_local_workflow($1,'operator',$2::uuid,$3::uuid,$4::uuid,NULLIF($5,'')::uuid,NULL,$6)`,
				op, request, r12Facility, r12Zone, target, kind).Scan(&ok)
			if err != nil {
				return err
			}
			if !ok {
				return ErrDenied
			}
			return nil
		})
	}
	preference := func(enabled bool) {
		t.Helper()
		n++
		op := "notifications.opt_out"
		if enabled {
			op = "notifications.opt_in"
		}
		if err := mutate(op, "", "", id(n)); err != nil {
			t.Fatal(err)
		}
	}
	queue := func() string {
		t.Helper()
		n++
		e := id(n)
		if err := mutate("notifications.queue", r12Device, "EQUIPMENT_ALERT", e); err != nil {
			t.Fatal(err)
		}
		return e
	}
	if err := mutate("notifications.queue", r12Device, "EQUIPMENT_ALERT", id(1199)); err == nil {
		t.Fatal("queue without consent")
	}
	preference(true)
	type row struct {
		state, receipt, proof, signature string
		attempts                         int
		completed                        bool
	}
	read := func(e string) row {
		t.Helper()
		var r row
		if err := admin.QueryRowContext(ctx, `SELECT state,receipt_status,receipt_proof,receipt_signature,attempts,completed_at IS NOT NULL FROM grow_private.integration_outbox WHERE event_id=$1`, e).
			Scan(&r.state, &r.receipt, &r.proof, &r.signature, &r.attempts, &r.completed); err != nil {
			t.Fatal(err)
		}
		return r
	}
	check := func(e, state, receipt string, attempts int) row {
		t.Helper()
		r := read(e)
		if r.state != state || r.receipt != receipt || r.attempts != attempts {
			t.Fatalf("unexpected state %s/%s/%d wanted %s/%s/%d", r.state, r.receipt, r.attempts, state, receipt, attempts)
		}
		return r
	}
	claim := func(e string) Delivery {
		t.Helper()
		d, err := store.Claim(ctx, r12Tenant, "worker")
		if err != nil || d.EventID != e || d.ClaimToken == "" {
			t.Fatalf("claim %s: %+v %v", e, d, err)
		}
		return d
	}
	expire := func(e string) {
		exec("UPDATE grow_private.integration_outbox SET lease_until=clock_timestamp()-interval '1 second' WHERE event_id=$1", e)
	}
	due := func(e string) {
		exec("UPDATE grow_private.integration_outbox SET next_attempt_at=clock_timestamp()-interval '1 second' WHERE event_id=$1", e)
	}
	var mu sync.Mutex
	providerKey := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{5}, 32))
	ownerSeed := bytes.Repeat([]byte{6}, 32)
	ownerKey := ed25519.NewKeyFromSeed(ownerSeed)
	status := "pending"
	approved := true
	available := true
	records := map[string]grownotice.ProviderReceipt{}
	sends := map[string]int{}
	mux := http.NewServeMux()
	srv := httptest.NewTLSServer(mux)
	defer srv.Close()
	mux.HandleFunc("/authority", func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var q grownotice.Request
		if r.Header.Get("Authorization") != "Bearer "+strings.Repeat("a", 32) || json.Unmarshal(raw, &q) != nil ||
			q.Event.Tenant != r12Tenant || q.Event.Facility != r12Facility || q.Event.Zone != r12Zone || q.Event.SourceID != r12Device || q.Event.Subject != "operator" {
			w.WriteHeader(403)
			return
		}
		mu.Lock()
		ok := approved
		mu.Unlock()
		p := grownotice.Approval{Binding: grownotice.Hash(raw), Approved: ok}
		if ok {
			p.Destination = "approved-private-destination"
		}
		b, _ := json.Marshal(p)
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	})
	mux.HandleFunc("/provider", func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var q grownotice.ProviderRequest
		if r.Header.Get("Authorization") != "Bearer "+strings.Repeat("p", 32) || json.Unmarshal(raw, &q) != nil ||
			q.Destination != "approved-private-destination" || q.Template != "private_update" || r.Header.Get("Idempotency-Key") != q.Key {
			w.WriteHeader(403)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if !available {
			w.WriteHeader(503)
			return
		}
		p, exists := records[q.Key]
		if !exists {
			sends[q.Key]++
			p = grownotice.ProviderReceipt{Key: q.Key, Binding: grownotice.Hash(raw), ID: "external-" + q.Key, Status: status}
		} else if p.Status == "pending" {
			p.Status = status
		}
		records[q.Key] = p
		b, _ := json.Marshal(p)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Delivery-Signature", base64.RawURLEncoding.EncodeToString(ed25519.Sign(providerKey, b)))
		w.Write(b)
	})
	cfg := grownotice.Config{Credential: strings.Repeat("g", 32), AuthorityURL: srv.URL + "/authority", AuthorityCredential: strings.Repeat("a", 32),
		ProviderURL: srv.URL + "/provider", ProviderCredential: strings.Repeat("p", 32), SigningSeed: ownerSeed, ProviderReceiptKey: providerKey.Public().(ed25519.PublicKey)}
	h, err := grownotice.NewHandler(cfg, srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	mux.Handle(grownotice.Route, h)
	client, err := grownotice.NewClient(srv.URL+grownotice.Route, cfg.Credential, ownerKey.Public().(ed25519.PublicKey), srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	adapter := NotificationAdapter{Client: client}
	svc := Service{Store: store, Worker: store, Notifier: adapter}
	dispatch := func(want error) {
		t.Helper()
		if err := svc.Dispatch(ctx, r12Tenant, "worker", time.Unix(1, 0)); !errors.Is(err, want) {
			t.Fatalf("dispatch expected %v got %v", want, err)
		}
	}
	setStatus := func(s string) {
		mu.Lock()
		status = s
		mu.Unlock()
	}
	e := queue()
	if err := mutate("notifications.queue", r12Device, "EQUIPMENT_ALERT", e); err == nil {
		t.Fatal("duplicate event replay admitted")
	}
	if err := mutate("notifications.queue", id(999), "EQUIPMENT_ALERT", id(1198)); err == nil {
		t.Fatal("invalid event source admitted")
	}
	t.Run("concurrent claim and expired fencing", func(t *testing.T) {
		type result struct {
			d   Delivery
			err error
		}
		ch := make(chan result, 2)
		for i := 0; i < 2; i++ {
			go func() {
				d, err := store.Claim(ctx, r12Tenant, "same-worker")
				ch <- result{d, err}
			}()
		}
		first, second := <-ch, <-ch
		if first.err != nil {
			first, second = second, first
		}
		if first.err != nil || first.d.EventID != e || !errors.Is(second.err, ErrIdle) {
			t.Fatalf("duplicate claim: %+v %+v", first, second)
		}
		if d := time.Until(first.d.LeaseUntil); d < 4*time.Minute || d > 6*time.Minute {
			t.Fatal("lease did not use current database time")
		}
		expire(e)
		next := claim(e)
		if next.ClaimToken == first.d.ClaimToken {
			t.Fatal("reused fencing token")
		}
		called := false
		err := store.Deliver(ctx, first.d, func(context.Context) (Receipt, error) {
			called = true
			return Receipt{}, nil
		})
		if !errors.Is(err, ErrDenied) || called {
			t.Fatalf("stale claim sent: %v", err)
		}
		err = store.Deliver(ctx, next, func(c context.Context) (Receipt, error) { return adapter.Send(c, next) })
		if !errors.Is(err, ErrRetry) {
			t.Fatal(err)
		}
		check(e, "QUEUED", "pending", 2)
		var delay float64
		if err := admin.QueryRowContext(ctx, "SELECT extract(epoch FROM next_attempt_at-clock_timestamp()) FROM grow_private.integration_outbox WHERE event_id=$1", e).Scan(&delay); err != nil || delay < 230 || delay > 245 {
			t.Fatalf("retry timing %f %v", delay, err)
		}
		dispatch(ErrIdle)
		setStatus("delivered")
		due(e)
		dispatch(nil)
		r := check(e, "DELIVERED", "delivered", 3)
		proof, pe := base64.RawURLEncoding.DecodeString(r.proof)
		signature, se := base64.RawURLEncoding.DecodeString(r.signature)
		if pe != nil || se != nil || !ed25519.Verify(ownerKey.Public().(ed25519.PublicKey), proof, signature) || !r.completed {
			t.Fatal("verified delivery receipt not durable")
		}
		mu.Lock()
		count := sends[grownotice.Key(grownotice.Event{Tenant: r12Tenant, EventID: e})]
		mu.Unlock()
		if count != 1 {
			t.Fatalf("duplicate external sends: %d", count)
		}
	})
	t.Run("completion must be current and in same transaction", func(t *testing.T) {
		e := queue()
		d := claim(e)
		err := store.tx(ctx, r12Tenant, func(tx *sql.Tx) error {
			var ok bool
			err := tx.QueryRowContext(ctx, "SELECT grow_private.notification_complete($1::uuid,$2,'delivered','fake','fake','fake')", e, d.ClaimToken).Scan(&ok)
			if ok {
				t.Fatal("completion without begin accepted")
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		exec("UPDATE grow_private.integration_outbox SET lease_until=clock_timestamp()+interval '1 second' WHERE event_id=$1", e)
		err = store.Deliver(ctx, d, func(c context.Context) (Receipt, error) {
			time.Sleep(1200 * time.Millisecond)
			return adapter.Send(c, d)
		})
		if !errors.Is(err, ErrConflict) {
			t.Fatalf("expired completion accepted: %v", err)
		}
		check(e, "IN_FLIGHT", "", 1)
		dispatch(nil)
		check(e, "DELIVERED", "delivered", 2)
	})
	t.Run("crash after external delivery and restart", func(t *testing.T) {
		e := queue()
		d := claim(e)
		func() {
			defer func() {
				if recover() != "simulated-worker-crash" {
					t.Fatal("crash fixture did not reach provider")
				}
			}()
			_ = store.Deliver(ctx, d, func(c context.Context) (Receipt, error) {
				r, err := adapter.Send(c, d)
				if err != nil || r.Status != "delivered" {
					t.Fatalf("crash fixture provider %v", err)
				}
				panic("simulated-worker-crash")
			})
		}()
		check(e, "IN_FLIGHT", "", 1)
		expire(e)
		restarted := r12DB(t, "GROW_R12_WORKER_DSN")
		fresh := SQLStore{DB: restarted}
		newSvc := Service{Store: fresh, Worker: fresh, Notifier: adapter}
		if err := newSvc.Dispatch(ctx, r12Tenant, "worker-restarted", time.Time{}); err != nil {
			t.Fatal(err)
		}
		check(e, "DELIVERED", "delivered", 2)
		mu.Lock()
		count := sends[grownotice.Key(grownotice.Event{Tenant: r12Tenant, EventID: e})]
		mu.Unlock()
		if count != 1 {
			t.Fatalf("duplicate on worker crash: %d", count)
		}
	})
	t.Run("revocation and independent consent", func(t *testing.T) {
		e := queue()
		d := claim(e)
		preference(false)
		called := false
		err := store.Deliver(ctx, d, func(context.Context) (Receipt, error) {
			called = true
			return Receipt{}, nil
		})
		if !errors.Is(err, ErrDenied) || called {
			t.Fatal("revoked local lease dispatched")
		}
		check(e, "REVOKED", "", 1)
		preference(true)
		e = queue()
		mu.Lock()
		approved = false
		mu.Unlock()
		dispatch(ErrDenied)
		check(e, "REVOKED", "suppressed", 1)
		mu.Lock()
		approved = true
		mu.Unlock()
	})
	t.Run("terminal provider failure and bounded retries", func(t *testing.T) {
		e := queue()
		setStatus("permanent_failure")
		dispatch(ErrRetry)
		r := check(e, "DEAD", "permanent_failure", 1)
		if !r.completed {
			t.Fatal("terminal failure timestamp missing")
		}
		e = queue()
		mu.Lock()
		available = false
		mu.Unlock()
		for i := 1; i <= 4; i++ {
			dispatch(ErrRetry)
			want := "QUEUED"
			if i == 4 {
				want = "DEAD"
			}
			check(e, want, "", i)
			due(e)
		}
		dispatch(ErrIdle)
		mu.Lock()
		available = true
		mu.Unlock()
		e = queue()
		for i := 1; i <= 4; i++ {
			claim(e)
			expire(e)
		}
		dispatch(ErrIdle)
		r = check(e, "DEAD", "", 4)
		if !r.completed {
			t.Fatal("expired last lease cleanup rolled back")
		}
	})
}

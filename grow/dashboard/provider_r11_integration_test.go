//go:build grow_integration

package dashboard

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/420integrated/420-integrated/grow/assistance"
	"github.com/420integrated/420-integrated/grow/security"
	"github.com/420integrated/420-integrated/grow/storage"
)

func TestR11PrivateProviderDeferralConsentAndReview(t *testing.T) {
	ctx := context.Background()
	db := integrationDB(t)
	if err := storage.VerifyRuntime(ctx, db); err != nil {
		t.Fatal(err)
	}
	admin, err := sql.Open("postgres", os.Getenv("GROW_MIGRATION_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	owner, mux := makeSession(t, db, "ci-owner", tenantA)
	tech, _ := makeSession(t, db, "ci-zone", tenantA)
	reviewer, _ := makeSession(t, db, "ci-reviewer", tenantA)
	other, _ := makeSession(t, db, "ci-other", tenantB)
	for _, cookie := range []*http.Cookie{owner, tech, reviewer, other} {
		w := api(t, mux, cookie, "GET", "/v1/private/session", nil, false)
		var session struct {
			ExternalFeatures assistance.ExternalFeaturePolicy `json:"externalFeatures"`
			Actions          []string                         `json:"actions"`
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &session) != nil || session.ExternalFeatures != assistance.ExternalFeatures() {
			t.Fatalf("external capability not explicitly deferred: %d %s", w.Code, w.Body.String())
		}
		for _, a := range session.Actions {
			if strings.HasPrefix(a, "advice.") && a != "advice.consent" && a != "advice.withdraw" && a != "advice.submit" && a != "advice.review" {
				t.Fatal("unapproved action advertised", a)
			}
		}
	}
	anon := api(t, mux, &http.Cookie{Name: CookieName, Value: "invalid"}, "GET", "/v1/private/session", nil, false)
	if anon.Code != 401 || strings.Contains(anon.Body.String(), assistance.Deferred) {
		t.Fatal("private capability response unauthenticated")
	}
	counts := func() string {
		t.Helper()
		var out string
		if err := admin.QueryRow(`SELECT concat_ws(':',(SELECT count(*) FROM grow_private.plants),(SELECT count(*) FROM grow_private.plant_events),(SELECT count(*) FROM grow_private.observations),(SELECT count(*) FROM grow_private.cultivation_events),(SELECT count(*) FROM grow_private.equipment),(SELECT count(*) FROM grow_private.inventory_ledger_v2),(SELECT count(*) FROM grow_private.integration_outbox))`).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	before := counts()
	post := func(cookie *http.Cookie, input map[string]any, want int) {
		t.Helper()
		if input["requestId"] == nil {
			input["requestId"] = requestID(t)
		}
		w := api(t, mux, cookie, "POST", "/v1/private/action/advice", input, true)
		if w.Code != want {
			t.Fatalf("advice %v: %d want %d %s", input, w.Code, want, w.Body.String())
		}
	}
	const plant = "aaaaaaaa-6666-4666-8666-666666666668"
	consent, job := requestID(t), requestID(t)
	post(tech, map[string]any{"operation": "consent", "requestId": consent, "facilityId": facilityA, "zoneId": zoneA}, 204)
	submit := map[string]any{"operation": "submit", "requestId": job, "facilityId": facilityA, "zoneId": zoneA, "kind": "PLANT", "sourceId": plant, "parentId": consent}
	post(tech, submit, 204)
	post(tech, submit, 403)
	for _, op := range []string{"generate", "record", "execute", "dispatch", "settle", "upload", "publish", "retrieve"} {
		post(owner, map[string]any{"operation": op}, 403)
	}
	for _, key := range []string{"photo", "image", "exif", "metadata", "storageKey", "providerToken", "computeJobId", "prompt"} {
		post(tech, map[string]any{"operation": "submit", key: "private-data"}, 400)
	}
	for _, path := range []string{"/v1/private/ai/generate", "/v1/private/compute/jobs", "/v1/private/media/upload", "/v1/private/storage/object", "/v1/private/advice/provider-result"} {
		w := api(t, mux, owner, "GET", path, nil, false)
		if w.Code != 404 {
			t.Fatalf("unqualified external endpoint mounted: %s %d", path, w.Code)
		}
	}
	store := assistance.SQLStore{DB: db}
	item, err := store.Resolve(ctx, tenantA, facilityA, zoneA, job)
	if err != nil || item.RequestedBy != "ci-zone" || item.Input.ConsentID != consent || item.Input.SourceID != plant || item.Observation.State != "HARVESTED" {
		t.Fatalf("scoped request provenance: %+v %v", item, err)
	}
	if _, err := store.Resolve(ctx, tenantB, facilityA, zoneA, job); err == nil {
		t.Fatal("cross-tenant job resolved")
	}
	scope := assistance.Scope{TenantID: tenantA, Principal: security.Principal{Authenticated: true, SubjectID: "ci-zone"}, Grant: security.Grant{TenantID: tenantA, SubjectID: "ci-zone", Role: security.Technician, State: security.Active, FacilityID: facilityA, ZoneID: zoneA}}
	if _, err := assistance.New(store).Generate(ctx, scope, facilityA, zoneA, job, time.Now()); err == nil {
		t.Fatal("unconfigured provider invoked")
	}
	result := assistance.Recommendation{TenantID: tenantA, FacilityID: facilityA, ZoneID: zoneA, JobID: job, ID: requestID(t), Provider: "fixture-only", Model: "fixture-v1", Text: "Manual inspection", Explanation: "Synthetic test record", Limitations: "No live provider or actuation", Confidence: "LOW", CreatedAt: time.Now().UTC()}
	if err := store.SaveRecommendation(ctx, result); err == nil {
		t.Fatal("production runtime admitted a forged provider result")
	}
	view := api(t, mux, tech, "GET", "/v1/private/dashboard/advice?pageSize=50&search="+job, nil, false)
	if view.Code != 200 || !strings.Contains(view.Body.String(), "provider dispatch disabled") || !strings.Contains(view.Body.String(), consent) || !strings.Contains(view.Body.String(), plant) {
		t.Fatalf("local-only queue provenance: %d %s", view.Code, view.Body.String())
	}
	for _, cookie := range []*http.Cookie{owner, reviewer, other} {
		w := api(t, mux, cookie, "GET", "/v1/private/dashboard/advice?pageSize=50&search="+job, nil, false)
		if w.Code != 200 || strings.Contains(w.Body.String(), job) {
			t.Fatal("another actor's consent/request leaked")
		}
	}
	post(owner, map[string]any{"operation": "withdraw", "facilityId": facilityA, "zoneId": zoneA, "sourceId": consent}, 403)
	post(tech, map[string]any{"operation": "withdraw", "facilityId": facilityA, "zoneId": zoneA, "sourceId": consent}, 204)
	if _, err := store.Resolve(ctx, tenantA, facilityA, zoneA, job); err == nil {
		t.Fatal("withdrawn consent resolved private data")
	}
	// This elevated connection is deliberately a fixture-only writer. It tests
	// real persistence semantics and is never granted to the production server.
	if err := (assistance.SQLStore{DB: admin}).SaveRecommendation(ctx, result); err == nil {
		t.Fatal("late result after withdrawal admitted")
	}
	const historical = "aaaaaaaa-0000-4000-8000-000000000324"
	const historicalJob = "aaaaaaaa-0000-4000-8000-000000000323"
	w := api(t, mux, reviewer, "GET", "/v1/private/dashboard/advice?pageSize=50&recommendationId="+historical, nil, false)
	if w.Code != 200 || !strings.Contains(w.Body.String(), historicalJob) || !strings.Contains(w.Body.String(), "not a live verification") {
		t.Fatal("historical recommendation provenance missing")
	}
	post(reviewer, map[string]any{"operation": "review", "facilityId": facilityA, "zoneId": zoneA, "sourceId": historical, "state": "ACCEPTED_FOR_REVIEW", "reason": "not a write role"}, 403)
	post(other, map[string]any{"operation": "review", "facilityId": facilityA, "zoneId": zoneA, "sourceId": historical, "state": "ACCEPTED_FOR_REVIEW", "reason": "not the tenant"}, 403)
	post(tech, map[string]any{"operation": "review", "facilityId": facilityA, "zoneId": zoneA, "sourceId": historical, "state": "EXECUTE_EQUIPMENT", "reason": "unsafe"}, 403)
	post(tech, map[string]any{"operation": "review", "facilityId": facilityA, "zoneId": zoneA, "sourceId": historical, "state": "ACCEPTED_FOR_REVIEW", "reason": "Human inspection required"}, 204)
	post(tech, map[string]any{"operation": "review", "facilityId": facilityA, "zoneId": zoneA, "sourceId": historical, "state": "REJECTED", "reason": "replay"}, 403)
	var actor, decision string
	if err := admin.QueryRow("SELECT actor_subject,decision FROM grow_private.ai_reviews WHERE tenant_id=$1 AND recommendation_id=$2", tenantA, historical).Scan(&actor, &decision); err != nil || actor != "ci-zone" || decision != "ACCEPTED_FOR_REVIEW" {
		t.Fatal("human review provenance not immutable", err)
	}
	if before != counts() {
		t.Fatal("AI workflow altered an operational record")
	}
	t.Log("PASS: real private HTTP consent, source provenance, deferred features, result denial, immutable human review and zero operational mutation")
}

func TestR11RealResultAdmissionSerializesConsentWithdrawal(t *testing.T) {
	db := integrationDB(t)
	admin, err := sql.Open("postgres", os.Getenv("GROW_MIGRATION_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cookie, mux := makeSession(t, db, "ci-owner", tenantA)
	consent, job := requestID(t), requestID(t)
	for _, body := range []map[string]any{
		{"operation": "consent", "requestId": consent, "facilityId": facilityA, "zoneId": zoneA},
		{"operation": "submit", "requestId": job, "facilityId": facilityA, "zoneId": zoneA, "kind": "PLANT", "sourceId": "aaaaaaaa-6666-4666-8666-666666666668", "parentId": consent},
	} {
		if w := api(t, mux, cookie, "POST", "/v1/private/action/advice", body, true); w.Code != 204 {
			t.Fatal("fixture setup", w.Code, w.Body.String())
		}
	}
	r := assistance.Recommendation{TenantID: tenantA, FacilityID: facilityA, ZoneID: zoneA, JobID: job, ID: requestID(t), Provider: "fixture-only", Model: "fixture", Text: "Test only", Explanation: "Synthetic", Limitations: "No provider", Confidence: "LOW", CreatedAt: time.Now().UTC()}
	tx, err := admin.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "UPDATE grow_private.ai_consents SET granted=false WHERE tenant_id=$1 AND consent_id=$2", tenantA, consent); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- (assistance.SQLStore{DB: admin}).SaveRecommendation(ctx, r) }()
	select {
	case err := <-done:
		t.Fatalf("result did not serialize behind consent withdrawal: %v", err)
	case <-time.After(150 * time.Millisecond):
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err == nil {
		t.Fatal("result accepted after committed withdrawal")
	}
	var status string
	var n int
	if err := admin.QueryRow("SELECT status,(SELECT count(*) FROM grow_private.ai_recommendations WHERE tenant_id=$1 AND job_id=$2) FROM grow_private.ai_advice_jobs WHERE tenant_id=$1 AND job_id=$2", tenantA, job).Scan(&status, &n); err != nil || status != "REVOKED" || n != 0 {
		t.Fatal("withdrawal/result state not atomic", err, status, n)
	}
	// A fresh separately consented request verifies the successful persistence
	// path using a disposable fixture writer, not a deployed provider.
	consent, job = requestID(t), requestID(t)
	for _, body := range []map[string]any{
		{"operation": "consent", "requestId": consent, "facilityId": facilityA, "zoneId": zoneA},
		{"operation": "submit", "requestId": job, "facilityId": facilityA, "zoneId": zoneA, "kind": "PLANT", "sourceId": "aaaaaaaa-6666-4666-8666-666666666668", "parentId": consent},
	} {
		if w := api(t, mux, cookie, "POST", "/v1/private/action/advice", body, true); w.Code != 204 {
			t.Fatal("fixture setup", w.Code, w.Body.String())
		}
	}
	writer := assistance.SQLStore{DB: admin}
	r.JobID, r.ID, r.CreatedAt = job, requestID(t), time.Now().Add(-time.Hour)
	if err := writer.SaveRecommendation(ctx, r); err == nil {
		t.Fatal("result predating request accepted")
	}
	r.CreatedAt = time.Now().UTC()
	if err := writer.SaveRecommendation(ctx, r); err != nil {
		t.Fatal("test-only result persistence failed", err)
	}
	if err := writer.SaveRecommendation(ctx, r); err == nil {
		t.Fatal("result replay accepted")
	}
	read, err := (assistance.SQLStore{DB: db}).Read(ctx, tenantA, facilityA, zoneA, r.ID)
	if err != nil || read.JobID != job || read.Provider != "fixture-only" || read.Limitations != r.Limitations {
		t.Fatalf("immutable scoped result provenance lost: %+v %v", read, err)
	}
	if err := admin.QueryRow("SELECT status,(SELECT count(*) FROM grow_private.ai_recommendations WHERE tenant_id=$1 AND job_id=$2) FROM grow_private.ai_advice_jobs WHERE tenant_id=$1 AND job_id=$2", tenantA, job).Scan(&status, &n); err != nil || status != "COMPLETED" || n != 1 {
		t.Fatal("result completion not atomic", err, status, n)
	}
	t.Log("PASS: real PostgreSQL result admission serialized behind consent withdrawal; fixture-only successful result and replay qualified")
}

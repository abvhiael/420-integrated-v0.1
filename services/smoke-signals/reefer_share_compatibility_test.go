package smokesignals

import (
	"context"
	"crypto/x509"
	rr "github.com/420integrated/420-integrated/reefer-review"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// Actual existing SmokeSignals source resolver consumes the real
// ReeferReview HTTP projection without a database or another app workflow.
func TestRRR10ReeferConsumerProjectionAndWithdrawal(t *testing.T) {
	ctx := context.Background()
	mem := rr.NewMemory()
	svc := rr.Service{Identity: rr.AllowIdentity{}, Auth: rr.DevAuthorizer{}, Rights: rr.DevRights{}, Blobs: rr.MemoryBlob{M: mem}, Store: mem, Search: rr.NoopSearch{}, Notifications: rr.NoopNotifications{}, Mail: rr.NoopMail{}}
	p, e := svc.CreateDraft(ctx, "writer.420", rr.CreateDraftRequest{IdempotencyKey: "rr10-consumer", Title: "Public article", Summary: "Public summary", Body: "BODY-SECRET", Visibility: rr.VisibilityPublic})
	if e != nil {
		t.Fatal(e)
	}
	source := rr.HTTP{Service: svc}.Handler()
	var down atomic.Bool
	tls := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down.Load() {
			w.WriteHeader(503)
			return
		}
		source.ServeHTTP(w, r)
	}))
	defer tls.Close()
	roots := x509.NewCertPool()
	roots.AddCert(tls.Certificate())
	h := &Handler{}
	if e = h.ConfigureCommunitySourcesWithRoots(map[string]CommunitySource{"reefer-review": {Endpoint: tls.URL + "/v1/ecosystem-shares", Origin: "https://reefer.example"}}, roots); e != nil {
		t.Fatal(e)
	}
	expect := func(want bool, title string) {
		t.Helper()
		v, e := h.communityPreview(ctx, "reefer-review", p.ID)
		if (e == nil) != want {
			t.Fatal("source eligibility", v, e)
		}
		if want && (v.Title != title || v.Link != "https://reefer.example/#article/"+p.ID || strings.Contains(v.Summary, "BODY-SECRET")) {
			t.Fatal("source contract", v)
		}
	}
	expect(false, "")
	if _, _, e = svc.Publish(ctx, "writer.420", p.ID); e != nil {
		t.Fatal(e)
	}
	expect(true, "Public article")
	down.Store(true)
	expect(false, "")
	down.Store(false)
	expect(true, "Public article")
	if _, _, e = svc.Update(ctx, "writer.420", p.ID, rr.UpdatePublicationRequest{Title: "Latest title", Summary: "Public", Body: "BODY-SECRET-2", Visibility: rr.VisibilityPublic, ExpectedRevision: 1}); e != nil {
		t.Fatal(e)
	}
	expect(true, "Latest title")
	if _, _, e = svc.Moderate(ctx, "moderator.420", p.ID, "HIDE", "withdraw"); e != nil {
		t.Fatal(e)
	}
	expect(false, "")
	if _, _, e = svc.Moderate(ctx, "moderator.420", p.ID, "RESTORE", "restore"); e != nil {
		t.Fatal(e)
	}
	expect(true, "Latest title")
	if _, _, e = svc.Update(ctx, "writer.420", p.ID, rr.UpdatePublicationRequest{Title: "Unlisted", Body: "BODY-SECRET", Visibility: rr.VisibilityUnlisted, ExpectedRevision: 2}); e != nil {
		t.Fatal(e)
	}
	expect(false, "")
	if _, _, e = svc.Tombstone(ctx, "writer.420", p.ID, "withdraw"); e != nil {
		t.Fatal(e)
	}
	expect(false, "")
	t.Log("PASS actual SmokeSignals consumer: canonical pointer, edit convergence, outage and visibility withdrawal")
}

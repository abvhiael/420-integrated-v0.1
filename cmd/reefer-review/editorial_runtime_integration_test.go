package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	reefer "github.com/420integrated/420-integrated/reefer-review"
	rrclient "github.com/420integrated/420-integrated/reefer-review/client"
)

const rr12Wallet = "0x1111111111111111111111111111111111111111"

var rr12Author = "0x" + strings.Repeat("1", 64)
var rr12Other = "0x" + strings.Repeat("2", 64)
var rr12Mod = "0x" + strings.Repeat("3", 64)
var rr12Reviewer = "0x" + strings.Repeat("4", 64)
var rr12Publisher = "0x" + strings.Repeat("5", 64)
var rr12Reader = "0x" + strings.Repeat("6", 64)

func rr12WalletFor(profile string) string { return "0x" + strings.Repeat(profile[2:3], 40) }
func rr12Opaque() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// Controlled local Identity fixture: prior RR-R03 canonical proof is retained.
// No editorial/API route is mocked, and the real integrated Wallet proxy
// still verifies scope, audience, expiry, origin and session revocation.
func rr12Identity(origin string) http.Handler {
	type pending struct {
		in      reefer.WalletSessionBegin
		expires time.Time
	}
	var mu sync.Mutex
	challenges := map[string]pending{}
	sessions := map[string]reefer.SessionClaims{}
	role := map[string]string{rr12Author: reefer.CapabilityAuthor, rr12Other: reefer.CapabilityAuthor, rr12Mod: reefer.CapabilityModerator, rr12Reviewer: reefer.CapabilityModerator, rr12Publisher: reefer.CapabilityPublisher, rr12Reader: ""}
	makeClaims := func(profile, token string) reefer.SessionClaims {
		caps := map[string]bool{}
		if role[profile] != "" {
			caps[role[profile]] = true
		}
		c := reefer.SessionClaims{SessionID: token, Subject: profile, Wallet: rr12WalletFor(profile), Audience: reefer.ServiceID, ChainID: 420, Network: "local", IdentityActive: true, ExpiresAt: time.Now().UTC().Truncate(time.Millisecond).Add(10 * time.Minute), Capabilities: caps}
		if profile == rr12Reader {
			c.VisibilityGrants = map[reefer.Visibility]bool{reefer.VisibilityFollowers: true, reefer.VisibilityCommunityOnly: true, reefer.VisibilityOrganizationMembers: true}
		}
		return c
	}
	for token, profile := range map[string]string{"author": rr12Author, "other": rr12Other, "moderator": rr12Mod, "reviewer": rr12Reviewer, "publisher": rr12Publisher, "reader": rr12Reader} {
		sessions[token] = makeClaims(profile, token)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		deny := func() {
			w.WriteHeader(401)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "INVALID_SESSION"})
		}
		switch r.URL.Path {
		case "/health":
			_ = json.NewEncoder(w).Encode(providerHealth{ServiceID: "420/service/identity/v1", ChainID: 420, Network: "local", Ready: true, Protocol: reefer.WalletSessionProtocol, Origin: origin})
		case "/verify", "/logout":
			var q reefer.WalletSessionToken
			if json.NewDecoder(r.Body).Decode(&q) != nil || q.Audience != reefer.ServiceID {
				deny()
				return
			}
			c, ok := sessions[q.Token]
			if !ok || c.Revoked || !time.Now().Before(c.ExpiresAt) {
				deny()
				return
			}
			if r.URL.Path == "/logout" {
				c.Revoked = true
				sessions[q.Token] = c
				_ = json.NewEncoder(w).Encode(map[string]bool{"revoked": true})
				return
			}
			_ = json.NewEncoder(w).Encode(c)
		case "/begin":
			var q reefer.WalletSessionBegin
			if json.NewDecoder(r.Body).Decode(&q) != nil || role[q.Profile] == "" || role[q.Profile] != q.Capability || q.Wallet != rr12WalletFor(q.Profile) || q.ChainID != 420 || q.Kind != "eoa" {
				deny()
				return
			}
			id := rr12Opaque()
			expires := time.Now().UTC().Truncate(time.Second).Add(time.Minute)
			challenges[id] = pending{q, expires}
			msg := strings.Join([]string{"ReeferReview application session", "Origin: " + origin, "Audience: " + reefer.ServiceID, "Chain ID: 420", "Network: local", "Wallet: " + q.Wallet, "Identity profile: " + q.Profile, "Kind: eoa", "Capability: " + q.Capability, "Nonce: " + id, fmt.Sprintf("Expires (Unix): %d", expires.Unix()), "Purpose: editorial application access only. No transaction, spending, contract execution or financial authority."}, "\n")
			_ = json.NewEncoder(w).Encode(reefer.WalletSessionChallenge{ID: id, Message: msg, ExpiresAt: expires})
		case "/complete":
			var q reefer.WalletSessionComplete
			if json.NewDecoder(r.Body).Decode(&q) != nil {
				deny()
				return
			}
			p, ok := challenges[q.ChallengeID]
			delete(challenges, q.ChallengeID)
			if !ok || !time.Now().Before(p.expires) || q.Signature != "rr12-local-wallet-fixture" {
				deny()
				return
			}
			token := rr12Opaque()
			c := makeClaims(p.in.Profile, token)
			sessions[token] = c
			_ = json.NewEncoder(w).Encode(reefer.WalletSessionGrant{Token: token, Subject: c.Subject, Wallet: c.Wallet, Capabilities: []string{p.in.Capability}, ExpiresAt: c.ExpiresAt})
		default:
			w.WriteHeader(404)
		}
	})
}

func TestRRR12IntegratedTypedEditorialLifecycle(t *testing.T) {
	ctx := context.Background()
	cfg, transport, _ := rrRuntimeFixtureWithIdentity(t, rr12Identity("https://reefer.example"), rr12Author, rr12Wallet)
	app, e := composeRuntime(ctx, cfg, transport)
	if e != nil {
		t.Fatal(e)
	}
	server := httptest.NewTLSServer(app.handler)
	defer server.Close()
	makeClient := func(token string) rrclient.Client {
		c := rrclient.Client{BaseURL: server.URL, HTTP: server.Client()}
		if token != "" {
			c.Session = rrclient.SessionTokenProviderFunc(func(context.Context) (string, error) { return token, nil })
		}
		return c
	}
	author, other, mod, reviewer, publisher, reader, anonymous := makeClient("author"), makeClient("other"), makeClient("moderator"), makeClient("reviewer"), makeClient("publisher"), makeClient("reader"), makeClient("")
	require := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	status := func(e error, want int) {
		t.Helper()
		var x *rrclient.HTTPError
		if !errors.As(e, &x) || x.Status != want {
			t.Fatalf("want HTTP %d, got %v", want, e)
		}
	}
	create := func(key string, visibility reefer.Visibility) string {
		t.Helper()
		out, e := author.CreateDraft(ctx, reefer.CreateDraftRequest{IdempotencyKey: key, Title: "Editorial " + key, Summary: "summary", Body: "BODY " + key, Visibility: visibility})
		require(e)
		return out["data"].(map[string]any)["id"].(string)
	}
	update := func(id string, revision int, title string, vis reefer.Visibility) error {
		_, e := author.UpdatePublicationAtRevision(ctx, id, reefer.UpdatePublicationRequest{Title: title, Body: "BODY " + title, Visibility: vis, ExpectedRevision: revision})
		return e
	}
	id := create("lifecycle", reefer.VisibilityPublic)
	_, e = anonymous.GetPublication(ctx, id)
	status(e, 404)
	_, e = other.GetPublication(ctx, id)
	status(e, 404)
	_, e = author.GetPublication(ctx, id)
	require(e)
	_, e = mod.UpdatePublicationAtRevision(ctx, id, reefer.UpdatePublicationRequest{Title: "forbidden", Body: "x", Visibility: reefer.VisibilityPublic, ExpectedRevision: 1})
	status(e, 403)
	edits := make(chan error, 2)
	for _, title := range []string{"edit-A", "edit-B"} {
		go func(title string) { edits <- update(id, 1, title, reefer.VisibilityPublic) }(title)
	}
	first, second := <-edits, <-edits
	if first != nil {
		first, second = second, first
	}
	require(first)
	status(second, 409)
	_, e = author.PublishAtRevision(ctx, id, 1)
	status(e, 409)
	pubs := make(chan error, 2)
	for i := 0; i < 2; i++ {
		go func() { _, e := author.PublishAtRevision(ctx, id, 2); pubs <- e }()
	}
	first, second = <-pubs, <-pubs
	if first != nil {
		first, second = second, first
	}
	require(first)
	status(second, 409)
	_, e = anonymous.GetPublication(ctx, id)
	require(e)
	revisions, e := author.Revisions(ctx, id)
	require(e)
	if len(revisions["items"].([]any)) != 2 {
		t.Fatal("revision history")
	}
	require(update(id, 2, "published-edit", reefer.VisibilityPublic))
	revisions, e = author.Revisions(ctx, id)
	require(e)
	rows := revisions["items"].([]any)
	if len(rows) != 3 || rows[0].(map[string]any)["rights_claim"] == rows[1].(map[string]any)["rights_claim"] {
		t.Fatal("published revision did not preserve fresh Rights")
	}
	reportReq := reefer.SubmitModerationCaseRequest{Kind: "REPORT", Reason: "Review requested", ExpectedRevision: 3}
	report, e := other.SubmitModerationCase(ctx, id, reportReq)
	require(e)
	readerReport, e := reader.SubmitModerationCase(ctx, id, reportReq)
	require(e)
	_, e = reviewer.ResolveModerationCase(ctx, readerReport.ID, reefer.ResolveModerationCaseRequest{Decision: "DISMISS", Reason: "Independent duplicate review"})
	require(e)
	replay, e := other.SubmitModerationCase(ctx, id, reportReq)
	require(e)
	if !reflect.DeepEqual(report, replay) {
		t.Fatal("report replay")
	}
	changed := reportReq
	changed.Reason = "changed"
	_, e = other.SubmitModerationCase(ctx, id, changed)
	status(e, 409)
	own, e := author.ListModerationCases(ctx, id, "", 10)
	require(e)
	if len(own.Items) != 0 {
		t.Fatal("report disclosed to author")
	}
	own, e = other.ListModerationCases(ctx, id, "", 10)
	require(e)
	if len(own.Items) != 1 {
		t.Fatal("own report missing")
	}
	_, e = other.ListModerationCases(ctx, "", "", 10)
	status(e, 403)
	_, e = other.ResolveModerationCase(ctx, report.ID, reefer.ResolveModerationCaseRequest{Decision: "DISMISS", Reason: "forbidden"})
	status(e, 403)
	_, e = author.Moderate(ctx, id, "HIDE", "forbidden")
	status(e, 403)
	hidden, e := mod.Moderate(ctx, id, "HIDE", "Review report")
	require(e)
	hide := hidden["moderation_event"].(map[string]any)["id"].(string)
	if hide == "" {
		t.Fatal("moderation event missing ID")
	}
	_, e = anonymous.GetPublication(ctx, id)
	status(e, 404)
	_, e = mod.ResolveModerationCase(ctx, report.ID, reefer.ResolveModerationCaseRequest{Decision: "REVIEWED", Reason: "Publication reviewed"})
	require(e)
	appealReq := reefer.SubmitModerationCaseRequest{Kind: "APPEAL", Reason: "Request independent review", ExpectedRevision: 3, TargetEventID: hide}
	_, e = other.SubmitModerationCase(ctx, id, appealReq)
	status(e, 403)
	appeal, e := author.SubmitModerationCase(ctx, id, appealReq)
	require(e)
	decision := reefer.ResolveModerationCaseRequest{Decision: "RESTORE", Reason: "Independent review accepted"}
	_, e = mod.ResolveModerationCase(ctx, appeal.ID, decision)
	status(e, 403)
	resolved, e := reviewer.ResolveModerationCase(ctx, appeal.ID, decision)
	require(e)
	if resolved.ResolvedEventID == "" || resolved.Status != "RESOLVED" {
		t.Fatal("appeal not bound to restore")
	}
	replay, e = reviewer.ResolveModerationCase(ctx, appeal.ID, decision)
	require(e)
	if !reflect.DeepEqual(resolved, replay) {
		t.Fatal("decision replay")
	}
	_, e = anonymous.GetPublication(ctx, id)
	require(e)
	history, e := author.ModerationHistory(ctx, id)
	require(e)
	if len(history["items"].([]any)) != 2 {
		t.Fatal("moderation audit")
	}
	_, e = other.ModerationHistory(ctx, id)
	status(e, 403)
	// A stale appeal cannot restore a subsequent hide or tombstone.
	hidden, e = mod.Moderate(ctx, id, "HIDE", "Second review")
	require(e)
	appealReq.TargetEventID = hidden["moderation_event"].(map[string]any)["id"].(string)
	appealReq.Reason = "Second appeal"
	stale, e := author.SubmitModerationCase(ctx, id, appealReq)
	require(e)
	_, e = author.Tombstone(ctx, id, "Withdraw")
	require(e)
	_, e = reviewer.ResolveModerationCase(ctx, stale.ID, decision)
	status(e, 409)
	upheld, e := reviewer.ResolveModerationCase(ctx, stale.ID, reefer.ResolveModerationCaseRequest{Decision: "UPHOLD", Reason: "Original decision upheld; publication withdrawn"})
	require(e)
	if upheld.Decision != "UPHOLD" || upheld.ResolvedEventID != "" {
		t.Fatal("upheld appeal altered publication")
	}
	_, e = anonymous.GetPublication(ctx, id)
	status(e, 404)
	_, e = author.GetPublication(ctx, id)
	status(e, 404)
	status(update(id, 3, "cannot-edit", reefer.VisibilityPublic), 409)
	_, e = author.PublishAtRevision(ctx, id, 3)
	status(e, 409)
	// Complete visibility matrix: anonymous direct unlisted read, no unlisted
	// listing, private owner, scoped audiences, moderators, publisher/admin.
	for _, v := range []reefer.Visibility{reefer.VisibilityUnlisted, reefer.VisibilityPrivate, reefer.VisibilityFollowers, reefer.VisibilityCommunityOnly, reefer.VisibilityOrganizationMembers, reefer.VisibilityModerators, reefer.VisibilityAdmins} {
		pid := create(string(v), v)
		_, e = author.PublishAtRevision(ctx, pid, 1)
		require(e)
		_, e = anonymous.GetPublication(ctx, pid)
		if v == reefer.VisibilityUnlisted {
			require(e)
		} else {
			status(e, 404)
		}
		_, e = other.GetPublication(ctx, pid)
		if v == reefer.VisibilityUnlisted {
			require(e)
		} else {
			status(e, 404)
		}
		_, e = reader.GetPublication(ctx, pid)
		if v == reefer.VisibilityUnlisted || v == reefer.VisibilityFollowers || v == reefer.VisibilityCommunityOnly || v == reefer.VisibilityOrganizationMembers {
			require(e)
		} else {
			status(e, 404)
		}
		_, e = publisher.GetPublication(ctx, pid)
		require(e)
		if v == reefer.VisibilityPrivate {
			_, e = author.GetPublication(ctx, pid)
			require(e)
		}
		if v == reefer.VisibilityModerators {
			_, e = mod.GetPublication(ctx, pid)
			require(e)
		}
	}
	public, e := anonymous.List(ctx, "", 100)
	require(e)
	if len(public["items"].([]any)) != 0 {
		t.Fatal("restricted or tombstoned list disclosure")
	}
	// Durable cases survive a new composed runtime and encrypted backup.
	restarted, e := composeRuntime(ctx, cfg, transport)
	require(e)
	rec := runtimeRequest(restarted.handler, "GET", "/v1/publications/"+id+"/cases", "author", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), resolved.ID) || strings.Contains(rec.Body.String(), report.ID) {
		t.Fatal("restart case isolation", rec.Code, rec.Body.String())
	}
	key := bytes.Repeat([]byte{7}, 32)
	blob, e := reefer.BackupPublications(ctx, cfg.integrated.PublicationDB, key)
	require(e)
	restored, e := reefer.RestorePublications(blob, key, filepath.Join(t.TempDir(), "restore"))
	require(e)
	cfg.integrated.PublicationDB = restored
	restoredRuntime, e := composeRuntime(ctx, cfg, transport)
	require(e)
	rec = runtimeRequest(restoredRuntime.handler, "GET", "/v1/publications/"+id+"/cases", "author", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), resolved.ID) {
		t.Fatal("backup case persistence")
	}
	t.Log("PASS integrated typed client: authoring, conflicts, Rights revisions, restricted visibility, report and appeal authority, atomic moderation, restart and backup")
}

func TestRRR12ActualBrowserEditorialLifecycle(t *testing.T) {
	if os.Getenv("RR12_BROWSER") != "1" {
		t.Skip("focused browser qualification requires RR12_BROWSER=1")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	var handler http.Handler
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handler.ServeHTTP(w, r) }))
	defer server.Close()
	origin := "https://" + server.Listener.Addr().String()
	cfg, transport, _ := rrRuntimeFixtureWithIdentity(t, rr12Identity(origin), rr12Author, rr12Wallet)
	cfg.integrated.ArticleURL = origin
	app, e := composeRuntime(ctx, cfg, transport)
	if e != nil {
		t.Fatal(e)
	}
	web, e := filepath.Abs("../../reefer-review/web")
	if e != nil {
		t.Fatal(e)
	}
	mux := http.NewServeMux()
	mux.Handle("/v1/", app.handler)
	mux.Handle("/readyz", app.handler)
	mux.Handle("/", http.FileServer(http.Dir(web)))
	handler = mux
	server.StartTLS()
	cmd := exec.CommandContext(ctx, "node", filepath.Join(web, "rr12.editorial.cjs"))
	cmd.Env = append(os.Environ(), "RR12_URL="+server.URL)
	output, e := cmd.CombinedOutput()
	t.Log(string(output))
	if e != nil {
		t.Fatal("actual browser qualification failed", e)
	}
	if !bytes.Contains(output, []byte("PASS RR12 browser editorial lifecycle")) {
		t.Fatal("browser success marker missing")
	}
}

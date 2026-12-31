package main

import (
	"context"
	"encoding/json"
	"net/http"
	"path/filepath"
	"testing"

	reefer "github.com/420integrated/420-integrated/reefer-review"
)

func TestRRR04PublicationRuntimeLease(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	first, err := acquirePublicationRuntimeLease(path)
	if err != nil {
		t.Fatal(err)
	}
	if other, err := acquirePublicationRuntimeLease(path); err == nil {
		_ = other.Close()
		_ = first.Close()
		t.Fatal("second serving runtime accepted")
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := acquirePublicationRuntimeLease(path)
	if err != nil {
		t.Fatal(err)
	}
	_ = reopened.Close()
}

func TestRRR04IntegratedHTTPRevisionConflictAndRestart(t *testing.T) {
	ctx := context.Background()
	c, client, _ := rrRuntimeFixture(t)
	r, err := composeRuntime(ctx, c, client)
	if err != nil {
		t.Fatal(err)
	}
	draft := runtimeRequest(r.handler, "POST", "/v1/publications", "writer", `{"idempotency_key":"rr-r04-http","title":"Original","body":"Original body","visibility":"PRIVATE"}`)
	var response struct {
		Data reefer.Publication `json:"data"`
	}
	if draft.Code != http.StatusOK || json.Unmarshal(draft.Body.Bytes(), &response) != nil || response.Data.ID == "" {
		t.Fatalf("create: %d %s", draft.Code, draft.Body.String())
	}
	path := "/v1/publications/" + response.Data.ID
	edit := `{"title":"Updated","body":"Updated body","visibility":"PRIVATE","expected_revision":1}`
	rec := runtimeRequest(r.handler, "PUT", path, "writer", edit)
	if rec.Code != http.StatusOK {
		t.Fatalf("update: %d %s", rec.Code, rec.Body.String())
	}
	rec = runtimeRequest(r.handler, "PUT", path, "writer", edit)
	if rec.Code != http.StatusConflict {
		t.Fatalf("stale update: %d %s", rec.Code, rec.Body.String())
	}
	restarted, err := composeRuntime(ctx, c, client)
	if err != nil {
		t.Fatal(err)
	}
	rec = runtimeRequest(restarted.handler, "GET", path, "writer", "")
	var read struct {
		Publication reefer.Publication `json:"publication"`
		Body        string             `json:"body"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &read) != nil ||
		read.Publication.Revision != 2 || read.Body != "Updated body" {
		t.Fatalf("restart: %d %s", rec.Code, rec.Body.String())
	}
	rec = runtimeRequest(restarted.handler, "GET", path, "", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("private restored state disclosed: %d", rec.Code)
	}
}

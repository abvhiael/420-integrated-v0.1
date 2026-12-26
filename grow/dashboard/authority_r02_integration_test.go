//go:build grow_integration

package dashboard

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// TestR02PrivateSQLAuthorityBoundary uses the real private mux, SQL session,
// membership authorization, RLS-protected database and local facility action.
func TestR02PrivateSQLAuthorityBoundary(t *testing.T) {
	db := integrationDB(t)
	cookie, mux := makeSession(t, db, "ci-owner", tenantA)
	const label = "R02 private facility"
	action(t, mux, cookie, "facilities", map[string]any{"operation": "create", "kind": "FACILITY", "label": label}, http.StatusNoContent)
	for _, attempt := range []struct {
		section string
		input   map[string]any
		want    int
	}{
		{"facilities", map[string]any{"operation": "claim", "kind": "FACILITY", "label": "unauthorized"}, 403},
		{"inventory", map[string]any{"operation": "settle"}, 403},
		{"notifications", map[string]any{"operation": "publish"}, 403},
		{"facilities", map[string]any{"operation": "create", "kind": "FACILITY", "label": "unauthorized", "owner": "0x123"}, 400},
		{"facilities", map[string]any{"operation": "create", "kind": "FACILITY", "label": "unauthorized", "visibility": "PUBLIC"}, 400},
		{"facilities", map[string]any{"operation": "create", "kind": "FACILITY", "label": "unauthorized", "signature": "0x123"}, 400},
	} {
		action(t, mux, cookie, attempt.section, attempt.input, attempt.want)
	}
	view := api(t, mux, cookie, "GET", "/v1/private/dashboard/facilities", nil, false)
	if view.Code != 200 || !strings.Contains(view.Body.String(), label) || strings.Contains(view.Body.String(), "unauthorized") {
		t.Fatalf("private projection mismatch: %d %s", view.Code, view.Body.String())
	}
	for _, path := range []string{"/v1/grow/places", "/v1/places", "/v1/registry/publish", "/v1/wallet/send"} {
		w := api(t, mux, cookie, "GET", path, nil, false)
		if w.Code != http.StatusNotFound || strings.Contains(w.Body.String(), label) {
			t.Fatalf("public/authority path reached private data: %s %d", path, w.Code)
		}
	}
	anon := api(t, mux, &http.Cookie{Name: CookieName, Value: "invalid"}, "GET", "/v1/private/dashboard/facilities", nil, false)
	if anon.Code != http.StatusUnauthorized || strings.Contains(anon.Body.String(), label) {
		t.Fatalf("anonymous private disclosure: %d %s", anon.Code, anon.Body.String())
	}
	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec("SELECT set_config('grow.tenant_id',$1,true)", tenantA); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := tx.QueryRow("SELECT count(*) FROM grow_private.facilities WHERE tenant_id=$1::uuid AND name=$2", tenantA, label).Scan(&count); err != nil || count != 1 {
		t.Fatalf("unexpected database writes: count=%d err=%v", count, err)
	}
}

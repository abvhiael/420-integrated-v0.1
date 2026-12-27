//go:build grow_integration

package dashboard

import (
	"context"
	"database/sql"
	"encoding/csv"
	"os"
	"strings"
	"testing"

	"github.com/420integrated/420-integrated/grow/storage"
)

func TestR14RealPostgresInjectionAndExport(t *testing.T) {
	db := integrationDB(t)
	if err := storage.VerifyRuntime(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	admin, err := sql.Open("postgres", os.Getenv("GROW_MIGRATION_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	owner, mux := makeSession(t, db, "ci-owner", tenantA)
	reviewer, _ := makeSession(t, db, "ci-reviewer", tenantA)
	tech, _ := makeSession(t, db, "ci-zone", tenantA)
	other, _ := makeSession(t, db, "ci-other", tenantB)
	lot := requestID(t)
	create := map[string]any{"operation": "create", "requestId": lot, "facilityId": facilityA, "zoneId": zoneA, "kind": "INPUT", "unit": "g", "label": "R14 security fixture", "amount": 10}
	if w := api(t, mux, owner, "POST", "/v1/private/action/inventory", create, true); w.Code != 204 {
		t.Fatalf("lot creation: %d", w.Code)
	}
	const reason = "=R14-CANARY, literal ' OR '1'='1"
	action(t, mux, owner, "inventory", map[string]any{"operation": "adjust", "facilityId": facilityA, "zoneId": zoneA, "sourceId": lot, "kind": "ISSUE", "amount": 1, "reason": reason}, 204)
	var stored string
	if err := admin.QueryRow("SELECT reason FROM grow_private.inventory_ledger_v2 WHERE tenant_id=$1 AND lot_id=$2 AND kind='ISSUE'", tenantA, lot).Scan(&stored); err != nil || stored != reason {
		t.Fatal("database changed literal input", err)
	}
	export := map[string]any{"operation": "export", "facilityId": facilityA, "zoneId": zoneA, "sourceId": lot, "jurisdiction": "GENERIC"}
	text := action(t, mux, reviewer, "inventory", export, 200)
	rows, err := csv.NewReader(strings.NewReader(text)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range rows {
		if len(row) == 25 && row[9] == "'"+reason {
			found = true
		}
	}
	if !found {
		t.Fatal("real dashboard export did not neutralize untrusted field")
	}
	action(t, mux, tech, "inventory", export, 403)
	action(t, mux, other, "inventory", export, 403)
	export["sourceId"] = lot + "' OR '1'='1"
	action(t, mux, reviewer, "inventory", export, 403)
	var balance float64
	if err := admin.QueryRow("SELECT balance::float8 FROM grow_private.inventory_lots_v2 WHERE tenant_id=$1 AND lot_id=$2", tenantA, lot).Scan(&balance); err != nil || balance != 9 {
		t.Fatal("injection or denied read changed quantity", err)
	}
}

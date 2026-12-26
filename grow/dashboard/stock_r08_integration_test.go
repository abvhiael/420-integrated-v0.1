//go:build grow_integration

package dashboard

import (
	"context"
	"database/sql"
	"encoding/csv"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/420integrated/420-integrated/grow/storage"
)

func TestR08HarvestStockReconciliation(t *testing.T) {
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
	tech, _ := makeSession(t, db, "ci-zone", tenantA)
	reviewer, _ := makeSession(t, db, "ci-reviewer", tenantA)
	other, _ := makeSession(t, db, "ci-other", tenantB)
	post := func(c *http.Cookie, section string, body map[string]any, want int) string {
		t.Helper()
		if body["requestId"] == nil {
			body["requestId"] = requestID(t)
		}
		w := api(t, mux, c, "POST", "/v1/private/action/"+section, body, true)
		if w.Code != want {
			t.Fatalf("%s %v got %d want %d: %s", section, body, w.Code, want, w.Body.String())
		}
		return w.Body.String()
	}
	read := func(c *http.Cookie, path string, want int) string {
		t.Helper()
		w := api(t, mux, c, "GET", "/v1/private/dashboard/"+path, nil, false)
		if w.Code != want {
			t.Fatalf("read %s got %d want %d: %s", path, w.Code, want, w.Body.String())
		}
		return w.Body.String()
	}
	plant := func(stage string) string {
		t.Helper()
		id := requestID(t)
		if _, err := admin.Exec(`INSERT INTO grow_private.plants(tenant_id,facility_id,zone_id,plant_id,label,state)
VALUES($1,$2,$3,$4,'R08 qualification plant',$5)`, tenantA, facilityA, zoneA, id, stage); err != nil {
			t.Fatal(err)
		}
		return id
	}
	now := time.Now().UTC()
	pid := plant("HARVESTED")
	hid := requestID(t)
	record := map[string]any{"operation": "record", "facilityId": facilityA, "zoneId": zoneA, "sourceId": requestID(t), "amount": 100, "requestId": hid}
	post(tech, "harvests", record, 403)
	record["sourceId"] = pid
	post(tech, "harvests", record, 204)
	post(tech, "harvests", record, 403)
	post(owner, "harvests", map[string]any{"operation": "record", "facilityId": facilityA, "zoneId": zoneA, "sourceId": pid, "amount": 99}, 403)
	var lid string
	var weight, balance float64
	var actor, ref string
	if err := admin.QueryRow(`SELECT l.lot_id::text,h.weight_grams::float8,l.balance::float8,e.actor_subject,e.reference_id
FROM grow_private.harvest_records h JOIN grow_private.inventory_lots_v2 l ON l.tenant_id=h.tenant_id AND l.harvest_id=h.harvest_id
JOIN grow_private.inventory_ledger_v2 e ON e.tenant_id=l.tenant_id AND e.lot_id=l.lot_id WHERE h.tenant_id=$1 AND h.harvest_id=$2 AND e.kind='OPENING'`, tenantA, hid).
		Scan(&lid, &weight, &balance, &actor, &ref); err != nil || weight != 100 || balance != 100 || actor != "ci-zone" || ref != hid {
		t.Fatalf("atomic harvest origin %s %g %g %s %s %v", lid, weight, balance, actor, ref, err)
	}
	if body := read(owner, "harvests", 200); !strings.Contains(body, pid) || !strings.Contains(body, lid) {
		t.Fatal("harvest projection lacks lineage", body)
	}
	trace := "inventory?" + url.Values{"facilityId": {facilityA}, "zoneId": {zoneA}, "lotId": {lid}}.Encode()
	if body := read(reviewer, trace, 200); !strings.Contains(body, "RECONCILED") || !strings.Contains(body, hid) || !strings.Contains(body, pid) {
		t.Fatal("trace missing", body)
	}
	read(other, trace, 503)
	post(owner, "inventory", map[string]any{"operation": "create", "facilityId": facilityA, "zoneId": zoneA, "kind": "HARVEST", "unit": "g", "label": "forged", "amount": 100}, 403)
	move := func(kind string, amount float64, reference string) map[string]any {
		return map[string]any{"operation": "adjust", "facilityId": facilityA, "zoneId": zoneA, "sourceId": lid, "kind": kind, "amount": amount, "reason": "R08 audited correction", "parentId": reference}
	}
	post(owner, "inventory", move("RECEIVE", 1, ""), 403)
	post(owner, "inventory", move("ADJUST_IN", 1, ""), 403)
	post(tech, "inventory", move("ISSUE", 1, ""), 403)
	post(reviewer, "inventory", move("ISSUE", 1, ""), 403)
	post(other, "inventory", move("ISSUE", 1, ""), 403)

	// Two different concurrent debits cannot jointly overdraw the same lot.
	codes := make(chan int, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		payload := move("ISSUE", 70, "")
		payload["requestId"] = requestID(t)
		wg.Add(1)
		go func() {
			defer wg.Done()
			codes <- api(t, mux, owner, "POST", "/v1/private/action/inventory", payload, true).Code
		}()
	}
	wg.Wait()
	close(codes)
	accepted := 0
	for code := range codes {
		if code == 204 {
			accepted++
		} else if code != 403 {
			t.Fatal("unexpected concurrent result", code)
		}
	}
	if accepted != 1 {
		t.Fatal("concurrent debit did not conserve quantity")
	}
	debit := requestID(t)
	d := move("ADJUST_OUT", 10, "")
	d["requestId"] = debit
	post(owner, "inventory", d, 204)
	correction := move("ADJUST_IN", 6, debit)
	post(owner, "inventory", correction, 204)
	post(owner, "inventory", move("ADJUST_IN", 5, debit), 403)
	post(owner, "inventory", move("ADJUST_IN", 4, debit), 204)
	post(owner, "inventory", move("ADJUST_IN", 1, debit), 403)
	var ledgerBalance float64
	if err := admin.QueryRow(`SELECT l.balance::float8,(SELECT sum(CASE WHEN e.kind IN ('ISSUE','CONSUME','ADJUST_OUT','TRANSFER_OUT') THEN -e.quantity ELSE e.quantity END)::float8 FROM grow_private.inventory_ledger_v2 e WHERE e.tenant_id=l.tenant_id AND e.lot_id=l.lot_id)
FROM grow_private.inventory_lots_v2 l WHERE l.tenant_id=$1 AND l.lot_id=$2`, tenantA, lid).Scan(&balance, &ledgerBalance); err != nil || balance != 30 || ledgerBalance != 30 {
		t.Fatalf("quantity drift %g %g %v", balance, ledgerBalance, err)
	}

	// Independent origins are never merged. Compatible nonharvest transfers
	// remain atomic, including destination overflow and retry after rollback.
	create := func(amount float64) string {
		id := requestID(t)
		post(owner, "inventory", map[string]any{"operation": "create", "requestId": id, "facilityId": facilityA, "zoneId": zoneA, "kind": "INPUT", "unit": "g", "label": "R08 supplies", "amount": amount}, 204)
		return id
	}
	source, dest := create(20), create(999999)
	transferID := requestID(t)
	transfer := map[string]any{"operation": "transfer", "requestId": transferID, "facilityId": facilityA, "zoneId": zoneA, "sourceId": source,
		"destinationFacilityId": facilityA, "destinationZoneId": zoneA, "destinationId": dest, "amount": 2, "reason": "paired custody"}
	post(owner, "inventory", transfer, 403)
	var debitCount int
	if err := admin.QueryRow("SELECT count(*) FROM grow_private.inventory_ledger_v2 WHERE tenant_id=$1 AND reference_id=$2", tenantA, transferID).Scan(&debitCount); err != nil || debitCount != 0 {
		t.Fatal("failed transfer left an event", debitCount, err)
	}
	if err := admin.QueryRow("SELECT balance::float8 FROM grow_private.inventory_lots_v2 WHERE tenant_id=$1 AND lot_id=$2", tenantA, source).Scan(&balance); err != nil || balance != 20 {
		t.Fatal("failed transfer debited source", balance, err)
	}
	post(owner, "inventory", map[string]any{"operation": "adjust", "facilityId": facilityA, "zoneId": zoneA, "sourceId": dest, "kind": "ISSUE", "amount": 2, "reason": "audited usage"}, 204)
	post(owner, "inventory", transfer, 204)
	post(owner, "inventory", transfer, 403)
	if err := admin.QueryRow("SELECT count(*) FROM grow_private.inventory_ledger_v2 WHERE tenant_id=$1 AND reference_id=$2", tenantA, transferID).Scan(&debitCount); err != nil || debitCount != 2 {
		t.Fatal("paired transfer not conserved", debitCount, err)
	}
	if err := admin.QueryRow("SELECT sum(balance)::float8 FROM grow_private.inventory_lots_v2 WHERE tenant_id=$1 AND lot_id IN ($2,$3)", tenantA, source, dest).Scan(&balance); err != nil || balance != 1000017 {
		t.Fatal("paired stock sum changed", balance, err)
	}
	// Three observed weights produce a historical estimate, never stock.
	concurrentPlant := plant("HARVESTED")
	harvestCodes := make(chan int, 2)
	for i := 0; i < 2; i++ {
		payload := map[string]any{"operation": "record", "facilityId": facilityA, "zoneId": zoneA, "sourceId": concurrentPlant, "amount": 80, "requestId": requestID(t)}
		wg.Add(1)
		go func() {
			defer wg.Done()
			harvestCodes <- api(t, mux, tech, "POST", "/v1/private/action/harvests", payload, true).Code
		}()
	}
	wg.Wait()
	close(harvestCodes)
	accepted = 0
	for code := range harvestCodes {
		if code == 204 {
			accepted++
		} else if code != 403 {
			t.Fatal("unexpected concurrent harvest result", code)
		}
	}
	if accepted != 1 {
		t.Fatal("concurrent harvest duplicated plant")
	}
	post(tech, "harvests", map[string]any{"operation": "record", "facilityId": facilityA, "zoneId": zoneA, "sourceId": plant("HARVESTED"), "amount": 120}, 204)
	query := url.Values{"facilityId": {facilityA}, "zoneId": {zoneA}, "from": {now.Add(-time.Hour).Format(time.RFC3339Nano)}, "to": {now.Add(time.Hour).Format(time.RFC3339Nano)}, "kind": {"analytics"}}
	if body := read(reviewer, "harvests?"+query.Encode(), 200); !strings.Contains(body, "300.000000 g") || !strings.Contains(body, "Historical estimate") || !strings.Contains(body, "AVAILABLE") {
		t.Fatal("forecast or observed total incorrect", body)
	}
	query.Set("kind", "production")
	if body := read(owner, "harvests?"+query.Encode(), 200); !strings.Contains(body, "300.000000 g") || !strings.Contains(body, "OBSERVED") {
		t.Fatal("production report incorrect", body)
	}
	harvestExport := map[string]any{"operation": "export", "facilityId": facilityA, "zoneId": zoneA, "from": query.Get("from"), "to": query.Get("to")}
	csvText := post(reviewer, "harvests", harvestExport, 200)
	rows, err := csv.NewReader(strings.NewReader(csvText)).ReadAll()
	if err != nil || len(rows) != 4 || !strings.Contains(csvText, lid) || !strings.Contains(csvText, pid) || strings.Contains(csvText, "ESTIMATE") {
		t.Fatal("invalid observed production export", csvText, err)
	}
	post(tech, "harvests", harvestExport, 403)
	stockExport := map[string]any{"operation": "export", "facilityId": facilityA, "zoneId": zoneA, "sourceId": lid, "jurisdiction": "CA-SK"}
	if body := post(reviewer, "inventory", stockExport, 200); !strings.Contains(body, hid) || !strings.Contains(body, pid) || !strings.Contains(body, "INTERNAL_UNVERIFIED") {
		t.Fatal("stock export missing provenance", body)
	}
	post(tech, "inventory", stockExport, 403)
	planID := plant("FLOWERING")
	plan := map[string]any{"operation": "plan", "facilityId": facilityA, "zoneId": zoneA, "sourceId": planID, "from": now.Add(time.Hour).Format(time.RFC3339Nano), "to": now.Add(24 * time.Hour).Format(time.RFC3339Nano)}
	post(tech, "harvests", plan, 204)
	query.Set("kind", "calendar")
	query.Set("to", now.Add(48*time.Hour).Format(time.RFC3339Nano))
	if body := read(owner, "harvests?"+query.Encode(), 200); !strings.Contains(body, planID) || !strings.Contains(body, "PLAN") {
		t.Fatal("calendar missing", body)
	}
	if err := admin.QueryRow("SELECT count(*) FROM grow_private.harvest_plan_events WHERE tenant_id=$1 AND plant_id=$2", tenantA, planID).Scan(&debitCount); err != nil || debitCount != 1 {
		t.Fatal("plan audit missing", debitCount, err)
	}
	// Runtime cannot directly manufacture quantities, even with its tenant GUC.
	for _, statement := range []string{
		"INSERT INTO grow_private.harvest_records(tenant_id) VALUES(grow_private.current_tenant())",
		"INSERT INTO grow_private.inventory_lots_v2(tenant_id) VALUES(grow_private.current_tenant())",
		"INSERT INTO grow_private.inventory_ledger_v2(tenant_id) VALUES(grow_private.current_tenant())",
		"UPDATE grow_private.inventory_lots_v2 SET balance=999",
	} {
		tx, err := db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		if _, err = tx.Exec("SELECT set_config('grow.tenant_id',$1,true)", tenantA); err != nil {
			tx.Rollback()
			t.Fatal(err)
		}
		_, err = tx.Exec(statement)
		tx.Rollback()
		if err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Fatal("runtime direct write not privilege-denied", statement, err)
		}
	}
}

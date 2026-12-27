//go:build grow_integration

package dashboard

import (
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/420integrated/420-integrated/grow/storage"
)

type r09Response struct {
	Items []Item   `json:"items"`
	Page  PageInfo `json:"page"`
}

func TestR09CommercialDashboardAndLocalWorkflows(t *testing.T) {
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
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := admin.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now().UTC()
	exec(`INSERT INTO grow_private.plants(tenant_id,facility_id,zone_id,plant_id,label,state)
 SELECT $1::uuid,$2::uuid,CASE WHEN i<=6000 THEN $3::uuid ELSE $4::uuid END,gen_random_uuid(),'R09 Commercial plant '||i,'FLOWERING'
 FROM generate_series(1,12000) i`, tenantA, facilityA, zoneA, zoneB)
	exec(`INSERT INTO grow_private.observations(tenant_id,observation_id,facility_id,zone_id,kind,reading,unit,measured_at,source,sensor_id,actor_subject)
 SELECT $1::uuid,gen_random_uuid(),$2::uuid,CASE WHEN i<=12000 THEN $3::uuid ELSE $4::uuid END,'temperature',20+i%5,'C',$5::timestamptz+(i/3)*interval '0.1 seconds','manual-unverified','manual:r09','ci-owner'
 FROM generate_series(1,20000) i`, tenantA, facilityA, zoneA, zoneB, now.Add(-time.Hour))
	t.Log("Commercial fixtures: 12,000 plants, 20,000 observations across two zones")
	read := func(cookie *http.Cookie, section string, q url.Values, want int) r09Response {
		t.Helper()
		w := api(t, mux, cookie, "GET", "/v1/private/dashboard/"+section+"?"+q.Encode(), nil, false)
		if w.Code != want {
			t.Fatalf("%s %s: %d want %d: %s", section, q.Encode(), w.Code, want, w.Body.String())
		}
		var out r09Response
		if want == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || out.Page.Size < 1 || len(out.Items) > out.Page.Size {
				t.Fatalf("invalid page %+v %v", out, err)
			}
		}
		return out
	}
	walk := func(cookie *http.Cookie, section string, q url.Values, want int) []Item {
		t.Helper()
		start := time.Now()
		seen := map[string]bool{}
		items := []Item{}
		for page := 0; ; page++ {
			if page > 300 {
				t.Fatal("pagination did not terminate")
			}
			res := read(cookie, section, q, 200)
			for _, item := range res.Items {
				if seen[item.ID] || item.TenantID != tenantA {
					t.Fatalf("duplicate or tenant leak: %s", item.ID)
				}
				seen[item.ID] = true
				items = append(items, item)
			}
			if res.Page.Next == "" {
				break
			}
			q.Set("after", res.Page.Next)
		}
		q.Del("after")
		if len(items) != want {
			t.Fatalf("%s pagination returned %d want %d", section, len(items), want)
		}
		t.Logf("%s complete keyset traversal: %d records in %s", section, len(items), time.Since(start))
		return items
	}
	q := url.Values{"pageSize": {"100"}, "search": {"R09 Commercial plant"}}
	walk(owner, "plants", q, 12000)
	walk(tech, "plants", q, 6000)
	if out := read(other, "plants", q, 200); len(out.Items) != 0 {
		t.Fatal("cross-tenant search leak")
	}
	q.Set("state", "FLOWERING")
	first := read(owner, "plants", q, 200)
	if first.Page.Next == "" || len(first.Items) != 100 {
		t.Fatal("missing next cursor")
	}
	q.Set("after", first.Page.Next)
	read(tech, "plants", q, 400)
	q.Set("search", "changed")
	read(owner, "plants", q, 400)
	read(owner, "plants", url.Values{"pageSize": {"101"}}, 400)
	read(owner, "plants", url.Values{"pageSize": {"50"}, "wallet": {"forbidden"}}, 400)
	read(tech, "plants", url.Values{"pageSize": {"50"}, "facilityId": {facilityA}, "zoneId": {zoneB}}, 403)
	read(reviewer, "administration", url.Values{"pageSize": {"50"}}, 403)
	read(reviewer, "equipment", url.Values{"pageSize": {"50"}}, 403)
	if out := read(owner, "plants", url.Values{"pageSize": {"50"}, "search": {"%"}, "state": {"FLOWERING"}}, 200); len(out.Items) != 0 {
		t.Fatal("wildcard interpreted instead of literal")
	}
	history := url.Values{"pageSize": {"100"}, "facilityId": {facilityA}, "zoneId": {zoneA}, "kind": {"temperature"}, "from": {now.Add(-2 * time.Hour).Format(time.RFC3339Nano)}, "to": {now.Add(time.Hour).Format(time.RFC3339Nano)}, "search": {"manual:r09"}}
	observations := walk(tech, "environment", history, 12000)
	last := ""
	for _, item := range observations {
		if item.Measurement == nil || item.Measurement.At < last || item.Measurement.Unit != "C" {
			t.Fatal("missing or unordered chart data", item.ID)
		}
		last = item.Measurement.At
	}
	history.Set("zoneId", zoneB)
	read(tech, "environment", history, 403)
	history.Set("zoneId", zoneA)
	// Exercise all approved paged sections through actual SQL and the
	// authenticated private HTTP route (not a fake projection).
	for section := range known {
		read(owner, section, url.Values{"pageSize": {"50"}}, 200)
	}
	post := func(cookie *http.Cookie, section string, body map[string]any, want int) string {
		t.Helper()
		if body["requestId"] == nil {
			body["requestId"] = requestID(t)
		}
		w := api(t, mux, cookie, "POST", "/v1/private/action/"+section, body, true)
		if w.Code != want {
			t.Fatalf("%s %v: %d want %d: %s", section, body, w.Code, want, w.Body.String())
		}
		return w.Body.String()
	}
	// The commercial harvest report exceeds the previous 500-row aggregate
	// and CSV caps. Generate through the actual authoritative transaction.
	exec(`INSERT INTO grow_private.plants(tenant_id,facility_id,zone_id,plant_id,label,state)
 SELECT $1::uuid,$2::uuid,$3::uuid,gen_random_uuid(),'R09 harvested '||i,'HARVESTED' FROM generate_series(1,650) i`, tenantA, facilityA, zoneA)
	tx, err := admin.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec("SELECT set_config('grow.tenant_id',$1,true)", tenantA); err != nil {
		tx.Rollback()
		t.Fatal(err)
	}
	if _, err = tx.Exec(`SELECT grow_private.record_harvest('ci-owner',gen_random_uuid(),facility_id,zone_id,plant_id,2.5,now(),'r09-scale','r09:'||plant_id::text)
 FROM grow_private.plants WHERE tenant_id=$1::uuid AND label LIKE 'R09 harvested %'`, tenantA); err != nil {
		tx.Rollback()
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	window := url.Values{"pageSize": {"100"}, "facilityId": {facilityA}, "zoneId": {zoneA}, "kind": {"analytics"}, "from": {now.Add(-time.Hour).Format(time.RFC3339Nano)}, "to": {now.Add(time.Hour).Format(time.RFC3339Nano)}}
	report := read(reviewer, "harvests", window, 200)
	if len(report.Items) != 2 || !strings.Contains(report.Items[0].Summary, "650 records") || !strings.Contains(report.Items[0].Summary, "1625") || report.Items[1].State != "AVAILABLE" {
		t.Fatal("commercial aggregate incomplete", report)
	}
	window.Set("kind", "production")
	walk(reviewer, "harvests", window, 653)
	csvData := post(reviewer, "harvests", map[string]any{"operation": "export", "facilityId": facilityA, "zoneId": zoneA, "from": window.Get("from"), "to": window.Get("to")}, 200)
	rows, err := csv.NewReader(strings.NewReader(csvData)).ReadAll()
	if err != nil || len(rows) != 651 || !strings.Contains(csvData, "INTERNAL_UNVERIFIED") {
		t.Fatal("commercial harvest export incomplete", len(rows), err)
	}
	// Complete ledger navigation and export above the former 500-row cap.
	lid := requestID(t)
	post(owner, "inventory", map[string]any{"operation": "create", "requestId": lid, "facilityId": facilityA, "zoneId": zoneA, "kind": "INPUT", "unit": "g", "label": "R09 commercial lot", "amount": 10}, 204)
	tx, err = admin.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec("SELECT set_config('grow.tenant_id',$1,true)", tenantA); err != nil {
		tx.Rollback()
		t.Fatal(err)
	}
	if _, err = tx.Exec(`INSERT INTO grow_private.inventory_ledger_v2(tenant_id,event_id,lot_id,facility_id,zone_id,kind,quantity,reason,actor_subject,source,idempotency_key,occurred_at)
 SELECT $1::uuid,gen_random_uuid(),$2::uuid,$3::uuid,$4::uuid,'RECEIVE',1,'R09 counted receipt','ci-owner','r09-fixture','r09-receipt:'||i,$5::timestamptz
 FROM generate_series(1,700) i`, tenantA, lid, facilityA, zoneA, now); err != nil {
		tx.Rollback()
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	trace := url.Values{"pageSize": {"100"}, "facilityId": {facilityA}, "zoneId": {zoneA}, "lotId": {lid}}
	entries := walk(reviewer, "inventory", trace, 702)
	if entries[0].State != "RECONCILED" || !strings.Contains(entries[0].Summary, "710") {
		t.Fatal("inventory trace balance", entries[0])
	}
	csvData = post(reviewer, "inventory", map[string]any{"operation": "export", "facilityId": facilityA, "zoneId": zoneA, "sourceId": lid, "jurisdiction": "CA-SK"}, 200)
	rows, err = csv.NewReader(strings.NewReader(csvData)).ReadAll()
	if err != nil || len(rows) != 703 || !strings.Contains(csvData, "INTERNAL_UNVERIFIED") {
		t.Fatal("commercial ledger export incomplete", len(rows), err)
	}
	csvData = post(reviewer, "inventory", map[string]any{"operation": "export", "facilityId": facilityA, "zoneId": zoneA, "sourceId": lid, "jurisdiction": "CA-SK", "from": now.Add(-time.Second).Format(time.RFC3339Nano), "to": now.Add(time.Millisecond).Format(time.RFC3339Nano)}, 200)
	rows, err = csv.NewReader(strings.NewReader(csvData)).ReadAll()
	if err != nil || len(rows) != 702 {
		t.Fatal("interval ledger export incomplete", len(rows), err)
	}
	post(tech, "inventory", map[string]any{"operation": "export", "facilityId": facilityA, "zoneId": zoneA, "sourceId": lid, "jurisdiction": "CA-SK"}, 403)
	// Local consent, queue, withdrawal and opt-out through existing service
	// contracts and the constrained SQL function. No external delivery.
	plant := "aaaaaaaa-6666-4666-8666-666666666668"
	consent, job := requestID(t), requestID(t)
	post(tech, "advice", map[string]any{"operation": "consent", "requestId": consent, "facilityId": facilityA, "zoneId": zoneA}, 204)
	submit := map[string]any{"operation": "submit", "requestId": job, "facilityId": facilityA, "zoneId": zoneA, "sourceId": plant, "kind": "PLANT", "parentId": consent}
	post(tech, "advice", submit, 204)
	post(tech, "advice", submit, 403)
	post(owner, "advice", map[string]any{"operation": "withdraw", "facilityId": facilityA, "zoneId": zoneA, "sourceId": consent}, 403)
	if out := read(tech, "advice", url.Values{"pageSize": {"50"}, "search": {job}}, 200); len(out.Items) != 1 || out.Items[0].State != "QUEUED" {
		t.Fatal("queued job not visible", out)
	}
	post(tech, "advice", map[string]any{"operation": "withdraw", "facilityId": facilityA, "zoneId": zoneA, "sourceId": consent}, 204)
	if out := read(tech, "advice", url.Values{"pageSize": {"50"}, "search": {job}}, 200); len(out.Items) != 1 || out.Items[0].State != "REVOKED" {
		t.Fatal("withdraw did not revoke job", out)
	}
	submit["requestId"] = requestID(t)
	post(tech, "advice", submit, 403)
	post(reviewer, "advice", map[string]any{"operation": "consent", "facilityId": facilityA, "zoneId": zoneA}, 403)
	var harvestID string
	if err = admin.QueryRow("SELECT harvest_id::text FROM grow_private.harvest_records WHERE tenant_id=$1 AND facility_id=$2 AND zone_id=$3 LIMIT 1", tenantA, facilityA, zoneA).Scan(&harvestID); err != nil {
		t.Fatal(err)
	}
	event := requestID(t)
	queue := map[string]any{"operation": "queue", "requestId": event, "facilityId": facilityA, "zoneId": zoneA, "kind": "HARVEST_RECORDED", "sourceId": harvestID}
	post(tech, "notifications", queue, 403)
	post(tech, "notifications", map[string]any{"operation": "opt_in", "facilityId": facilityA, "zoneId": zoneA}, 204)
	post(tech, "notifications", queue, 204)
	post(tech, "notifications", queue, 403)
	post(tech, "notifications", map[string]any{"operation": "opt_out", "facilityId": facilityA, "zoneId": zoneA}, 204)
	if out := read(tech, "notifications", url.Values{"pageSize": {"50"}, "search": {event}}, 200); len(out.Items) != 1 || out.Items[0].State != "REVOKED" {
		t.Fatal("outbox opt-out not represented", out)
	}
	for _, table := range []string{"ai_consents", "ai_advice_jobs", "integration_opt_ins", "integration_outbox"} {
		if _, err = db.Exec(fmt.Sprintf("INSERT INTO grow_private.%s(tenant_id) VALUES($1)", table), tenantA); err == nil || !strings.Contains(err.Error(), "permission denied") {
			t.Fatal("runtime direct write permitted", table, err)
		}
	}
	t.Log("PASS: all 14 paged sections, role filters, 650-harvest aggregates and CSV, 701-event ledger, local consent and notification workflows")
}

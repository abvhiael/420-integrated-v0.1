//go:build grow_integration

package dashboard

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/420integrated/420-integrated/grow/storage"
)

func TestR06LifecycleProvenance(t *testing.T) {
	db := integrationDB(t)
	if err := storage.VerifyRuntime(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	owner, mux := makeSession(t, db, "ci-owner", tenantA)
	tech, _ := makeSession(t, db, "ci-zone", tenantA)
	reviewer, _ := makeSession(t, db, "ci-reviewer", tenantA)
	other, _ := makeSession(t, db, "ci-other", tenantB)
	post := func(c *http.Cookie, section string, body map[string]any, want int) string {
		t.Helper()
		id := requestID(t)
		body["requestId"] = id
		w := api(t, mux, c, "POST", "/v1/private/action/"+section, body, true)
		if w.Code != want {
			t.Fatalf("%s %v got %d want %d: %s", section, body, w.Code, want, w.Body.String())
		}
		return id
	}
	read := func(c *http.Cookie, path string, want int) string {
		t.Helper()
		w := api(t, mux, c, "GET", "/v1/private/dashboard/"+path, nil, false)
		if w.Code != want {
			t.Fatalf("%s got %d want %d: %s", path, w.Code, want, w.Body.String())
		}
		return w.Body.String()
	}
	register := func(c *http.Cookie, name string, want int) string {
		return post(c, "genetics", map[string]any{"operation": "register", "label": name, "reason": "Reported identity"}, want)
	}
	create := func(c *http.Cookie, name, state, cultivar, zone string, want int) string {
		return post(c, "plants", map[string]any{"operation": "create", "facilityId": facilityA, "zoneId": zone,
			"label": name, "state": state, "cultivarId": cultivar}, want)
	}
	move := func(c *http.Cookie, id, state string, rev int, want int) {
		post(c, "plants", map[string]any{"operation": "transition", "id": id, "state": state, "revision": rev}, want)
	}
	link := func(c *http.Cookie, child, parent, kind string, want int) {
		post(c, "plants", map[string]any{"operation": "link", "id": child, "parentId": parent, "kind": kind}, want)
	}
	clone := func(c *http.Cookie, parent, zone string, want int) string {
		return post(c, "plants", map[string]any{"operation": "clone", "facilityId": facilityA, "zoneId": zone,
			"label": "Recorded clone", "parentId": parent}, want)
	}
	cultivar := register(owner, "Reported cultivar A", 204)
	register(tech, "Scoped catalog mutation", 403)
	register(reviewer, "Reviewer catalog mutation", 403)
	if body := read(other, "genetics", 200); strings.Contains(body, cultivar) {
		t.Fatal("cross tenant cultivar disclosed")
	}
	parent := create(owner, "Origin record", "SEED", cultivar, zoneA, 204)
	create(owner, "Invalid initial state", "HARVESTED", cultivar, zoneA, 403)
	create(tech, "Outside scope", "SEED", cultivar, zoneB, 403)
	create(reviewer, "Read-only role", "SEED", cultivar, zoneA, 403)
	create(other, "Foreign scope", "SEED", cultivar, zoneA, 403)
	move(owner, parent, "FLOWERING", 1, 403)
	move(owner, parent, "VEGETATIVE", 1, 204)
	move(owner, parent, "FLOWERING", 1, 403)
	child := clone(tech, parent, zoneA, 204)
	clone(tech, parent, zoneB, 403)
	foreignScope := create(owner, "Restricted parent", "SEED", cultivar, zoneB, 204)
	clone(tech, foreignScope, zoneA, 403)
	clone(other, parent, zoneA, 403)
	link(owner, child, parent, "CLONE_PARENT", 403)
	move(tech, child, "VEGETATIVE", 1, 204)
	move(tech, child, "FLOWERING", 2, 204)
	move(tech, child, "HARVESTED", 3, 204)
	move(tech, child, "RETIRED", 4, 204)
	move(tech, child, "CLONE", 5, 403)
	a := create(owner, "Link A", "SEED", cultivar, zoneA, 204)
	b := create(owner, "Link B", "SEED", cultivar, zoneA, 204)
	c := create(owner, "Link C", "SEED", cultivar, zoneA, 204)
	link(owner, a, b, "SEED_PARENT", 204)
	link(owner, b, c, "SEED_PARENT", 204)
	link(owner, c, a, "SEED_PARENT", 403)
	link(owner, c, c, "SEED_PARENT", 403)
	link(tech, c, foreignScope, "SEED_PARENT", 403)
	// An owner may record lineage spanning zones; scoped readers see neither
	// endpoint's relationship when the other endpoint is outside their scope.
	link(owner, c, foreignScope, "SEED_PARENT", 204)
	if body := read(tech, "lineage", 200); strings.Contains(body, foreignScope) {
		t.Fatal("out of scope lineage disclosed")
	}
	if body := read(owner, "lineage?plantId="+child, 200); !strings.Contains(body, parent) || !strings.Contains(body, "CLONE_PARENT") || !strings.Contains(body, "ci-zone") {
		t.Fatalf("clone provenance missing: %s", body)
	}
	if body := read(reviewer, "plant_history?plantId="+child, 200); strings.Count(body, "Recorded UTC:") != 4 || !strings.Contains(body, "Revision: 5") {
		t.Fatalf("transition journal incomplete: %s", body)
	}
	if body := read(owner, "plants", 200); !strings.Contains(body, cultivar) || !strings.Contains(body, "Revision: 5") {
		t.Fatalf("plant registry lacks revision or genetics: %s", body)
	}
	if body := read(tech, "plant_history?plantId="+foreignScope, 200); strings.Contains(body, foreignScope) {
		t.Fatal("scope leak in plant history")
	}
	// Independent concurrent transitions must not create duplicate history.
	raceID := create(owner, "Concurrent record", "SEED", cultivar, zoneA, 204)
	var wg sync.WaitGroup
	statuses := make(chan int, 2)
	for i := 0; i < 2; i++ {
		id := requestID(t)
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			w := api(t, mux, owner, "POST", "/v1/private/action/plants", map[string]any{"operation": "transition",
				"id": raceID, "revision": 1, "state": "VEGETATIVE", "requestId": id}, true)
			statuses <- w.Code
		}(id)
	}
	wg.Wait()
	close(statuses)
	success := 0
	for status := range statuses {
		if status == 204 {
			success++
		} else if status != 403 {
			t.Fatalf("unexpected concurrent status %d", status)
		}
	}
	if success != 1 {
		t.Fatal("concurrent revision not exclusive")
	}
	now := time.Now().UTC().Truncate(time.Second)
	occurred := now.Add(-time.Hour)
	record := func(c *http.Cookie, kind, metric, unit, when, zone string, amount float64, want int) string {
		return post(c, "cultivation", map[string]any{"operation": "record", "facilityId": facilityA, "zoneId": zone,
			"kind": kind, "metric": metric, "unit": unit, "amount": amount, "occurredAt": when, "reason": "Observed record"}, want)
	}
	nutrient := record(tech, "NUTRIENT", "NUTRIENT_PH", "pH", occurred.In(time.FixedZone("offset", -6*3600)).Format(time.RFC3339), zoneA, 1, 204)
	irrigation := record(tech, "IRRIGATION", "IRRIGATION_VOLUME", "L", occurred.Format(time.RFC3339), zoneA, 2, 204)
	record(tech, "ENVIRONMENT", "ENV_TEMPERATURE", "C", occurred.Format(time.RFC3339), zoneA, -1, 204)
	record(tech, "NUTRIENT", "NUTRIENT_PH", "L", occurred.Format(time.RFC3339), zoneA, 1, 403)
	record(tech, "NUTRIENT", "NUTRIENT_PH", "pH", now.Add(time.Hour).Format(time.RFC3339), zoneA, 1, 403)
	record(tech, "IRRIGATION", "IRRIGATION_VOLUME", "L", now.AddDate(-3, 0, 0).Format(time.RFC3339), zoneA, 1, 403)
	record(tech, "IRRIGATION", "IRRIGATION_VOLUME", "L", "2026-12-26T01:00:00", zoneA, 1, 403)
	record(tech, "IRRIGATION", "IRRIGATION_VOLUME", "L", occurred.Format(time.RFC3339), zoneB, 1, 403)
	record(reviewer, "IRRIGATION", "IRRIGATION_VOLUME", "L", occurred.Format(time.RFC3339), zoneA, 1, 403)
	filter := func(kind, zone string, from, to time.Time) string {
		q := url.Values{"facilityId": {facilityA}, "zoneId": {zone}, "kind": {kind}, "from": {from.Format(time.RFC3339)}, "to": {to.Format(time.RFC3339)}}
		return "cultivation?" + q.Encode()
	}
	if body := read(reviewer, filter("NUTRIENT", zoneA, occurred, occurred.Add(time.Second)), 200); !strings.Contains(body, nutrient) || strings.Contains(body, irrigation) || !strings.Contains(body, occurred.Format(time.RFC3339)) || !strings.Contains(body, "Recorded UTC:") {
		t.Fatalf("filtered UTC nutrient history: %s", body)
	}
	if body := read(tech, filter("IRRIGATION", zoneA, occurred.Add(-time.Second), occurred), 200); strings.Contains(body, irrigation) {
		t.Fatal("exclusive end boundary failed")
	}
	read(tech, filter("IRRIGATION", zoneB, occurred, now), 503)
	read(tech, filter("IRRIGATION", zoneA, now.AddDate(-2, 0, 0), now), 503)
	// Compare durable actor/time and immutable data directly against PostgreSQL.
	admin, err := sql.Open("postgres", os.Getenv("GROW_MIGRATION_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	var actor, inherited string
	var stamp, created time.Time
	if err = admin.QueryRow("SELECT actor_subject,occurred_at FROM grow_private.plant_lineage WHERE tenant_id=$1 AND child_id=$2", tenantA, child).Scan(&actor, &stamp); err != nil || actor != "ci-zone" {
		t.Fatalf("lineage actor/time %v %v", stamp, err)
	}
	if err = admin.QueryRow("SELECT cultivar_id::text,recorded_at FROM grow_private.plants WHERE tenant_id=$1 AND plant_id=$2", tenantA, child).Scan(&inherited, &created); err != nil || inherited != cultivar || !stamp.Equal(created) {
		t.Fatalf("clone origin mismatch %s %v", inherited, err)
	}
	var actual, recorded time.Time
	if err = admin.QueryRow("SELECT occurred_at,recorded_at FROM grow_private.cultivation_events WHERE tenant_id=$1 AND event_id=$2", tenantA, nutrient).Scan(&actual, &recorded); err != nil || !actual.Equal(occurred) || recorded.Before(actual) {
		t.Fatalf("event time mismatch %v %v %v", actual, recorded, err)
	}
	for _, sqlText := range []string{
		"UPDATE grow_private.plant_events SET actor_subject='forged' WHERE tenant_id=$1",
		"DELETE FROM grow_private.plant_lineage WHERE tenant_id=$1",
		"UPDATE grow_private.cultivars SET name='rewritten' WHERE tenant_id=$1",
		"UPDATE grow_private.cultivation_events SET notes='rewritten' WHERE tenant_id=$1",
		"UPDATE grow_private.plants SET state='SEED',revision=revision+1 WHERE tenant_id=$1 AND state='RETIRED'",
		"DELETE FROM grow_private.plants WHERE tenant_id=$1 AND state='RETIRED'",
	} {
		if _, err = admin.Exec(sqlText, tenantA); err == nil {
			t.Fatalf("immutable/invalid write admitted: %s", sqlText)
		}
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err = tx.Exec("SELECT set_config('grow.tenant_id',$1,true)", tenantA); err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec("UPDATE grow_private.plants SET state='RETIRED',revision=revision+1 WHERE plant_id=$1", raceID); err == nil {
		t.Fatal("runtime direct stage mutation admitted")
	}
	fmt.Println("GROW-R06 real lifecycle, genetics, clone, graph, role scope, history, UTC and immutable provenance PASS")
}

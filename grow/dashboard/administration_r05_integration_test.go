//go:build grow_integration

package dashboard

import (
	"context"
	"database/sql"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/420integrated/420-integrated/grow/storage"
)

func TestR05TenantAdministrationLifecycle(t *testing.T) {
	db := integrationDB(t)
	if err := storage.VerifyRuntime(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	if err := VerifyIdentityPrivileges(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	fixtureSubjects["ci-manager"] = "66666666-6666-4666-8666-666666666666"
	fixtureSubjects["ci-maintainer"] = "77777777-7777-4777-8777-777777777777"
	fixtureSubjects["ci-second"] = "88888888-8888-4888-8888-888888888888"
	offline := func(op, tenant, subject, dsn string, want bool) {
		t.Helper()
		fp := sha256.Sum256([]byte("grow-ci-cert-" + strings.TrimPrefix(subject, "ci-")))
		args := []string{"../../scripts/grow-admin/onboard.py", op, "--tenant", tenant, "--subject", subject,
			"--account", fixtureSubjects[subject], "--fingerprint", hex.EncodeToString(fp[:]), "--verified-enrollment"}
		if op == "bootstrap" {
			args = append(args, "--name", "Tenant "+subject, "--jurisdiction", "CA-SK")
		}
		cmd := exec.Command("python3", args...)
		for _, value := range os.Environ() {
			if !strings.HasPrefix(value, "GROW_MIGRATION_DATABASE_URL=") {
				cmd.Env = append(cmd.Env, value)
			}
		}
		cmd.Env = append(cmd.Env, "GROW_MIGRATION_DATABASE_URL="+dsn)
		out, err := cmd.CombinedOutput()
		if (err == nil) != want {
			t.Fatalf("offline %s %s: %v %s", op, subject, err, out)
		}
	}
	ownerDSN := os.Getenv("GROW_MIGRATION_DATABASE_URL")
	runtimeDSN := os.Getenv("GROW_DASHBOARD_TEST_DSN")
	offline("bootstrap", tenantA, "ci-owner", runtimeDSN, false)
	offline("bootstrap", tenantA, "ci-owner", ownerDSN, true)
	offline("bootstrap", tenantA, "ci-owner", ownerDSN, false)
	offline("bootstrap", tenantB, "ci-other", ownerDSN, true)
	owner, mux := makeSession(t, db, "ci-owner", tenantA)
	other, otherMux := makeSession(t, db, "ci-other", tenantB)
	post := func(m *http.ServeMux, c *http.Cookie, section string, input map[string]any, status int) string {
		t.Helper()
		id := requestID(t)
		input["requestId"] = id
		w := api(t, m, c, "POST", "/v1/private/action/"+section, input, true)
		if w.Code != status {
			t.Fatalf("%s %v: got %d want %d: %s", section, input, w.Code, status, w.Body.String())
		}
		return id
	}
	admin := func(op, subject string, rev int, role, facility, zone string, status int) {
		t.Helper()
		post(mux, owner, "administration", map[string]any{"operation": op, "subjectId": subject,
			"revision": rev, "role": role, "facilityId": facility, "zoneId": zone}, status)
	}
	create := func(m *http.ServeMux, c *http.Cookie, kind, parent, facility, label string, status int) string {
		t.Helper()
		return post(m, c, "facilities", map[string]any{"operation": "create", "kind": kind,
			"parentId": parent, "facilityId": facility, "label": label}, status)
	}
	rename := func(m *http.ServeMux, c *http.Cookie, kind, id, facility string, rev int, status int) {
		t.Helper()
		post(m, c, "facilities", map[string]any{"operation": "rename", "kind": kind,
			"id": id, "facilityId": facility, "revision": rev, "label": "Renamed " + kind}, status)
	}
	read := func(m *http.ServeMux, c *http.Cookie, section string, status int) string {
		t.Helper()
		w := api(t, m, c, "GET", "/v1/private/dashboard/"+section, nil, false)
		if w.Code != status {
			t.Fatalf("%s read: %d want %d", section, w.Code, status)
		}
		return w.Body.String()
	}
	request := requestID(t)
	replay := map[string]any{"operation": "rename_tenant", "label": "Renamed tenant", "revision": 1, "requestId": request}
	if w := api(t, mux, owner, "POST", "/v1/private/action/administration", replay, true); w.Code != 204 {
		t.Fatalf("initial audited rename: %d", w.Code)
	}
	if w := api(t, mux, owner, "POST", "/v1/private/action/administration", replay, true); w.Code != 403 {
		t.Fatalf("replayed administrative mutation: %d", w.Code)
	}
	offlineDB, err := sql.Open("postgres", ownerDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer offlineDB.Close()
	auditTx, err := offlineDB.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer auditTx.Rollback()
	if _, err = auditTx.Exec("SELECT set_config('grow.tenant_id',$1,true)", tenantA); err != nil {
		t.Fatal(err)
	}
	var events int
	if err = auditTx.QueryRow("SELECT count(*) FROM grow_private.audit_events WHERE event_id=$1 AND action='tenant.rename' AND actor_subject='ci-owner' AND revision=2", request).Scan(&events); err != nil || events != 1 {
		t.Fatalf("atomic audit/replay evidence: %d %v", events, err)
	}
	if err = auditTx.Commit(); err != nil {
		t.Fatal(err)
	}
	post(mux, owner, "administration", map[string]any{"operation": "rename_tenant", "label": "Stale tenant", "revision": 1}, 403)
	fac := create(mux, owner, "FACILITY", "", "", "Facility A", 204)
	fac2 := create(mux, owner, "FACILITY", "", "", "Facility A2", 204)
	room := create(mux, owner, "ROOM", fac, "", "Room A", 204)
	zone := create(mux, owner, "ZONE", room, fac, "Zone A", 204)
	zone2 := create(mux, owner, "ZONE", room, fac, "Zone A2", 204)
	foreignFac := create(otherMux, other, "FACILITY", "", "", "Foreign facility", 204)
	foreignRoom := create(otherMux, other, "ROOM", foreignFac, "", "Foreign room", 204)
	foreignZone := create(otherMux, other, "ZONE", foreignRoom, foreignFac, "Foreign zone", 204)
	create(mux, owner, "ROOM", foreignFac, "", "Denied room", 403)
	create(mux, owner, "ZONE", foreignRoom, foreignFac, "Denied zone", 403)
	create(mux, owner, "ZONE", room, fac2, "Wrong facility", 403)
	rename(mux, owner, "ZONE", foreignZone, foreignFac, 1, 403)
	rename(mux, owner, "ROOM", room, "", 1, 204)
	rename(mux, owner, "ROOM", room, "", 1, 403)
	if page := read(mux, owner, "facilities", 200); !strings.Contains(page, room) || !strings.Contains(page, zone) || strings.Contains(page, foreignFac) {
		t.Fatal("hierarchy projection missing or cross-tenant")
	}
	admin("invite", "ci-zone", 0, "TECHNICIAN", foreignFac, foreignZone, 403)
	admin("invite", "ci-zone", 0, "OWNER", fac, "", 403)
	admin("invite", "ci-zone", 0, "TECHNICIAN", "", zone, 403)
	admin("invite", "ci-owner", 0, "OWNER", "", "", 403)
	for _, m := range []struct {
		subject, role, facility, zone string
	}{
		{"ci-manager", "MANAGER", fac, ""},
		{"ci-zone", "TECHNICIAN", fac, zone},
		{"ci-reviewer", "REVIEWER", fac, zone},
		{"ci-maintainer", "MAINTAINER", "", ""},
		{"ci-second", "OWNER", "", ""},
	} {
		admin("invite", m.subject, 0, m.role, m.facility, m.zone, 204)
		admin("invite", m.subject, 0, m.role, m.facility, m.zone, 403)
		admin("activate", m.subject, 1, "", "", "", 403)
		offline("enroll", tenantA, m.subject, ownerDSN, true)
		offline("enroll", tenantA, m.subject, ownerDSN, false)
		admin("activate", m.subject, 1, "", "", "", 204)
	}
	for _, m := range []struct {
		subject, role string
	}{
		{"ci-manager", "MANAGER"}, {"ci-zone", "TECHNICIAN"},
		{"ci-reviewer", "REVIEWER"}, {"ci-maintainer", "MAINTAINER"},
	} {
		t.Run(m.role, func(t *testing.T) {
			c, mm := makeSession(t, db, m.subject, tenantA)
			read(mm, c, "administration", 403)
			post(mm, c, "administration", map[string]any{"operation": "invite", "subjectId": "forged", "role": "OWNER"}, 403)
			if m.role == "MANAGER" {
				create(mm, c, "ROOM", fac, "", "Manager room", 204)
				create(mm, c, "ROOM", fac2, "", "Forbidden manager room", 403)
				create(mm, c, "FACILITY", "", "", "Forbidden facility", 403)
				rename(mm, c, "ZONE", zone, fac, 1, 204)
			} else {
				create(mm, c, "ROOM", fac, "", "Forbidden room", 403)
			}
			if m.role == "MAINTAINER" {
				read(mm, c, "facilities", 403)
			} else {
				body := read(mm, c, "facilities", 200)
				if strings.Contains(body, foreignFac) || strings.Contains(body, fac2) {
					t.Fatal("scope leaked")
				}
				if m.role != "MANAGER" && strings.Contains(body, zone2) {
					t.Fatal("zone scope leaked")
				}
			}
		})
	}
	if body := read(mux, owner, "administration", 200); !strings.Contains(body, "Renamed tenant") || !strings.Contains(body, "ci-manager") || strings.Contains(body, "ci-other") {
		t.Fatal("owner projection missing or cross-tenant")
	}
	manager, managerMux := makeSession(t, db, "ci-manager", tenantA)
	admin("delegate", "ci-manager", 2, "MANAGER", fac, zone, 204)
	read(managerMux, manager, "facilities", 401)
	manager, managerMux = makeSession(t, db, "ci-manager", tenantA)
	rename(managerMux, manager, "ZONE", zone, fac, 2, 204)
	rename(managerMux, manager, "ZONE", zone2, fac, 1, 403)
	rename(managerMux, manager, "ROOM", room, "", 2, 403)
	admin("suspend", "ci-manager", 3, "", "", "", 204)
	read(managerMux, manager, "facilities", 401)
	admin("activate", "ci-manager", 4, "", "", "", 204)
	manager, managerMux = makeSession(t, db, "ci-manager", tenantA)
	admin("revoke", "ci-manager", 5, "", "", "", 204)
	read(managerMux, manager, "facilities", 401)
	admin("activate", "ci-manager", 6, "", "", "", 403)
	admin("delegate", "ci-manager", 6, "OWNER", "", "", 403)
	admin("suspend", "ci-owner", 1, "", "", "", 403)
	// Both owners try to revoke one another; tenant serialization must retain one.
	second, secondMux := makeSession(t, db, "ci-second", tenantA)
	var wg sync.WaitGroup
	statuses := make(chan int, 2)
	type ownerChange struct {
		m        *http.ServeMux
		c        *http.Cookie
		target   string
		revision int
	}
	for _, x := range []ownerChange{
		{mux, owner, "ci-second", 2},
		{secondMux, second, "ci-owner", 1},
	} {
		wg.Add(1)
		go func(x ownerChange) {
			defer wg.Done()
			w := api(t, x.m, x.c, "POST", "/v1/private/action/administration", map[string]any{"operation": "revoke",
				"subjectId": x.target, "revision": x.revision, "requestId": requestID(t)}, true)
			statuses <- w.Code
		}(x)
	}
	wg.Wait()
	close(statuses)
	successes := 0
	for status := range statuses {
		if status == 204 {
			successes++
		} else if status != 401 && status != 403 {
			t.Fatalf("unexpected concurrent response %d", status)
		}
	}
	if successes != 1 {
		t.Fatalf("concurrent owner changes: %d successes", successes)
	}
	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err = tx.Exec("SELECT set_config('grow.tenant_id',$1,true)", tenantA); err != nil {
		t.Fatal(err)
	}
	var owners int
	if err = tx.QueryRow("SELECT count(*) FROM grow_private.memberships WHERE role='OWNER' AND state='ACTIVE' AND facility_id IS NULL AND zone_id IS NULL").Scan(&owners); err != nil || owners != 1 {
		t.Fatalf("last owner invariant: %d %v", owners, err)
	}
	if _, err = tx.Exec("UPDATE grow_private.memberships SET role='OWNER'"); err == nil {
		t.Fatal("direct membership grant widened")
	}
	fmt.Println("GROW-R05 onboarding, role matrix, scope, revisions, session retirement and concurrent last owner PASS")
}

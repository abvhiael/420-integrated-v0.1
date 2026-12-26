//go:build grow_integration

package dashboard

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/420integrated/420-integrated/grow/storage"
	"github.com/420integrated/420-integrated/grow/telemetry"
)

func TestR07AuthenticatedObservations(t *testing.T) {
	db := integrationDB(t)
	if err := storage.VerifyRuntime(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	owner, mux := makeSession(t, db, "ci-owner", tenantA)
	tech, _ := makeSession(t, db, "ci-zone", tenantA)
	reviewer, _ := makeSession(t, db, "ci-reviewer", tenantA)
	other, _ := makeSession(t, db, "ci-other", tenantB)
	admin, err := sql.Open("postgres", os.Getenv("GROW_MIGRATION_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	equipmentID := requestID(t)
	if _, err := admin.Exec(`INSERT INTO grow_private.equipment(tenant_id,facility_id,zone_id,device_id,device_type,safe_minimum,safe_maximum)
VALUES($1,$2,$3,$4,'Simulated monitor',-50,100)`, tenantA, facilityA, zoneA, equipmentID); err != nil {
		t.Fatal(err)
	}
	post := func(c *http.Cookie, body map[string]any, want int) string {
		t.Helper()
		id := requestID(t)
		body["requestId"] = id
		w := api(t, mux, c, "POST", "/v1/private/action/environment", body, true)
		if w.Code != want {
			t.Fatalf("environment %v got %d want %d: %s", body, w.Code, want, w.Body.String())
		}
		return id
	}
	read := func(c *http.Cookie, path string, want int) string {
		t.Helper()
		w := api(t, mux, c, "GET", "/v1/private/dashboard/"+path, nil, false)
		if w.Code != want {
			t.Fatalf("read %s got %d want %d: %s", path, w.Code, want, w.Body.String())
		}
		return w.Body.String()
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	reg := func(c *http.Cookie, zone, key, device string, want int) string {
		return post(c, map[string]any{"operation": "register", "facilityId": facilityA, "zoneId": zone, "sourceId": device,
			"label": "Simulated temperature", "kind": "temperature", "unit": "C", "publicKey": key, "reason": "simulated calibration record",
			"calibratedAt": now.Add(-time.Hour).Format(time.RFC3339Nano), "calibrationDueAt": now.Add(time.Hour).Format(time.RFC3339Nano), "intervalSeconds": 10}, want)
	}
	sid := reg(owner, zoneA, hex.EncodeToString(pub), equipmentID, 204)
	reg(tech, zoneA, hex.EncodeToString(pub), "", 403)
	reg(reviewer, zoneA, hex.EncodeToString(pub), "", 403)
	reg(other, zoneA, hex.EncodeToString(pub), "", 403)
	reg(owner, zoneA, hex.EncodeToString(pub), "", 403)
	reg(owner, zoneB, strings.Repeat("01", 32), equipmentID, 403)
	if body := read(owner, "environment", 200); !strings.Contains(body, sid) || !strings.Contains(body, "NO_OBSERVATION") || strings.Contains(body, hex.EncodeToString(pub)) {
		t.Fatalf("registry projection missing or leaks credential: %s", body)
	}
	if body := read(owner, "equipment", 200); !strings.Contains(body, "NO_OBSERVATION") {
		t.Fatalf("initial equipment state: %s", body)
	}
	read(owner, "equipment?deviceId="+equipmentID, 503)
	read(reviewer, "equipment", 403)
	if strings.Contains(read(other, "environment", 200), sid) {
		t.Fatal("cross tenant sensor disclosed")
	}

	server := httptest.NewUnstartedServer(mux)
	server.TLS = &tls.Config{MinVersion: tls.VersionTLS13}
	server.StartTLS()
	defer server.Close()
	transport := server.Client().Transport.(*http.Transport)
	transport.TLSClientConfig.MinVersion = tls.VersionTLS13
	send := func(p telemetry.DevicePacket, want int) {
		t.Helper()
		raw, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := server.Client().Post(server.URL+"/v1/private/telemetry/ingest", "application/json", bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("signed seq %d got %d want %d", p.Sequence, resp.StatusCode, want)
		}
	}
	sign := func(p telemetry.DevicePacket, key ed25519.PrivateKey) telemetry.DevicePacket {
		t.Helper()
		payload, err := telemetry.SigningPayload(p)
		if err != nil {
			t.Fatal(err)
		}
		p.Signature = base64.RawURLEncoding.EncodeToString(ed25519.Sign(key, payload))
		return p
	}
	p := telemetry.DevicePacket{TenantID: tenantA, FacilityID: facilityA, ZoneID: zoneA, SensorID: sid,
		ObservationID: requestID(t), Sequence: 1, Kind: "temperature", Unit: "C", Value: 21.25, MeasuredAt: now.Format(time.RFC3339Nano)}
	p = sign(p, priv)
	send(p, 204)
	send(p, 403)
	replay := p
	replay.ObservationID = requestID(t)
	send(sign(replay, priv), 403)
	replay.Sequence = 2
	replay.MeasuredAt = now.Add(time.Microsecond).Format(time.RFC3339Nano)
	replay = sign(replay, priv)
	tampered := replay
	tampered.Value = 24
	send(tampered, 403)
	_, rogue, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	send(sign(replay, rogue), 403)
	wrong := replay
	wrong.ZoneID = zoneB
	send(sign(wrong, priv), 403)
	wrong = replay
	wrong.TenantID = tenantB
	send(sign(wrong, priv), 403)
	wrong = replay
	wrong.Value = 1000
	send(sign(wrong, priv), 403)
	wrong = replay
	wrong.MeasuredAt = now.Add(time.Hour).Format(time.RFC3339Nano)
	send(sign(wrong, priv), 403)
	wrong = replay
	wrong.MeasuredAt = now.Add(-time.Minute).Format(time.RFC3339Nano)
	send(sign(wrong, priv), 403)
	var wg sync.WaitGroup
	codes := make(chan int, 2)
	raw, _ := json.Marshal(replay)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			response, e := server.Client().Post(server.URL+"/v1/private/telemetry/ingest", "application/json", bytes.NewReader(raw))
			if e != nil {
				codes <- 0
				return
			}
			response.Body.Close()
			codes <- response.StatusCode
		}()
	}
	wg.Wait()
	close(codes)
	accepted := 0
	for code := range codes {
		if code == 204 {
			accepted++
		} else if code != 403 {
			t.Fatal("unexpected concurrent ingestion result", code)
		}
	}
	if accepted != 1 {
		t.Fatal("concurrent replay accepted")
	}
	if body := read(tech, "equipment?deviceId="+equipmentID, 200); !strings.Contains(body, "21.25 C") || !strings.Contains(body, "OBSERVATION_FRESH") {
		t.Fatalf("real adapter failed: %s", body)
	}
	q := url.Values{"facilityId": {facilityA}, "zoneId": {zoneA}, "kind": {"temperature"}, "from": {now.Add(-time.Second).Format(time.RFC3339Nano)}, "to": {now.Add(time.Second).Format(time.RFC3339Nano)}}
	if body := read(reviewer, "environment?"+q.Encode(), 200); !strings.Contains(body, p.ObservationID) || !strings.Contains(body, "device-ed25519") {
		t.Fatalf("signed history missing: %s", body)
	}
	q.Set("zoneId", zoneB)
	read(tech, "environment?"+q.Encode(), 503)
	post(tech, map[string]any{"operation": "record", "facilityId": facilityA, "zoneId": zoneA, "label": "manual check",
		"kind": "temperature", "unit": "C", "amount": -1.0, "occurredAt": now.Format(time.RFC3339Nano)}, 204)
	post(reviewer, map[string]any{"operation": "record", "facilityId": facilityA, "zoneId": zoneA, "label": "denied", "kind": "temperature", "unit": "C", "amount": 1}, 403)
	var count int
	if err := admin.QueryRow("SELECT count(*) FROM grow_private.observations WHERE tenant_id=$1 AND registered_sensor_id=$2", tenantA, sid).Scan(&count); err != nil || count != 2 {
		t.Fatalf("durable replay count %d %v", count, err)
	}
	var actor, source string
	if err := admin.QueryRow("SELECT actor_subject,source FROM grow_private.observations WHERE tenant_id=$1 AND sensor_id='manual:manual check'", tenantA).Scan(&actor, &source); err != nil || actor != "ci-zone" || source != "manual" {
		t.Fatalf("manual provenance %s %s %v", actor, source, err)
	}
	if _, err := admin.Exec("UPDATE grow_private.observations SET reading=99 WHERE tenant_id=$1 AND registered_sensor_id=$2", tenantA, sid); err == nil {
		t.Fatal("signed observation mutable")
	}
	// Simulate elapsed time without sleeping or accepting fabricated new data.
	if _, err := admin.Exec("UPDATE grow_private.sensor_registry SET last_received_at=clock_timestamp()-interval '31 seconds' WHERE tenant_id=$1 AND sensor_id=$2", tenantA, sid); err != nil {
		t.Fatal(err)
	}
	if body := read(owner, "equipment", 200); !strings.Contains(body, "DISCONNECTED") {
		t.Fatalf("disconnection not surfaced: %s", body)
	}
	read(owner, "equipment?deviceId="+equipmentID, 503)
	third := replay
	third.Sequence = 3
	third.ObservationID = requestID(t)
	third.MeasuredAt = time.Now().UTC().Truncate(time.Microsecond).Add(time.Microsecond).Format(time.RFC3339Nano)
	send(sign(third, priv), 204)
	read(owner, "equipment?deviceId="+equipmentID, 200)
	// Expiry is evaluated independently of heartbeat freshness.
	if _, err := admin.Exec("UPDATE grow_private.sensor_registry SET calibration_due_at=clock_timestamp()-interval '1 second' WHERE tenant_id=$1 AND sensor_id=$2", tenantA, sid); err != nil {
		t.Fatal(err)
	}
	if body := read(owner, "equipment", 200); !strings.Contains(body, "CALIBRATION_EXPIRED") {
		t.Fatalf("expired calibration not surfaced: %s", body)
	}
	read(owner, "equipment?deviceId="+equipmentID, 503)
	third.Sequence++
	third.ObservationID = requestID(t)
	third.MeasuredAt = time.Now().UTC().Truncate(time.Microsecond).Add(2 * time.Microsecond).Format(time.RFC3339Nano)
	send(sign(third, priv), 403)
	post(tech, map[string]any{"operation": "revoke", "id": sid}, 403)
	post(owner, map[string]any{"operation": "revoke", "id": sid}, 204)
	send(sign(third, priv), 403)
	if body := read(owner, "environment", 200); !strings.Contains(body, "REVOKED") {
		t.Fatalf("revocation not surfaced: %s", body)
	}
	for _, op := range []string{"dispatch", "control", "set_target"} {
		w := api(t, mux, owner, "POST", "/v1/private/action/equipment", map[string]any{"operation": op, "requestId": requestID(t)}, true)
		if w.Code != 403 {
			t.Fatal("actuation path admitted", op, w.Code)
		}
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec("SELECT set_config('grow.tenant_id',$1,true)", tenantA); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec("UPDATE grow_private.sensor_registry SET last_sequence=0 WHERE sensor_id=$1", sid); err == nil {
		t.Fatal("runtime may directly manipulate sequence")
	}
}

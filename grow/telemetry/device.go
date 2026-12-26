package telemetry

import (
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/420integrated/420-integrated/grow/security"
)

var canonicalUUID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type Sensor struct {
	TenantID, FacilityID, ZoneID, ID, EquipmentID string
	Label, Kind, Unit, CalibrationReference       string
	PublicKey                                     ed25519.PublicKey
	CalibratedAt, CalibrationDueAt                time.Time
	IntervalSeconds                               int
}

type DevicePacket struct {
	TenantID      string  `json:"tenantId"`
	FacilityID    string  `json:"facilityId"`
	ZoneID        string  `json:"zoneId"`
	SensorID      string  `json:"sensorId"`
	ObservationID string  `json:"observationId"`
	Sequence      int64   `json:"sequence"`
	Kind          string  `json:"kind"`
	Unit          string  `json:"unit"`
	Value         float64 `json:"value"`
	MeasuredAt    string  `json:"measuredAt"`
	Signature     string  `json:"signature"`
}

type DeviceStore interface {
	SensorKey(context.Context, string, string) (ed25519.PublicKey, error)
	RecordSigned(context.Context, DevicePacket, time.Time, ed25519.PublicKey, []byte) error
}

func (p DevicePacket) timestamp() (time.Time, error) {
	t, err := time.Parse(time.RFC3339Nano, p.MeasuredAt)
	if err != nil || t.Nanosecond()%1000 != 0 || p.MeasuredAt != t.UTC().Format(time.RFC3339Nano) {
		return time.Time{}, ErrInvalid
	}
	return t.UTC(), nil
}

// SigningPayload specifies a cross-language, domain-separated representation.
// All identifiers are canonical lowercase UUIDs, times are canonical UTC
// RFC3339 at microsecond precision, and the value is IEEE754 binary64 hex.
func SigningPayload(p DevicePacket) ([]byte, error) {
	for _, id := range []string{p.TenantID, p.FacilityID, p.ZoneID, p.SensorID, p.ObservationID} {
		if !canonicalUUID.MatchString(id) {
			return nil, ErrInvalid
		}
	}
	stamp, err := p.timestamp()
	if err != nil || p.Sequence < 1 || allowedUnits[p.Kind] == "" || allowedUnits[p.Kind] != p.Unit ||
		math.IsNaN(p.Value) || math.IsInf(p.Value, 0) || (p.Value == 0 && math.Signbit(p.Value)) {
		return nil, ErrInvalid
	}
	return []byte(fmt.Sprintf("420Grow-observation-v1\n%s\n%s\n%s\n%s\n%s\n%d\n%s\n%s\n%016x\n%s\n",
		p.TenantID, p.FacilityID, p.ZoneID, p.SensorID, p.ObservationID, p.Sequence, p.Kind, p.Unit, math.Float64bits(p.Value), stamp.Format(time.RFC3339Nano))), nil
}

func IngestDevice(ctx context.Context, store DeviceStore, p DevicePacket, now time.Time) error {
	if store == nil {
		return ErrDenied
	}
	payload, err := SigningPayload(p)
	stamp, _ := p.timestamp()
	if err != nil || !validate(Reading{TenantID: p.TenantID, FacilityID: p.FacilityID, ZoneID: p.ZoneID,
		ObservationID: p.ObservationID, SensorID: p.SensorID, Kind: p.Kind, Unit: p.Unit, Value: p.Value,
		Source: "device-ed25519", MeasuredAt: stamp}, now) || stamp.After(now.Add(30*time.Second)) || stamp.Before(now.Add(-3*time.Hour)) {
		return ErrInvalid
	}
	signature, err := base64.RawURLEncoding.Strict().DecodeString(p.Signature)
	if err != nil || len(signature) != ed25519.SignatureSize {
		return ErrDenied
	}
	key, err := store.SensorKey(ctx, p.TenantID, p.SensorID)
	if err != nil || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, payload, signature) {
		return ErrDenied
	}
	return store.RecordSigned(ctx, p, stamp, key, signature)
}

func (s SQLStore) Register(ctx context.Context, scope Scope, sensor Sensor, now time.Time) error {
	if scope.TenantID != sensor.TenantID || !authorized(scope, sensor.FacilityID, sensor.ZoneID, security.FacilityManage) {
		return ErrDenied
	}
	if !canonicalUUID.MatchString(sensor.ID) || !canonicalUUID.MatchString(sensor.FacilityID) || !canonicalUUID.MatchString(sensor.ZoneID) ||
		(sensor.EquipmentID != "" && !canonicalUUID.MatchString(sensor.EquipmentID)) ||
		len(sensor.Label) < 1 || len(sensor.Label) > 160 || strings.TrimSpace(sensor.Label) != sensor.Label ||
		allowedUnits[sensor.Kind] == "" || allowedUnits[sensor.Kind] != sensor.Unit ||
		len(sensor.PublicKey) != ed25519.PublicKeySize || len(sensor.CalibrationReference) < 1 || len(sensor.CalibrationReference) > 160 ||
		sensor.CalibratedAt.IsZero() || sensor.CalibratedAt.After(now) || !sensor.CalibrationDueAt.After(now) ||
		sensor.CalibrationDueAt.After(sensor.CalibratedAt.AddDate(2, 0, 0)) || sensor.IntervalSeconds < 10 || sensor.IntervalSeconds > 3600 {
		return ErrInvalid
	}
	return s.changeSensor(ctx, scope, "register", sensor)
}

func (s SQLStore) RevokeSensor(ctx context.Context, scope Scope, id string) error {
	if !canonicalUUID.MatchString(id) || !scope.Principal.Authenticated || scope.Principal.SubjectID != scope.Membership.SubjectID ||
		scope.TenantID == "" || scope.TenantID != scope.Membership.TenantID || scope.Membership.State != security.Active ||
		(scope.Membership.Role != security.Owner && scope.Membership.Role != security.Manager) {
		return ErrDenied
	}
	return s.changeSensor(ctx, scope, "revoke", Sensor{ID: id})
}

func DecodePublicKey(value string) (ed25519.PublicKey, error) {
	b, err := hex.DecodeString(value)
	if err != nil || len(b) != ed25519.PublicKeySize || hex.EncodeToString(b) != value {
		return nil, ErrInvalid
	}
	return ed25519.PublicKey(b), nil
}

// DeviceHandler is independent of browser sessions. It accepts authenticated
// signed observations only, on native TLS 1.3; no cookie, browser origin,
// command, acknowledgement of actuation, or credential issuance is supported.
type DeviceHandler struct{ Store DeviceStore }

func (h DeviceHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Method != http.MethodPost {
		http.Error(w, "method denied", http.StatusMethodNotAllowed)
		return
	}
	if r.TLS == nil || r.TLS.Version != tls.VersionTLS13 || r.URL.RawQuery != "" ||
		len(r.Header.Values("Origin")) != 0 || len(r.Header.Values("Cookie")) != 0 ||
		r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "device request denied", http.StatusForbidden)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	p, err := decodeDevicePacket(decoder)
	if err != nil {
		http.Error(w, "invalid device request", http.StatusBadRequest)
		return
	}
	if err := IngestDevice(r.Context(), h.Store, p, time.Now().UTC()); err != nil {
		http.Error(w, "observation rejected", http.StatusForbidden)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Every signed field must be present exactly once; null, unknown or duplicate
// fields cannot silently acquire a zero value or a different interpretation.
func decodeDevicePacket(decoder *json.Decoder) (DevicePacket, error) {
	var p DevicePacket
	token, err := decoder.Token()
	if err != nil || token != json.Delim('{') {
		return p, ErrInvalid
	}
	fields := map[string]json.RawMessage{}
	for decoder.More() {
		token, err = decoder.Token()
		key, ok := token.(string)
		if err != nil || !ok || fields[key] != nil {
			return p, ErrInvalid
		}
		var raw json.RawMessage
		if decoder.Decode(&raw) != nil || string(raw) == "null" {
			return p, ErrInvalid
		}
		fields[key] = raw
	}
	token, err = decoder.Token()
	if err != nil || token != json.Delim('}') || decoder.Decode(new(any)) != io.EOF || len(fields) != 11 {
		return p, ErrInvalid
	}
	for _, key := range []string{"tenantId", "facilityId", "zoneId", "sensorId", "observationId", "sequence", "kind", "unit", "value", "measuredAt", "signature"} {
		if fields[key] == nil {
			return p, ErrInvalid
		}
	}
	raw, err := json.Marshal(fields)
	if err != nil || json.Unmarshal(raw, &p) != nil {
		return p, ErrInvalid
	}
	return p, nil
}

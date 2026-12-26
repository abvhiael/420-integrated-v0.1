package telemetry

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
	"time"
)

type signedFixture struct {
	key   ed25519.PublicKey
	calls int
}

func (f *signedFixture) SensorKey(context.Context, string, string) (ed25519.PublicKey, error) {
	return f.key, nil
}
func (f *signedFixture) RecordSigned(_ context.Context, _ DevicePacket, _ time.Time, _ ed25519.PublicKey, _ []byte) error {
	f.calls++
	return nil
}

func TestSignedDeviceCanonicalPacket(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	packet := DevicePacket{TenantID: "aaaaaaaa-1111-4111-8111-111111111111", FacilityID: "aaaaaaaa-3333-4333-8333-333333333333",
		ZoneID: "aaaaaaaa-4444-4444-8444-444444444444", SensorID: "aaaaaaaa-7777-4777-8777-777777777777",
		ObservationID: "aaaaaaaa-8888-4888-8888-888888888888", Sequence: 1, Kind: "temperature", Unit: "C", Value: -1.25, MeasuredAt: now.Format(time.RFC3339Nano)}
	payload, err := SigningPayload(packet)
	if err != nil {
		t.Fatal(err)
	}
	packet.Signature = base64.RawURLEncoding.EncodeToString(ed25519.Sign(priv, payload))
	store := &signedFixture{key: pub}
	if err = IngestDevice(context.Background(), store, packet, now); err != nil || store.calls != 1 {
		t.Fatalf("signed packet rejected: %v", err)
	}
	for _, change := range []func(*DevicePacket){
		func(p *DevicePacket) { p.Value = 2 },
		func(p *DevicePacket) { p.Sequence++ },
		func(p *DevicePacket) { p.Unit = "F" },
		func(p *DevicePacket) { p.TenantID = "bbbbbbbb-2222-4222-8222-222222222222" },
		func(p *DevicePacket) { p.MeasuredAt = now.Add(time.Minute).Format(time.RFC3339Nano) },
		func(p *DevicePacket) { p.Value = math.Inf(1) },
		func(p *DevicePacket) { p.Value = math.Copysign(0, -1) },
		func(p *DevicePacket) { p.Signature = "invalid" },
	} {
		bad := packet
		change(&bad)
		if err = IngestDevice(context.Background(), store, bad, now); err == nil || store.calls != 1 {
			t.Fatal("modified packet accepted")
		}
	}
	raw, _ := json.Marshal(packet)
	if _, err := decodeDevicePacket(json.NewDecoder(strings.NewReader(string(raw)))); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		strings.Replace(string(raw), `"value":-1.25,`, "", 1),
		strings.Replace(string(raw), `"value":-1.25`, `"value":null`, 1),
		strings.Replace(string(raw), `"value":-1.25`, `"value":-1.25,"value":-1.25`, 1),
		strings.Replace(string(raw), `"value":-1.25`, `"command":"SET_TARGET"`, 1),
		string(raw) + "{}",
	} {
		if _, err := decodeDevicePacket(json.NewDecoder(strings.NewReader(bad))); !errors.Is(err, ErrInvalid) {
			t.Fatal("malformed packet accepted", bad, err)
		}
	}
}

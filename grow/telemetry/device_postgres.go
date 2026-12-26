package telemetry

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"time"
)

func (s SQLStore) changeSensor(ctx context.Context, scope Scope, op string, sensor Sensor) error {
	return s.withinTenant(ctx, scope.TenantID, func(tx *sql.Tx) error {
		var accepted bool
		var calibrated, due any
		if op == "register" {
			calibrated, due = sensor.CalibratedAt, sensor.CalibrationDueAt
		}
		return tx.QueryRowContext(ctx, `SELECT grow_private.sensor_change(
$1,$2,$3::uuid,NULLIF($4,'')::uuid,NULLIF($5,'')::uuid,NULLIF($6,'')::uuid,$7,$8,$9,$10,$11,$12,$13,$14)`,
			op, scope.Principal.SubjectID, sensor.ID, sensor.FacilityID, sensor.ZoneID, sensor.EquipmentID,
			sensor.Label, sensor.Kind, sensor.Unit, []byte(sensor.PublicKey), sensor.CalibrationReference,
			calibrated, due, sensor.IntervalSeconds).Scan(&accepted)
	})
}

func (s SQLStore) SensorKey(ctx context.Context, tenant, sensor string) (ed25519.PublicKey, error) {
	var key []byte
	err := s.withinTenant(ctx, tenant, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, `SELECT public_key FROM grow_private.sensor_registry
WHERE tenant_id=$1::uuid AND sensor_id=$2::uuid AND revoked_at IS NULL`, tenant, sensor).Scan(&key)
	})
	if err != nil {
		return nil, ErrDenied
	}
	return ed25519.PublicKey(key), nil
}

func (s SQLStore) RecordSigned(ctx context.Context, p DevicePacket, measured time.Time, key ed25519.PublicKey, signature []byte) error {
	// Re-verify at the actual SQL write adapter as well as the HTTP boundary.
	payload, err := SigningPayload(p)
	stamp, stampErr := p.timestamp()
	if err != nil || stampErr != nil || !stamp.Equal(measured) || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, payload, signature) {
		return ErrDenied
	}
	return s.withinTenant(ctx, p.TenantID, func(tx *sql.Tx) error {
		var accepted bool
		return tx.QueryRowContext(ctx, `SELECT grow_private.record_signed_observation(
$1::uuid,$2::uuid,$3::uuid,$4::uuid,$5,$6,$7,$8,$9,$10,$11)`,
			p.SensorID, p.ObservationID, p.FacilityID, p.ZoneID, p.Sequence, p.Kind, p.Unit, p.Value, measured, []byte(key), signature).Scan(&accepted)
	})
}

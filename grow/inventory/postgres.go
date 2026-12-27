package inventory

import (
	"context"
	"database/sql"
	"errors"
)

type SQLStore struct{ DB *sql.DB }

func (s SQLStore) transaction(ctx context.Context, tenant string, callback func(*sql.Tx) error) error {
	if s.DB == nil || tenant == "" {
		return ErrDenied
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "SELECT set_config('grow.tenant_id',$1,true)", tenant); err != nil {
		return err
	}
	if err = callback(tx); err != nil {
		return err
	}
	return tx.Commit()
}
func (s SQLStore) Create(ctx context.Context, l Lot, actor string) error {
	if l.Kind == "HARVEST" || l.HarvestID != "" {
		return ErrInvalid
	}
	return s.transaction(ctx, l.TenantID, func(tx *sql.Tx) error {
		var accepted bool
		return tx.QueryRowContext(ctx, `SELECT grow_private.inventory_change('create',$1,$2::uuid,$2::uuid,$3::uuid,$4::uuid,$5,$6,$7,$8,'','creation','','',NULL)`,
			actor, l.ID, l.FacilityID, l.ZoneID, l.Kind, l.Unit, l.Label, l.Opening).Scan(&accepted)
	})
}
func (s SQLStore) Apply(ctx context.Context, e Entry) error {
	return s.transaction(ctx, e.TenantID, func(tx *sql.Tx) error {
		var accepted bool
		return tx.QueryRowContext(ctx, `SELECT grow_private.inventory_change('adjust',$1,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6,'','',$7,$8,$9,$10,$11,$12)`,
			e.Actor, e.ID, e.LotID, e.FacilityID, e.ZoneID, e.Kind, e.Quantity, e.Reason, e.Source, e.IdempotencyKey, e.ReferenceID, e.OccurredAt).Scan(&accepted)
	})
}
func (s SQLStore) Snapshot(ctx context.Context, tenant, facility, zone, lot string, limit int) (Snapshot, error) {
	var result Snapshot
	if s.DB == nil || tenant == "" {
		return result, ErrDenied
	}
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "SELECT set_config('grow.tenant_id',$1,true)", tenant); err != nil {
		return result, err
	}
	err = func() error {
		err := tx.QueryRowContext(ctx, `SELECT l.tenant_id::text,l.lot_id::text,l.facility_id::text,l.zone_id::text,
l.kind,l.unit,l.label,coalesce(l.harvest_id::text,''),l.balance::float8,l.created_at,l.created_by,l.balance::text,
coalesce(h.plant_id::text,''),coalesce(p.cultivar_id::text,''),coalesce(h.weight_grams::text,'')
FROM grow_private.inventory_lots_v2 l LEFT JOIN grow_private.harvest_records h ON h.tenant_id=l.tenant_id AND h.harvest_id=l.harvest_id
LEFT JOIN grow_private.plants p ON p.tenant_id=h.tenant_id AND p.plant_id=h.plant_id
WHERE l.tenant_id=$1::uuid AND l.lot_id=$2::uuid AND l.facility_id=$3::uuid AND l.zone_id=$4::uuid`, tenant, lot, facility, zone).
			Scan(&result.Lot.TenantID, &result.Lot.ID, &result.Lot.FacilityID, &result.Lot.ZoneID,
				&result.Lot.Kind, &result.Lot.Unit, &result.Lot.Label, &result.Lot.HarvestID, &result.Balance, &result.Lot.CreatedAt, &result.Lot.CreatedBy, &result.BalanceText, &result.Lot.PlantID, &result.Lot.CultivarID, &result.Lot.HarvestWeightText)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrDenied
		}
		if err != nil {
			return err
		}
		var correct bool
		err = tx.QueryRowContext(ctx, `SELECT l.balance = COALESCE((
SELECT SUM(CASE WHEN e.kind IN ('ISSUE','CONSUME','ADJUST_OUT','TRANSFER_OUT')
THEN -e.quantity ELSE e.quantity END)
FROM grow_private.inventory_ledger_v2 e
WHERE e.tenant_id=l.tenant_id AND e.lot_id=l.lot_id
),0) FROM grow_private.inventory_lots_v2 l
WHERE l.tenant_id=$1::uuid AND l.lot_id=$2::uuid`, tenant, lot).Scan(&correct)
		if err != nil {
			return err
		}
		if !correct {
			return ErrConflict
		}
		rows, err := tx.QueryContext(ctx, `SELECT tenant_id::text,event_id::text,lot_id::text,facility_id::text,zone_id::text,
kind,quantity::float8,reason,actor_subject,source,idempotency_key,reference_id,occurred_at,quantity::text,recorded_at
FROM grow_private.inventory_ledger_v2
WHERE tenant_id=$1::uuid AND lot_id=$2::uuid AND facility_id=$3::uuid AND zone_id=$4::uuid
ORDER BY occurred_at,event_id LIMIT $5`, tenant, lot, facility, zone, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var e Entry
			if err = rows.Scan(&e.TenantID, &e.ID, &e.LotID, &e.FacilityID, &e.ZoneID, &e.Kind,
				&e.Quantity, &e.Reason, &e.Actor, &e.Source, &e.IdempotencyKey, &e.ReferenceID, &e.OccurredAt, &e.QuantityText, &e.RecordedAt); err != nil {
				return err
			}
			result.Entries = append(result.Entries, e)
		}
		return rows.Err()
	}()
	if err != nil {
		return Snapshot{}, err
	}
	return result, tx.Commit()
}

func (s SQLStore) Transfer(ctx context.Context, from, to Entry) error {
	if from.TenantID != to.TenantID || from.LotID == to.LotID || from.Actor != to.Actor || from.Quantity != to.Quantity ||
		from.ReferenceID != to.ReferenceID || from.Kind != "TRANSFER_OUT" || to.Kind != "TRANSFER_IN" ||
		from.Source != to.Source || from.Reason != to.Reason || !from.OccurredAt.Equal(to.OccurredAt) {
		return ErrInvalid
	}
	return s.transaction(ctx, from.TenantID, func(tx *sql.Tx) error {
		var accepted bool
		return tx.QueryRowContext(ctx, `SELECT grow_private.inventory_transfer($1,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6::uuid,$7::uuid,$8::uuid,$9::uuid,$10,$11,$12,$13,$14,$15,$16)`,
			from.Actor, from.ID, from.LotID, from.FacilityID, from.ZoneID, to.LotID, to.FacilityID, to.ZoneID, to.ID,
			from.Quantity, from.Reason, from.Source, from.IdempotencyKey, to.IdempotencyKey, from.ReferenceID, from.OccurredAt).Scan(&accepted)
	})
}

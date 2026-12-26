package plants

import (
	"context"
	"database/sql"
	"errors"
)

type SQLStore struct{ DB *sql.DB }

func (s SQLStore) transaction(ctx context.Context, tenant string, fn func(*sql.Tx) error) error {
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
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
func (s SQLStore) Get(ctx context.Context, tenant, id string) (Plant, error) {
	var p Plant
	err := s.transaction(ctx, tenant, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, "SELECT tenant_id::text,plant_id::text,facility_id::text,zone_id::text,label,state,revision,coalesce(cultivar_id::text,''),created_by FROM grow_private.plants WHERE tenant_id=$1::uuid AND plant_id=$2::uuid", tenant, id).
			Scan(&p.TenantID, &p.ID, &p.FacilityID, &p.ZoneID, &p.Label, &p.State, &p.Revision, &p.CultivarID, &p.CreatedBy)
	})
	if errors.Is(err, sql.ErrNoRows) {
		return Plant{}, ErrDenied
	}
	return p, err
}

// All lifecycle writes go through the attested database function, which
// rechecks membership and records provenance in the same transaction.
func (s SQLStore) write(ctx context.Context, tenant, op, actor, entity, facility, zone, label, stage, cultivar, parent, relation string, expected int64, description string) (int64, error) {
	var revision int64
	err := s.transaction(ctx, tenant, func(tx *sql.Tx) error {
		return tx.QueryRowContext(ctx, `SELECT grow_private.plant_write(
$1,$2,$3::uuid,NULLIF($4,'')::uuid,NULLIF($5,'')::uuid,$6,$7,NULLIF($8,'')::uuid,NULLIF($9,'')::uuid,$10,$11,$12)`,
			op, actor, entity, facility, zone, label, stage, cultivar, parent, relation, expected, description).Scan(&revision)
	})
	return revision, err
}
func (s SQLStore) Create(ctx context.Context, p Plant) (Plant, error) {
	revision, err := s.write(ctx, p.TenantID, "create", p.CreatedBy, p.ID, p.FacilityID, p.ZoneID, p.Label, string(p.State), p.CultivarID, "", "", 0, "")
	if err != nil {
		return Plant{}, err
	}
	p.Revision = revision
	return p, nil
}
func (s SQLStore) ChangeStage(ctx context.Context, p Plant, expected int64, actor string) (Plant, error) {
	revision, err := s.write(ctx, p.TenantID, "transition", actor, p.ID, "", "", "", string(p.State), "", "", "", expected, "")
	if err != nil {
		return Plant{}, err
	}
	p.Revision = revision
	return p, nil
}
func (s SQLStore) RegisterCultivar(ctx context.Context, c Cultivar) error {
	_, err := s.write(ctx, c.TenantID, "cultivar", c.Actor, c.ID, "", "", c.Name, "", "", "", "", 0, c.Description)
	return err
}
func (s SQLStore) CloneFrom(ctx context.Context, p Plant, parent string) (Plant, error) {
	revision, err := s.write(ctx, p.TenantID, "clone", p.CreatedBy, p.ID, p.FacilityID, p.ZoneID, p.Label, string(Clone), "", parent, "", 0, "")
	if err != nil {
		return Plant{}, err
	}
	p.Revision = revision
	return p, nil
}
func (s SQLStore) Ancestors(ctx context.Context, tenant, id string) ([]string, error) {
	ids := []string{}
	err := s.transaction(ctx, tenant, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `WITH RECURSIVE ancestors(id) AS (
SELECT parent_id FROM grow_private.plant_lineage WHERE tenant_id=$1::uuid AND child_id=$2::uuid
UNION SELECT l.parent_id FROM grow_private.plant_lineage l JOIN ancestors a ON a.id=l.child_id WHERE l.tenant_id=$1::uuid
) SELECT id::text FROM ancestors`, tenant, id)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var value string
			if err = rows.Scan(&value); err != nil {
				return err
			}
			ids = append(ids, value)
		}
		return rows.Err()
	})
	return ids, err
}
func (s SQLStore) Link(ctx context.Context, e Edge) error {
	_, err := s.write(ctx, e.TenantID, "link", e.Actor, e.ChildID, "", "", "", "", "", e.ParentID, e.Relation, 0, "")
	return err
}

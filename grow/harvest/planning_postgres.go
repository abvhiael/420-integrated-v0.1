package harvest

import (
	"context"
	"database/sql"
	"time"
)

func (s SQLStore) SavePlan(ctx context.Context, p Plan) error {
	return s.withinTenant(ctx, p.TenantID, func(tx *sql.Tx) error {
		var accepted bool
		return tx.QueryRowContext(ctx, `SELECT grow_private.save_harvest_plan($1,COALESCE(NULLIF($2,'')::uuid,gen_random_uuid()),$3::uuid,$4::uuid,$5::uuid,$6,$7,$8)`,
			p.Actor, p.RequestID, p.PlantID, p.FacilityID, p.ZoneID, p.Start, p.End, p.Source).Scan(&accepted)
	})
}
func (s SQLStore) Plans(ctx context.Context, tenant, facility, zone string, from, to time.Time, limit int) ([]Plan, error) {
	out := []Plan{}
	err := s.withinTenant(ctx, tenant, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `SELECT tenant_id::text,facility_id::text,zone_id::text,plant_id::text,
 start_at,end_at,actor_subject,source FROM grow_private.harvest_plans p
 WHERE tenant_id=$1::uuid AND facility_id=$2::uuid AND zone_id=$3::uuid
 AND EXISTS(SELECT 1 FROM grow_private.plants x WHERE x.tenant_id=p.tenant_id AND x.plant_id=p.plant_id AND x.state IN ('SEED','CLONE','VEGETATIVE','FLOWERING'))
 AND start_at<$5 AND end_at>$4 ORDER BY start_at,plant_id LIMIT $6`, tenant, facility, zone, from, to, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var p Plan
			if err = rows.Scan(&p.TenantID, &p.FacilityID, &p.ZoneID, &p.PlantID, &p.Start, &p.End, &p.Actor, &p.Source); err != nil {
				return err
			}
			out = append(out, p)
		}
		return rows.Err()
	})
	return out, err
}

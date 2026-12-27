package dashboard

import (
	"bytes"
	"database/sql"
	"encoding/csv"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/420integrated/420-integrated/grow/security"
)

const maxDashboardCSV = 16 * 1024 * 1024
const maxExportRecords = 20000

// Use exact numeric strings and one read-only repeatable-read transaction.
// Never return a truncated CSV as a complete report. Large exports can be
// partitioned into explicitly labelled half-open UTC intervals.
func (a SQLActions) scaledExport(r *http.Request, session Session, section string, in ActionInput, from, to time.Time) (ActionResult, error) {
	if a.DB == nil || !tenantUUID.MatchString(in.FacilityID) || !tenantUUID.MatchString(in.ZoneID) ||
		(!from.IsZero() || !to.IsZero()) && (from.IsZero() || !from.Before(to) || to.Sub(from) > 366*24*time.Hour) {
		return ActionResult{}, ErrPageQuery
	}
	tx, err := a.DB.BeginTx(r.Context(), &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return ActionResult{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(r.Context(), "SELECT set_config('grow.tenant_id',$1,true)", session.TenantID); err != nil {
		return ActionResult{}, err
	}
	var grant security.Grant
	var role string
	grant.TenantID, grant.SubjectID, grant.State = session.TenantID, session.SubjectID, security.Active
	err = tx.QueryRowContext(r.Context(), `SELECT role,coalesce(facility_id::text,''),coalesce(zone_id::text,'')
 FROM grow_private.memberships WHERE tenant_id=$1::uuid AND subject_id=$2 AND state='ACTIVE'`, session.TenantID, session.SubjectID).Scan(&role, &grant.FacilityID, &grant.ZoneID)
	if err != nil {
		return ActionResult{}, err
	}
	grant.Role = security.Role(role)
	if !security.Authorize(security.Principal{Authenticated: true, SubjectID: session.SubjectID}, grant, security.Resource{TenantID: session.TenantID, FacilityID: in.FacilityID, ZoneID: in.ZoneID}, security.AuditExport) {
		return ActionResult{}, ErrPageScope
	}
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	write := func(row []string) error {
		for i, v := range row {
			trim := strings.TrimSpace(v)
			if trim != "" && strings.ContainsRune("=+-@", rune(trim[0])) {
				row[i] = "'" + v
			}
		}
		if err := writer.Write(row); err != nil {
			return err
		}
		writer.Flush()
		if buf.Len() > maxDashboardCSV {
			return errors.New("export byte limit exceeded")
		}
		return writer.Error()
	}
	utc := func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		return t.UTC().Format(time.RFC3339Nano)
	}
	interval := []string{utc(from), utc(to)}
	args := []any{session.TenantID, in.FacilityID, in.ZoneID}
	var query, filename string
	var columns int
	switch section {
	case "harvests":
		if from.IsZero() {
			return ActionResult{}, ErrPageQuery
		}
		filename = "grow-harvest.csv"
		header := []string{"record_type", "harvest_id", "plant_id", "facility_id", "zone_id", "harvested_at_utc", "weight_grams", "source", "actor", "cultivar_id", "inventory_lot_id", "recorded_at_utc", "audit_status", "window_from_utc", "window_to_utc"}
		if err = write(header); err != nil {
			return ActionResult{}, err
		}
		columns = len(header) - 2
		query = `SELECT 'OBSERVED',h.harvest_id::text,h.plant_id::text,h.facility_id::text,h.zone_id::text,
 to_char(h.harvested_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),h.weight_grams::text,h.source,h.actor_subject,coalesce(p.cultivar_id::text,''),l.lot_id::text,
 to_char(h.recorded_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),'INTERNAL_UNVERIFIED'
 FROM grow_private.harvest_records h JOIN grow_private.plants p ON p.tenant_id=h.tenant_id AND p.plant_id=h.plant_id
 JOIN grow_private.inventory_lots_v2 l ON l.tenant_id=h.tenant_id AND l.harvest_id=h.harvest_id
 WHERE h.tenant_id=$1::uuid AND h.facility_id=$2::uuid AND h.zone_id=$3::uuid AND h.harvested_at >= $4 AND h.harvested_at < $5
 ORDER BY h.harvested_at,h.harvest_id LIMIT 20001`
		args = append(args, from, to)
	case "inventory":
		if !tenantUUID.MatchString(in.SourceID) || !containsString([]string{"GENERIC", "CA-SK", "CA-AB", "CA-NS", "CA-ON"}, in.Jurisdiction) {
			return ActionResult{}, ErrPageQuery
		}
		filename = "grow-inventory.csv"
		header := []string{"record_type", "jurisdiction_template", "lot_id", "kind", "unit", "current_balance", "event_id", "event_type", "quantity", "reason", "actor", "source", "occurred_at_utc", "reference_id", "harvest_id", "audit_status", "schema_version", "lot_created_at_utc", "lot_created_by", "plant_id", "cultivar_id", "observed_harvest_grams", "recorded_at_utc", "window_from_utc", "window_to_utc"}
		if err = write(header); err != nil {
			return ActionResult{}, err
		}
		columns = len(header) - 2
		args = append(args, in.SourceID, in.Jurisdiction)
		var correct bool
		var kind, unit, balance, hid, created, creator, pid, cultivar, observed string
		err = tx.QueryRowContext(r.Context(), `SELECT l.kind,l.unit,l.balance::text,coalesce(l.harvest_id::text,''),to_char(l.created_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),l.created_by,
 coalesce(h.plant_id::text,''),coalesce(p.cultivar_id::text,''),coalesce(h.weight_grams::text,''),
 l.balance=coalesce((SELECT sum(CASE WHEN e.kind IN ('ISSUE','CONSUME','ADJUST_OUT','TRANSFER_OUT') THEN -e.quantity ELSE e.quantity END) FROM grow_private.inventory_ledger_v2 e WHERE e.tenant_id=l.tenant_id AND e.lot_id=l.lot_id),0)
 FROM grow_private.inventory_lots_v2 l LEFT JOIN grow_private.harvest_records h ON h.tenant_id=l.tenant_id AND h.harvest_id=l.harvest_id
 LEFT JOIN grow_private.plants p ON p.tenant_id=h.tenant_id AND p.plant_id=h.plant_id
 WHERE l.tenant_id=$1::uuid AND l.facility_id=$2::uuid AND l.zone_id=$3::uuid AND l.lot_id=$4::uuid`, args[:4]...).Scan(&kind, &unit, &balance, &hid, &created, &creator, &pid, &cultivar, &observed, &correct)
		if err != nil || !correct {
			return ActionResult{}, errors.New("inventory unavailable or unreconciled")
		}
		row := []string{"BALANCE", in.Jurisdiction, in.SourceID, kind, unit, balance, "", "", "", "", "", "", "", "", hid, "INTERNAL_UNVERIFIED", "GROW-R09-1", created, creator, pid, cultivar, observed, ""}
		if err = write(append(row, interval...)); err != nil {
			return ActionResult{}, err
		}
		query = `SELECT 'LEDGER',$5::text,l.lot_id::text,l.kind,l.unit,'',e.event_id::text,e.kind,e.quantity::text,e.reason,e.actor_subject,e.source,
 to_char(e.occurred_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),e.reference_id,coalesce(l.harvest_id::text,''),'INTERNAL_UNVERIFIED','GROW-R09-1',
 to_char(l.created_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),l.created_by,coalesce(h.plant_id::text,''),coalesce(p.cultivar_id::text,''),coalesce(h.weight_grams::text,''),
 to_char(e.recorded_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"')
 FROM grow_private.inventory_ledger_v2 e JOIN grow_private.inventory_lots_v2 l ON l.tenant_id=e.tenant_id AND l.lot_id=e.lot_id
 LEFT JOIN grow_private.harvest_records h ON h.tenant_id=l.tenant_id AND h.harvest_id=l.harvest_id LEFT JOIN grow_private.plants p ON p.tenant_id=h.tenant_id AND p.plant_id=h.plant_id
 WHERE e.tenant_id=$1::uuid AND e.facility_id=$2::uuid AND e.zone_id=$3::uuid AND e.lot_id=$4::uuid`
		if !from.IsZero() {
			args = append(args, from, to)
			query += " AND e.occurred_at >= $6 AND e.occurred_at < $7"
		}
		query += " ORDER BY e.occurred_at,e.event_id LIMIT 20001"
	default:
		return ActionResult{}, ErrPageQuery
	}
	rows, err := tx.QueryContext(r.Context(), query, args...)
	if err != nil {
		return ActionResult{}, err
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		count++
		if count > maxExportRecords {
			return ActionResult{}, errors.New("export record limit exceeded")
		}
		row := make([]string, columns)
		dest := make([]any, columns)
		for i := range row {
			dest[i] = &row[i]
		}
		if err = rows.Scan(dest...); err != nil {
			return ActionResult{}, err
		}
		if err = write(append(row, interval...)); err != nil {
			return ActionResult{}, err
		}
	}
	if err = rows.Err(); err != nil {
		return ActionResult{}, err
	}
	if err = rows.Close(); err != nil {
		return ActionResult{}, err
	}
	if err = tx.Commit(); err != nil {
		return ActionResult{}, err
	}
	return ActionResult{CSV: buf.Bytes(), Filename: filename}, nil
}

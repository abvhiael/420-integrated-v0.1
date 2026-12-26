package dashboard

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/420integrated/420-integrated/grow/security"
)

// SQLReader is an app-private read projection. Database permissions must be the
// unprivileged Grow runtime account, with forced tenant row-level security.
type SQLReader struct{ DB *sql.DB }

func sectionQuery(section string) (string, error) {
	const where = " WHERE tenant_id=$1::uuid AND ($2='' OR facility_id=NULLIF($2,'')::uuid) AND ($3='' OR zone_id=NULLIF($3,'')::uuid)"
	switch section {
	case "overview":
		return "SELECT facility_id::text,name,'Private facility', 'ACTIVE' FROM grow_private.facilities WHERE tenant_id=$1::uuid AND ($2='' OR facility_id=NULLIF($2,'')::uuid) ORDER BY facility_id LIMIT 100", nil
	case "facilities":
		return `SELECT id,title,summary,state FROM (
 SELECT facility_id::text id,name title,'Facility ID: '||facility_id::text||' | Revision: '||revision::text summary,'FACILITY' state
 FROM grow_private.facilities WHERE tenant_id=$1::uuid AND ($2='' OR facility_id=NULLIF($2,'')::uuid)
 UNION ALL
 SELECT 'room:'||r.room_id::text,r.name,'Room ID: '||r.room_id::text||' | Facility ID: '||r.facility_id::text||' | Revision: '||r.revision::text,'ROOM'
 FROM grow_private.rooms r WHERE r.tenant_id=$1::uuid AND ($2='' OR r.facility_id=NULLIF($2,'')::uuid)
 AND ($3='' OR EXISTS(SELECT 1 FROM grow_private.zones z WHERE z.tenant_id=r.tenant_id AND z.facility_id=r.facility_id AND z.room_id=r.room_id AND z.zone_id=NULLIF($3,'')::uuid))
 UNION ALL
 SELECT 'zone:'||facility_id::text||':'||zone_id::text,name,'Zone ID: '||zone_id::text||' | Facility ID: '||facility_id::text||' | Room ID: '||coalesce(room_id::text,'Legacy: unassigned')||' | Revision: '||revision::text,'ZONE'
 FROM grow_private.zones WHERE tenant_id=$1::uuid AND ($2='' OR facility_id=NULLIF($2,'')::uuid) AND ($3='' OR zone_id=NULLIF($3,'')::uuid)
 ) hierarchy ORDER BY state,id LIMIT 501`, nil
	case "administration":
		return `SELECT id,title,summary,state FROM (
 SELECT 'tenant:'||tenant_id::text id,name title,'Tenant ID: '||tenant_id::text||' | Jurisdiction: '||jurisdiction||' | Revision: '||revision::text summary,'PRIVATE' state
 FROM grow_private.tenants WHERE tenant_id=$1::uuid
 UNION ALL
 SELECT 'member:'||m.subject_id,left(m.subject_id,160),'Subject: '||m.subject_id||' | Role: '||m.role||' | Facility: '||coalesce(m.facility_id::text,'All')||' | Zone: '||coalesce(m.zone_id::text,'All')||' | Revision: '||m.revision::text||
 ' | Enrollment: '||CASE WHEN EXISTS(SELECT 1 FROM grow_private.dashboard_identities i WHERE i.tenant_id=m.tenant_id AND i.subject_id=m.subject_id AND i.enabled AND i.revoked_at IS NULL)
 AND EXISTS(SELECT 1 FROM grow_private.dashboard_account_bindings b WHERE b.tenant_id=m.tenant_id AND b.subject_id=m.subject_id AND b.enabled AND b.revoked_at IS NULL) THEN 'READY' ELSE 'OPERATOR REQUIRED' END,m.state
 FROM grow_private.memberships m WHERE m.tenant_id=$1::uuid
 ) administration ORDER BY id LIMIT 501`, nil
	case "plants":
		return "SELECT plant_id::text,label,coalesce(cultivar_id::text,'No cultivar assigned'),state FROM grow_private.plants" + where + " ORDER BY plant_id LIMIT 100", nil
	case "environment":
		return "SELECT observation_id::text,kind,reading::text||' '||unit||' at '||measured_at::text,source FROM grow_private.observations" + where + " ORDER BY measured_at DESC,observation_id LIMIT 100", nil
	case "equipment":
		return "SELECT device_id::text,device_type,'Monitored equipment; physical override required','REGISTERED' FROM grow_private.equipment" + where + " ORDER BY device_id LIMIT 100", nil
	case "cultivation":
		return "SELECT event_id::text,metric,amount::text||' '||unit||' at '||occurred_at::text,kind FROM grow_private.cultivation_events" + where + " ORDER BY occurred_at DESC,event_id LIMIT 100", nil
	case "harvests":
		return "SELECT harvest_id::text,'Observed harvest',weight_grams::text||' g dry at '||harvested_at::text,'OBSERVED' FROM grow_private.harvest_records" + where + " ORDER BY harvested_at DESC,harvest_id LIMIT 100", nil
	case "inventory":
		return "SELECT lot_id::text,label,balance::text||' '||unit,kind FROM grow_private.inventory_lots_v2" + where + " ORDER BY lot_id LIMIT 100", nil
	case "advice":
		return "SELECT recommendation_id::text,'Human review required',text,confidence FROM grow_private.ai_recommendations" + where + " ORDER BY created_at DESC,recommendation_id LIMIT 100", nil
	case "notifications":
		return "SELECT event_id::text,kind,'Private provider outbox; acceptance is not delivery',state FROM grow_private.integration_outbox" + where + " ORDER BY created_at DESC,event_id LIMIT 100", nil
	default:
		return "", errors.New("unsupported dashboard section")
	}
}

func (s SQLReader) List(r *http.Request, session Session, section string) ([]Item, error) {
	if s.DB == nil || session.TenantID == "" || session.SubjectID == "" {
		return nil, errors.New("unauthorized dashboard")
	}
	query, err := sectionQuery(section)
	if err != nil {
		return nil, err
	}
	tx, err := s.DB.BeginTx(r.Context(), nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(r.Context(), "SELECT set_config('grow.tenant_id',$1,true)", session.TenantID); err != nil {
		return nil, err
	}
	var role string
	var facility, zone string
	err = tx.QueryRowContext(r.Context(), `SELECT role,coalesce(facility_id::text,''),coalesce(zone_id::text,'')
FROM grow_private.memberships
WHERE tenant_id=$1::uuid AND subject_id=$2 AND state='ACTIVE'`, session.TenantID, session.SubjectID).Scan(&role, &facility, &zone)
	if err != nil {
		return nil, errors.New("active membership required")
	}
	action := security.View
	if section == "equipment" {
		action = security.EquipmentObserve
	}
	if section == "administration" {
		if facility != "" || zone != "" {
			return nil, errors.New("tenant-wide owner required")
		}
		action = security.MembersManage
	}
	if !security.Authorize(security.Principal{SubjectID: session.SubjectID, Authenticated: true},
		security.Grant{SubjectID: session.SubjectID, TenantID: session.TenantID, FacilityID: facility, ZoneID: zone, State: security.Active, Role: security.Role(role)},
		security.Resource{TenantID: session.TenantID, FacilityID: facility, ZoneID: zone}, action) {
		return nil, errors.New("dashboard membership denied")
	}
	args := []any{session.TenantID, facility, zone}
	if section == "administration" {
		args = args[:1]
	} else if section == "overview" {
		args = args[:2]
	}
	rows, err := tx.QueryContext(r.Context(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Item, 0)
	for rows.Next() {
		var item Item
		if err = rows.Scan(&item.ID, &item.Title, &item.Summary, &item.State); err != nil {
			return nil, err
		}
		item.TenantID = session.TenantID
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if err = rows.Close(); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return items, nil
}

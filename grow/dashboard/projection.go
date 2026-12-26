package dashboard

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/420integrated/420-integrated/grow/cultivation"
	"github.com/420integrated/420-integrated/grow/equipment"
	"github.com/420integrated/420-integrated/grow/security"
	"github.com/420integrated/420-integrated/grow/telemetry"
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
		return "SELECT plant_id::text,label,'Plant ID: '||plant_id::text||' | Facility: '||facility_id::text||' | Zone: '||zone_id::text||' | Cultivar: '||coalesce(cultivar_id::text,'Unassigned')||' | Revision: '||revision::text||' | Recorded UTC: '||to_char(recorded_at AT TIME ZONE 'UTC','YYYY-MM-DD\"T\"HH24:MI:SS.US\"Z\"')||' | Actor: '||created_by,state FROM grow_private.plants" + where + " ORDER BY plant_id LIMIT 100", nil
	case "genetics":
		return `SELECT cultivar_id::text,name,'Cultivar ID: '||cultivar_id::text||' | Actor: '||created_by||' | Recorded UTC: '||to_char(created_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),'CATALOG',description
 FROM grow_private.cultivars WHERE tenant_id=$1::uuid ORDER BY cultivar_id LIMIT 100`, nil
	case "lineage":
		return `SELECT l.child_id::text||':'||l.parent_id::text,c.label,'Child: '||l.child_id::text||' | Parent: '||l.parent_id::text||' | Parent label: '||p.label||' | Actor: '||l.actor_subject||' | Recorded UTC: '||coalesce(to_char(l.occurred_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),'Unknown legacy timestamp'),l.relation
 FROM grow_private.plant_lineage l JOIN grow_private.plants c ON c.tenant_id=l.tenant_id AND c.plant_id=l.child_id
 JOIN grow_private.plants p ON p.tenant_id=l.tenant_id AND p.plant_id=l.parent_id
 WHERE l.tenant_id=$1::uuid AND ($2='' OR (c.facility_id=NULLIF($2,'')::uuid AND p.facility_id=NULLIF($2,'')::uuid))
 AND ($3='' OR (c.zone_id=NULLIF($3,'')::uuid AND p.zone_id=NULLIF($3,'')::uuid))
 AND ($4='' OR l.child_id=NULLIF($4,'')::uuid)
 ORDER BY l.occurred_at DESC NULLS LAST,l.child_id,l.parent_id LIMIT 100`, nil
	case "plant_history":
		return `SELECT e.event_id::text,p.label,'Plant: '||p.plant_id::text||' | From: '||coalesce(e.from_state,'Unknown')||' | To: '||e.to_state||' | Revision: '||(e.expected_revision+1)::text||' | Actor: '||e.actor_subject||' | Recorded UTC: '||to_char(e.occurred_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"'),e.to_state,e.note
 FROM grow_private.plant_events e JOIN grow_private.plants p ON p.tenant_id=e.tenant_id AND p.plant_id=e.plant_id
 WHERE e.tenant_id=$1::uuid AND ($2='' OR p.facility_id=NULLIF($2,'')::uuid) AND ($3='' OR p.zone_id=NULLIF($3,'')::uuid)
 AND ($4='' OR p.plant_id=NULLIF($4,'')::uuid)
 ORDER BY e.occurred_at DESC,e.event_id LIMIT 100`, nil
	case "environment":
		return `SELECT id,title,summary,state FROM (
 SELECT 'sensor:'||sensor_id::text id,label title,'Sensor ID: '||sensor_id::text||' | Facility: '||facility_id::text||' | Zone: '||zone_id::text||' | Equipment: '||coalesce(equipment_id::text,'None')||' | Metric: '||kind||' ('||unit||') | Declared calibration: '||calibration_reference||' | Due UTC: '||to_char(calibration_due_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS"Z"')||' | Interval seconds: '||expected_interval_seconds::text||' | Last received UTC: '||coalesce(to_char(last_received_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS"Z"'),'Never') summary,
 CASE WHEN revoked_at IS NOT NULL THEN 'REVOKED' WHEN calibration_due_at<=clock_timestamp() THEN 'CALIBRATION_EXPIRED'
 WHEN last_received_at IS NULL THEN 'NO_OBSERVATION' WHEN last_received_at<clock_timestamp()-make_interval(secs=>3*expected_interval_seconds)
 OR last_measured_at<clock_timestamp()-make_interval(secs=>3*expected_interval_seconds) THEN 'DISCONNECTED' ELSE 'OBSERVATION_FRESH' END state,
 0 priority,registered_at stamp FROM grow_private.sensor_registry` + where + `
 UNION ALL
 SELECT observation_id::text,kind,reading::text||' '||unit||' | Sensor: '||sensor_id||' | Measured UTC: '||to_char(measured_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"')||' | Recorded UTC: '||to_char(recorded_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"')||' | Calibration: '||coalesce(calibration_reference,'Unverified')||' | Actor: '||coalesce(actor_subject,'Not recorded'),CASE WHEN registered_sensor_id IS NOT NULL THEN 'SIGNED_OBSERVATION' ELSE 'UNVERIFIED_OBSERVATION' END,1,measured_at
 FROM grow_private.observations` + where + `
 ) records ORDER BY priority,stamp DESC,id LIMIT 100`, nil
	case "equipment":
		return `SELECT e.device_id::text,e.device_type,'Device ID: '||e.device_id::text||' | Facility: '||e.facility_id::text||' | Zone: '||e.zone_id::text||' | Read-only observation; no physical control'||
 CASE WHEN s.last_received_at IS NULL THEN '' ELSE ' | Last received UTC: '||to_char(s.last_received_at AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS"Z"') END,
 CASE WHEN s.sensor_id IS NULL THEN 'NO_REGISTERED_SENSOR' WHEN s.calibration_due_at<=clock_timestamp() THEN 'CALIBRATION_EXPIRED'
 WHEN s.last_received_at IS NULL THEN 'NO_OBSERVATION' WHEN s.last_received_at<clock_timestamp()-make_interval(secs=>3*s.expected_interval_seconds)
 OR s.last_measured_at<clock_timestamp()-make_interval(secs=>3*s.expected_interval_seconds) THEN 'DISCONNECTED' ELSE 'OBSERVATION_FRESH' END
 FROM grow_private.equipment e LEFT JOIN grow_private.sensor_registry s ON s.tenant_id=e.tenant_id AND s.equipment_id=e.device_id AND s.revoked_at IS NULL
 WHERE e.tenant_id=$1::uuid AND ($2='' OR e.facility_id=NULLIF($2,'')::uuid) AND ($3='' OR e.zone_id=NULLIF($3,'')::uuid)
 ORDER BY e.device_id LIMIT 100`, nil
	case "cultivation":
		return "SELECT event_id::text,metric,amount::text||' '||unit||' | Occurred UTC: '||to_char(occurred_at AT TIME ZONE 'UTC','YYYY-MM-DD\"T\"HH24:MI:SS.US\"Z\"')||' | Recorded UTC: '||to_char(recorded_at AT TIME ZONE 'UTC','YYYY-MM-DD\"T\"HH24:MI:SS.US\"Z\"')||' | Facility: '||facility_id::text||' | Zone: '||zone_id::text||' | Actor: '||actor_subject||' | Source: '||source,kind,notes FROM grow_private.cultivation_events" + where + " ORDER BY occurred_at DESC,event_id LIMIT 100", nil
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
	if section == "equipment" && r.URL.RawQuery != "" {
		q := r.URL.Query()
		if len(q) != 1 || len(q["deviceId"]) != 1 || !tenantUUID.MatchString(q.Get("deviceId")) {
			return nil, errors.New("invalid device query")
		}
		if err = tx.Commit(); err != nil {
			return nil, err
		}
		svc := equipment.Service{Store: equipment.SQLStore{DB: s.DB}, Adapter: equipment.ObservationAdapter{DB: s.DB}}
		o, err := svc.Monitor(r.Context(), equipment.Scope{TenantID: session.TenantID,
			Principal: security.Principal{SubjectID: session.SubjectID, Authenticated: true},
			Grant:     security.Grant{SubjectID: session.SubjectID, TenantID: session.TenantID, FacilityID: facility, ZoneID: zone, State: security.Active, Role: security.Role(role)}}, q.Get("deviceId"))
		if err != nil {
			return nil, err
		}
		return []Item{{ID: o.DeviceID, TenantID: session.TenantID, Title: o.Kind, State: "OBSERVATION_FRESH",
			Summary: fmt.Sprintf("%g %s | Measured UTC: %s | Authenticated observation only", o.Value, o.Unit, o.At.Format(time.RFC3339Nano))}}, nil
	}
	if section == "environment" && r.URL.RawQuery != "" {
		q := r.URL.Query()
		for key, values := range q {
			if (key != "facilityId" && key != "zoneId" && key != "kind" && key != "from" && key != "to") || len(values) != 1 {
				return nil, errors.New("invalid observation history query")
			}
		}
		from, e1 := time.Parse(time.RFC3339Nano, q.Get("from"))
		to, e2 := time.Parse(time.RFC3339Nano, q.Get("to"))
		if e1 != nil || e2 != nil || !tenantUUID.MatchString(q.Get("facilityId")) || !tenantUUID.MatchString(q.Get("zoneId")) {
			return nil, errors.New("invalid observation history interval")
		}
		if err = tx.Commit(); err != nil {
			return nil, err
		}
		records, err := telemetry.New(telemetry.SQLStore{DB: s.DB}).History(r.Context(), telemetry.Scope{TenantID: session.TenantID,
			Principal:  security.Principal{SubjectID: session.SubjectID, Authenticated: true},
			Membership: security.Grant{SubjectID: session.SubjectID, TenantID: session.TenantID, FacilityID: facility, ZoneID: zone, State: security.Active, Role: security.Role(role)}},
			q.Get("facilityId"), q.Get("zoneId"), q.Get("kind"), from, to, 500)
		if err != nil {
			return nil, err
		}
		items := make([]Item, 0, len(records))
		for _, record := range records {
			items = append(items, Item{ID: record.ObservationID, TenantID: record.TenantID, Title: record.Kind, State: record.Source,
				Summary: fmt.Sprintf("%g %s | Measured UTC: %s | Recorded UTC: %s | Sensor: %s | Actor: %s", record.Value, record.Unit, record.MeasuredAt.Format(time.RFC3339Nano), record.RecordedAt.Format(time.RFC3339Nano), record.SensorID, record.Actor)})
		}
		return items, nil
	}
	if section == "cultivation" && r.URL.RawQuery != "" {
		q := r.URL.Query()
		for key, values := range q {
			if (key != "facilityId" && key != "zoneId" && key != "kind" && key != "from" && key != "to") || len(values) != 1 {
				return nil, errors.New("invalid history query")
			}
		}
		from, e1 := time.Parse(time.RFC3339Nano, q.Get("from"))
		to, e2 := time.Parse(time.RFC3339Nano, q.Get("to"))
		if e1 != nil || e2 != nil || !tenantUUID.MatchString(q.Get("facilityId")) || !tenantUUID.MatchString(q.Get("zoneId")) {
			return nil, errors.New("invalid history interval or scope")
		}
		if err = tx.Commit(); err != nil {
			return nil, err
		}
		svc := cultivation.New(cultivation.SQLStore{DB: s.DB})
		events, err := svc.History(r.Context(), cultivation.Scope{TenantID: session.TenantID,
			Principal: security.Principal{SubjectID: session.SubjectID, Authenticated: true},
			Grant:     security.Grant{SubjectID: session.SubjectID, TenantID: session.TenantID, FacilityID: facility, ZoneID: zone, State: security.Active, Role: security.Role(role)}},
			q.Get("facilityId"), q.Get("zoneId"), q.Get("kind"), from, to, 500)
		if err != nil {
			return nil, err
		}
		items := make([]Item, 0, len(events))
		for _, event := range events {
			items = append(items, Item{ID: event.ID, TenantID: event.TenantID, Title: event.Metric, State: event.Kind, Detail: event.Notes,
				Summary: fmt.Sprintf("%g %s | Occurred UTC: %s | Recorded UTC: %s | Facility: %s | Zone: %s | Actor: %s | Source: %s",
					event.Amount, event.Unit, event.OccurredAt.Format(time.RFC3339Nano), event.RecordedAt.Format(time.RFC3339Nano), event.FacilityID, event.ZoneID, event.Actor, event.Source)})
		}
		return items, nil
	}
	args := []any{session.TenantID, facility, zone}
	if section == "lineage" || section == "plant_history" {
		id := r.URL.Query().Get("plantId")
		if r.URL.RawQuery != "" && (len(r.URL.Query()) != 1 || len(r.URL.Query()["plantId"]) != 1 || !tenantUUID.MatchString(id)) {
			return nil, errors.New("invalid plant filter")
		}
		args = append(args, id)
	} else if r.URL.RawQuery != "" {
		return nil, errors.New("unsupported projection query")
	}
	if section == "administration" || section == "genetics" {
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
		columns := []any{&item.ID, &item.Title, &item.Summary, &item.State}
		if section == "genetics" || section == "plant_history" || section == "cultivation" {
			columns = append(columns, &item.Detail)
		}
		if err = rows.Scan(columns...); err != nil {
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

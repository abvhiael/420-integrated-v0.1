package dashboard

import (
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/420integrated/420-integrated/grow/security"
)

var ErrPageQuery = errors.New("invalid page query")
var ErrPageScope = errors.New("page scope denied")

type PageInfo struct {
	Size int    `json:"size"`
	Next string `json:"next"`
	Mode string `json:"mode"`
}

type PageReader interface {
	Page(*http.Request, Session, string) ([]Item, PageInfo, error)
}

type pageQuery struct {
	size                         int
	search, state                string
	facility, zone               string
	kind, entity                 string
	from, to                     time.Time
	mode                         string
	afterStamp, afterID, binding string
}

type pageCursor struct {
	Stamp   string `json:"s"`
	ID      string `json:"i"`
	Binding string `json:"b"`
}

func parsePageQuery(raw string, session Session, section string) (pageQuery, error) {
	var p pageQuery
	q, err := url.ParseQuery(raw)
	if err != nil {
		return p, ErrPageQuery
	}
	for key, values := range q {
		switch key {
		case "pageSize", "after", "search", "state", "facilityId", "zoneId", "kind", "from", "to", "plantId", "lotId", "deviceId", "recommendationId":
		default:
			return p, ErrPageQuery
		}
		if len(values) != 1 || len(values[0]) > 2048 {
			return p, ErrPageQuery
		}
	}
	p.size, err = strconv.Atoi(q.Get("pageSize"))
	if err != nil || p.size < 1 || p.size > 100 {
		return p, ErrPageQuery
	}
	p.search, p.state = strings.TrimSpace(q.Get("search")), strings.TrimSpace(q.Get("state"))
	p.facility, p.zone, p.kind = q.Get("facilityId"), q.Get("zoneId"), q.Get("kind")
	if len(p.search) > 120 || len(p.state) > 60 || p.facility != "" && !tenantUUID.MatchString(p.facility) ||
		p.zone != "" && (!tenantUUID.MatchString(p.zone) || p.facility == "") {
		return p, ErrPageQuery
	}
	p.mode = "list"
	entityKey := ""
	switch section {
	case "lineage", "plant_history":
		entityKey = "plantId"
	case "inventory":
		entityKey = "lotId"
	case "equipment":
		entityKey = "deviceId"
	case "advice":
		entityKey = "recommendationId"
	}
	for _, key := range []string{"plantId", "lotId", "deviceId", "recommendationId"} {
		if q.Has(key) {
			if key != entityKey || !tenantUUID.MatchString(q.Get(key)) {
				return p, ErrPageQuery
			}
			p.entity = q.Get(key)
		}
	}
	if p.entity != "" && section == "inventory" {
		if p.facility == "" || p.zone == "" {
			return p, ErrPageQuery
		}
		p.mode = "trace"
	}
	if p.entity != "" && section == "equipment" {
		p.mode = "monitor"
	}
	if q.Has("kind") || q.Has("from") || q.Has("to") {
		if section != "environment" && section != "cultivation" && section != "harvests" {
			return p, ErrPageQuery
		}
		p.from, err = time.Parse(time.RFC3339Nano, q.Get("from"))
		if err != nil {
			return p, ErrPageQuery
		}
		p.to, err = time.Parse(time.RFC3339Nano, q.Get("to"))
		if err != nil || !p.from.Before(p.to) || p.to.Sub(p.from) > 366*24*time.Hour || p.facility == "" || p.zone == "" {
			return p, ErrPageQuery
		}
		switch section {
		case "environment":
			if !containsString([]string{"temperature", "humidity", "light", "ph", "conductivity", "water_level"}, p.kind) {
				return p, ErrPageQuery
			}
			p.mode = "history"
		case "cultivation":
			if !containsString([]string{"NUTRIENT", "IRRIGATION", "ENVIRONMENT"}, p.kind) {
				return p, ErrPageQuery
			}
			p.mode = "history"
		case "harvests":
			if !containsString([]string{"analytics", "production", "calendar", "plan_history"}, p.kind) {
				return p, ErrPageQuery
			}
			p.mode = p.kind
		}
	}
	if (section == "administration" || section == "genetics") && (p.facility != "" || p.zone != "") {
		return p, ErrPageQuery
	}
	if (p.mode == "analytics" || p.mode == "monitor") && (p.search != "" || p.state != "" || q.Has("after")) {
		return p, ErrPageQuery
	}
	token := q.Get("after")
	q.Del("after")
	digest := sha256.Sum256([]byte(session.TenantID + "\x00" + session.SubjectID + "\x00" + session.Role + "\x00" + session.FacilityID + "\x00" + session.ZoneID + "\x00" + section + "\x00" + q.Encode()))
	p.binding = fmt.Sprintf("%x", digest)
	if token != "" {
		data, err := base64.RawURLEncoding.DecodeString(token)
		var c pageCursor
		if err != nil || json.Unmarshal(data, &c) != nil || c.Binding != p.binding || c.ID == "" || len(c.ID) > 256 || len(c.Stamp) > 64 {
			return p, ErrPageQuery
		}
		p.afterID, p.afterStamp = c.ID, c.Stamp
	}
	return p, nil
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func (p pageQuery) cursor(stamp, id string) string {
	data, _ := json.Marshal(pageCursor{Stamp: stamp, ID: id, Binding: p.binding})
	return base64.RawURLEncoding.EncodeToString(data)
}

// Page queries use an independently re-read active grant, the same forced RLS
// boundary as legacy projections, and bounded keyset pages rather than offsets.
// Identity-only catalogue ordering is stable across requests. Historical views
// order by immutable UTC timestamp and record ID, including identical times.
func (s SQLReader) Page(r *http.Request, session Session, section string) ([]Item, PageInfo, error) {
	p, err := parsePageQuery(r.URL.RawQuery, session, section)
	if err != nil {
		return nil, PageInfo{}, err
	}
	info := PageInfo{Size: p.size, Mode: p.mode}
	if s.DB == nil || session.TenantID == "" || session.SubjectID == "" {
		return nil, info, ErrPageScope
	}
	tx, err := s.DB.BeginTx(r.Context(), &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, info, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(r.Context(), "SELECT set_config('grow.tenant_id',$1,true)", session.TenantID); err != nil {
		return nil, info, err
	}
	var role, facility, zone string
	err = tx.QueryRowContext(r.Context(), `SELECT role,coalesce(facility_id::text,''),coalesce(zone_id::text,'')
FROM grow_private.memberships WHERE tenant_id=$1::uuid AND subject_id=$2 AND state='ACTIVE'`, session.TenantID, session.SubjectID).Scan(&role, &facility, &zone)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, info, ErrPageScope
	}
	if err != nil {
		return nil, info, err
	}
	grant := security.Grant{TenantID: session.TenantID, SubjectID: session.SubjectID, FacilityID: facility, ZoneID: zone, Role: security.Role(role), State: security.Active}
	if p.facility != "" {
		if facility != "" && facility != p.facility {
			return nil, info, ErrPageScope
		}
		facility = p.facility
	}
	if p.zone != "" {
		if zone != "" && zone != p.zone {
			return nil, info, ErrPageScope
		}
		zone = p.zone
	}
	action := security.View
	if section == "equipment" {
		action = security.EquipmentObserve
	}
	if section == "administration" {
		if facility != "" || zone != "" {
			return nil, info, ErrPageScope
		}
		action = security.MembersManage
	}
	if !security.Authorize(security.Principal{Authenticated: true, SubjectID: session.SubjectID}, grant,
		security.Resource{TenantID: session.TenantID, FacilityID: facility, ZoneID: zone}, action) {
		return nil, info, ErrPageScope
	}
	if p.mode == "monitor" {
		var found bool
		err = tx.QueryRowContext(r.Context(), `SELECT EXISTS(SELECT 1 FROM grow_private.equipment WHERE tenant_id=$1::uuid AND device_id=$2::uuid AND ($3='' OR facility_id=NULLIF($3,'')::uuid) AND ($4='' OR zone_id=NULLIF($4,'')::uuid))`, session.TenantID, p.entity, facility, zone).Scan(&found)
		if err != nil {
			return nil, info, err
		}
		if !found {
			return nil, info, ErrPageScope
		}
		if err = tx.Commit(); err != nil {
			return nil, info, err
		}
		clone := r.Clone(r.Context())
		clone.URL.RawQuery = url.Values{"deviceId": {p.entity}}.Encode()
		items, err := s.List(clone, session, section)
		return items, info, err
	}
	if p.mode == "trace" {
		var correct bool
		err = tx.QueryRowContext(r.Context(), `SELECT l.balance=coalesce((SELECT sum(CASE WHEN e.kind IN ('ISSUE','CONSUME','ADJUST_OUT','TRANSFER_OUT') THEN -e.quantity ELSE e.quantity END)
 FROM grow_private.inventory_ledger_v2 e WHERE e.tenant_id=l.tenant_id AND e.lot_id=l.lot_id),0)
 FROM grow_private.inventory_lots_v2 l WHERE l.tenant_id=$1::uuid AND l.facility_id=$2::uuid AND l.zone_id=$3::uuid AND l.lot_id=$4::uuid`, session.TenantID, facility, zone, p.entity).Scan(&correct)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, info, ErrPageScope
		}
		if err != nil {
			return nil, info, err
		}
		if !correct {
			return nil, info, errors.New("inventory reconciliation failed")
		}
	}
	if p.mode == "analytics" {
		items, err := aggregatePage(r, tx, session, p, facility, zone)
		if err != nil {
			return nil, info, err
		}
		info.Size = 2
		return items, info, tx.Commit()
	}
	query, args, err := pageProjection(section, session.TenantID, session.SubjectID, facility, zone, p)
	if err != nil {
		return nil, info, err
	}
	// The SQL strings are fixed server projections; values never interpolate.
	// strpos gives literal substring search (no wildcard or regex injection).
	n := len(args)
	query = fmt.Sprintf(`SELECT id,title,summary,state,detail,stamp FROM (%s) AS records
WHERE ($%d='' OR strpos(lower(id||' '||title||' '||summary||' '||state||' '||detail),lower($%d))>0)
AND ($%d='' OR state=$%d)
AND ($%d='' OR (stamp COLLATE "C",id COLLATE "C")>($%d::text COLLATE "C",$%d::text COLLATE "C"))
ORDER BY stamp COLLATE "C",id COLLATE "C" LIMIT $%d`, query, n+1, n+1, n+2, n+2, n+3, n+4, n+3, n+5)
	args = append(args, p.search, p.state, p.afterID, p.afterStamp, p.size+1)
	rows, err := tx.QueryContext(r.Context(), query, args...)
	if err != nil {
		return nil, info, err
	}
	defer rows.Close()
	items := make([]Item, 0, p.size)
	var lastStamp, lastID string
	for rows.Next() {
		var item Item
		var stamp string
		if err = rows.Scan(&item.ID, &item.Title, &item.Summary, &item.State, &item.Detail, &stamp); err != nil {
			return nil, info, err
		}
		if len(items) == p.size {
			info.Next = p.cursor(lastStamp, lastID)
			break
		}
		item.TenantID = session.TenantID
		if section == "environment" && p.mode == "history" {
			fields := strings.Fields(item.Summary)
			if len(fields) >= 2 {
				value, parseErr := strconv.ParseFloat(fields[0], 64)
				if parseErr == nil && !math.IsNaN(value) && !math.IsInf(value, 0) {
					item.Measurement = &Measurement{Value: value, Unit: fields[1], At: stamp}
				}
			}
		}
		items = append(items, item)
		lastStamp, lastID = stamp, item.ID
	}
	if err = rows.Err(); err != nil {
		return nil, info, err
	}
	if err = rows.Close(); err != nil {
		return nil, info, err
	}
	return items, info, tx.Commit()
}

// pageProjection preserves the pre-existing scope clauses and uses a separate
// chronological query for large histories. The timestamp key is ISO UTC and
// ascending, with stable UUID tie-breaking.
func pageProjection(section, tenant, subject, facility, zone string, p pageQuery) (string, []any, error) {
	args := []any{tenant, facility, zone}
	const scope = " tenant_id=$1::uuid AND ($2='' OR facility_id=NULLIF($2,'')::uuid) AND ($3='' OR zone_id=NULLIF($3,'')::uuid)"
	const stamp = `to_char(%s AT TIME ZONE 'UTC','YYYY-MM-DD"T"HH24:MI:SS.US"Z"')`
	utc := func(col string) string { return fmt.Sprintf(stamp, col) }
	cols := func(id, title, summary, state, detail, timecol, table, where string) string {
		return "SELECT " + id + " AS id," + title + " AS title," + summary + " AS summary," + state + " AS state," + detail + " AS detail," + timecol + " AS stamp FROM " + table + " WHERE " + where
	}
	switch {
	case section == "environment" && p.mode == "history":
		args = append(args, p.kind, p.from, p.to)
		return cols("observation_id::text", "kind", "reading::text||' '||unit||' | Measured UTC: '||"+utc("measured_at")+"||' | Recorded UTC: '||"+utc("recorded_at")+"||' | Sensor: '||sensor_id", "CASE WHEN registered_sensor_id IS NULL THEN 'UNVERIFIED_OBSERVATION' ELSE 'SIGNED_OBSERVATION' END", "'Actor: '||coalesce(actor_subject,'Not recorded')||' | Source: '||source||' | Calibration: '||coalesce(calibration_reference,'Unverified')", utc("measured_at"), "grow_private.observations", scope+" AND kind=$4 AND measured_at >= $5 AND measured_at < $6"), args, nil
	case section == "cultivation":
		where := scope
		if p.mode == "history" {
			args = append(args, p.kind, p.from, p.to)
			where += " AND kind=$4 AND occurred_at >= $5 AND occurred_at < $6"
		}
		return cols("event_id::text", "metric", "amount::text||' '||unit||' | Occurred UTC: '||"+utc("occurred_at")+"||' | Recorded UTC: '||"+utc("recorded_at")+"||' | Facility: '||facility_id::text||' | Zone: '||zone_id::text||' | Actor: '||actor_subject||' | Source: '||source", "kind", "notes", utc("occurred_at"), "grow_private.cultivation_events", where), args, nil
	case section == "harvests" && p.mode == "production":
		args = append(args, p.from, p.to)
		return `WITH observed AS (
 SELECT h.weight_grams,h.harvested_at,h.plant_id,p.cultivar_id
 FROM grow_private.harvest_records h JOIN grow_private.plants p ON p.tenant_id=h.tenant_id AND p.plant_id=h.plant_id
 WHERE h.tenant_id=$1::uuid AND h.facility_id=$2::uuid AND h.zone_id=$3::uuid AND h.harvested_at >= $4 AND h.harvested_at < $5
 ), groups AS (
 SELECT 'total' id,'Observed production total' title,count(*) n,coalesce(sum(weight_grams),0) grams,'0' stamp FROM observed
 UNION ALL SELECT 'month:'||to_char(harvested_at AT TIME ZONE 'UTC','YYYY-MM'), 'Month: '||to_char(harvested_at AT TIME ZONE 'UTC','YYYY-MM'),count(*),sum(weight_grams),'1' FROM observed GROUP BY 1,2
 UNION ALL SELECT 'cultivar:'||coalesce(cultivar_id::text,'UNSPECIFIED'),'Cultivar: '||coalesce(cultivar_id::text,'Unspecified'),count(*),sum(weight_grams),'2' FROM observed GROUP BY 1,2
 UNION ALL SELECT 'plant:'||plant_id::text,'Plant: '||plant_id::text,count(*),sum(weight_grams),'3' FROM observed GROUP BY 1,2
 ) SELECT id,title,n::text||' records | '||grams::text||' g' summary,'OBSERVED' state,'Observed dry weight, not predicted yield' detail,stamp FROM groups`, args, nil
	case section == "harvests" && p.mode == "plan_history":
		args = append(args, p.from, p.to)
		return cols("event_id::text", "'Harvest plan revision'", "'Plant: '||plant_id::text||' | Actor: '||actor_subject||' | Changed UTC: '||"+utc("changed_at"), "'PLAN_HISTORY'", "'Previous: '||coalesce("+utc("old_start_at")+",'None')||' – '||coalesce("+utc("old_end_at")+",'None')||' | New: '||"+utc("new_start_at")+"||' – '||"+utc("new_end_at")+"||' | Source: '||source", utc("changed_at"), "grow_private.harvest_plan_events", scope+" AND changed_at >= $4 AND changed_at < $5"), args, nil
	case section == "harvests" && p.mode == "calendar":
		args = append(args, p.from, p.to)
		return cols("p.plant_id::text", "'Planned harvest'", "'Plant: '||p.plant_id::text||' | Start UTC: '||"+utc("p.start_at")+"||' | End UTC: '||"+utc("p.end_at")+"||' | Actor: '||p.actor_subject", "'PLAN'", "'Planning only; not observed stock'", utc("p.start_at"), "grow_private.harvest_plans p", "p."+strings.ReplaceAll(scope[1:], "facility_id", "p.facility_id")+" AND p.start_at<$5 AND p.end_at>$4 AND EXISTS(SELECT 1 FROM grow_private.plants x WHERE x.tenant_id=p.tenant_id AND x.plant_id=p.plant_id AND x.state IN ('SEED','CLONE','VEGETATIVE','FLOWERING'))"), args, nil
	case section == "inventory" && p.mode == "trace":
		args = append(args, p.entity)
		return `SELECT id,title,summary,state,detail,stamp FROM (
 SELECT 'lot:'||l.lot_id::text id,l.label title,l.balance::text||' '||l.unit||' | Harvest: '||coalesce(l.harvest_id::text,'None')||' | Plant: '||coalesce(h.plant_id::text,'None')||' | Cultivar: '||coalesce(p.cultivar_id::text,'Unspecified') summary,'RECONCILED' state,'Observed dry grams: '||coalesce(h.weight_grams::text,'None')||' | Created by: '||l.created_by detail,'' stamp
 FROM grow_private.inventory_lots_v2 l LEFT JOIN grow_private.harvest_records h ON h.tenant_id=l.tenant_id AND h.harvest_id=l.harvest_id LEFT JOIN grow_private.plants p ON p.tenant_id=h.tenant_id AND p.plant_id=h.plant_id
 WHERE l.tenant_id=$1::uuid AND l.facility_id=$2::uuid AND l.zone_id=$3::uuid AND l.lot_id=$4::uuid
 UNION ALL
 SELECT e.event_id::text,e.kind,e.quantity::text||' '||l.unit||' | Actor: '||e.actor_subject||' | Source: '||e.source||' | Occurred UTC: '||` + utc("e.occurred_at") + `,'LEDGER','Reference: '||e.reference_id||' | Reason: '||e.reason||' | Recorded UTC: '||` + utc("e.recorded_at") + "," + utc("e.occurred_at") + `
 FROM grow_private.inventory_ledger_v2 e JOIN grow_private.inventory_lots_v2 l ON l.tenant_id=e.tenant_id AND l.lot_id=e.lot_id
 WHERE e.tenant_id=$1::uuid AND e.facility_id=$2::uuid AND e.zone_id=$3::uuid AND e.lot_id=$4::uuid
 ) trace`, args, nil
	case section == "plant_history":
		args = append(args, p.entity)
		return cols("e.event_id::text", "p.label", "'Plant: '||p.plant_id::text||' | From: '||coalesce(e.from_state,'Unknown')||' | To: '||e.to_state||' | Revision: '||(e.expected_revision+1)::text||' | Actor: '||e.actor_subject||' | Recorded UTC: '||"+utc("e.occurred_at"), "e.to_state", "e.note", utc("e.occurred_at"), "grow_private.plant_events e JOIN grow_private.plants p ON p.tenant_id=e.tenant_id AND p.plant_id=e.plant_id", "e.tenant_id=$1::uuid AND ($2='' OR p.facility_id=NULLIF($2,'')::uuid) AND ($3='' OR p.zone_id=NULLIF($3,'')::uuid) AND ($4='' OR p.plant_id=NULLIF($4,'')::uuid)"), args, nil
	case section == "administration":
		base, err := sectionQuery(section)
		if err != nil {
			return "", nil, err
		}
		base = base[:strings.LastIndex(base, " ORDER BY ")]
		return `SELECT id,title,summary,state,''::text detail,''::text stamp FROM (` + base + `) AS hierarchy(id,title,summary,state)
 UNION ALL
 SELECT 'audit:'||event_id::text,'Administrative audit event','Actor: '||actor_subject||' | Action: '||action||' | Resource: '||resource_id||' | Revision: '||revision::text,outcome,'Recorded UTC: '||` + utc("event_at") + "," + utc("event_at") + `
 FROM grow_private.audit_events WHERE tenant_id=$1::uuid`, args[:1], nil
	case section == "advice":
		args = append(args, p.entity, subject)
		return `SELECT id,title,summary,state,detail,stamp FROM (
 SELECT r.recommendation_id::text id,'Human review required' title,r.text summary,coalesce(v.decision,r.confidence) state,
 'Recorded provider (not a live verification): '||r.provider||' | Model: '||r.model||' | Confidence: '||r.confidence||' | Job ID: '||r.job_id::text||' | Facility: '||r.facility_id::text||' | Zone: '||r.zone_id::text||' | Explanation: '||r.explanation||' | Limitations: '||r.limitations||coalesce(' | Review ID: '||v.review_id::text||' | Reviewer: '||v.actor_subject||' | Reason: '||v.reason,'') detail,` + utc("r.created_at") + ` stamp
 FROM grow_private.ai_recommendations r LEFT JOIN grow_private.ai_reviews v ON v.tenant_id=r.tenant_id AND v.recommendation_id=r.recommendation_id
 WHERE r.tenant_id=$1::uuid AND ($2='' OR r.facility_id=NULLIF($2,'')::uuid) AND ($3='' OR r.zone_id=NULLIF($3,'')::uuid) AND ($4='' OR r.recommendation_id=NULLIF($4,'')::uuid)
 UNION ALL
 SELECT 'consent:'||consent_id::text,'My data-use consent','Consent ID: '||consent_id::text||' | Facility: '||facility_id::text||' | Zone: '||zone_id::text,CASE WHEN granted THEN 'CONSENT_GRANTED' ELSE 'CONSENT_WITHDRAWN' END,'Local consent only; external AI, Compute, Media and Storage deferred',` + utc("updated_at") + `
 FROM grow_private.ai_consents WHERE ` + scope + ` AND $4='' AND actor_subject=$5
 UNION ALL
 SELECT 'job:'||job_id::text,'My advice request','Job ID: '||job_id::text||' | Source: '||source_kind||' '||source_id::text||' | Consent: '||consent_id::text,status,CASE WHEN status='COMPLETED' THEN 'Historical result recorded; live provider receipt not attested by this deployment' ELSE 'Local reference only; provider dispatch disabled; no external analysis performed' END,` + utc("requested_at") + `
 FROM grow_private.ai_advice_jobs WHERE ` + scope + ` AND $4='' AND requested_by=$5
 UNION ALL
 SELECT 'consent-event:'||e.event_id::text,'My consent history','Consent ID: '||e.consent_id::text||' | Changed UTC: '||` + utc("e.changed_at") + `,CASE WHEN e.new_granted THEN 'CONSENT_GRANTED' ELSE 'CONSENT_WITHDRAWN' END,'Immutable consent change',` + utc("e.changed_at") + `
 FROM grow_private.ai_consent_events e JOIN grow_private.ai_consents c ON c.tenant_id=e.tenant_id AND c.consent_id=e.consent_id
 WHERE e.tenant_id=$1::uuid AND ($2='' OR c.facility_id=NULLIF($2,'')::uuid) AND ($3='' OR c.zone_id=NULLIF($3,'')::uuid) AND $4='' AND e.actor_subject=$5
 ) advice`, args, nil
	case section == "notifications":
		args = append(args, subject)
		return `SELECT id,title,summary,state,detail,stamp FROM (
 SELECT event_id::text id,kind title,'Event ID: '||event_id::text||' | Source: '||source_id::text||' | Facility: '||facility_id::text||' | Zone: '||zone_id::text||' | Attempts: '||attempts::text summary,state,
 'Requested by: '||requested_by||' | Receipt: '||CASE WHEN receipt_status='' THEN 'unverified' ELSE receipt_status END||' | Provider acceptance is not delivery' detail,` + utc("created_at") + ` stamp
 FROM grow_private.integration_outbox WHERE ` + scope + `
 UNION ALL
 SELECT 'opt:'||facility_id::text||':'||zone_id::text,'My notification preference','Facility: '||facility_id::text||' | Zone: '||zone_id::text,CASE WHEN enabled THEN 'OPTED_IN' ELSE 'OPTED_OUT' END,'Local opt-in only; no live provider delivery implied',` + utc("updated_at") + `
 FROM grow_private.integration_opt_ins WHERE ` + scope + ` AND actor_subject=$4
 ) notifications`, args, nil
	}
	query, err := sectionQuery(section)
	if err != nil {
		return "", nil, ErrPageQuery
	}
	cut := strings.LastIndex(query, " ORDER BY ")
	if cut < 0 {
		return "", nil, ErrPageQuery
	}
	query = query[:cut]
	if section == "lineage" {
		args = append(args, p.entity)
		query = strings.Replace(query, "l.relation\n FROM", "l.relation,coalesce("+utc("l.occurred_at")+",'')\n FROM", 1)
		return "SELECT id,title,summary,state,''::text AS detail,stamp FROM (" + query + ") AS original(id,title,summary,state,stamp)", args, nil
	}
	if section == "environment" {
		query = strings.Replace(query, "SELECT id,title,summary,state FROM (", "SELECT id,title,summary,state,"+utc("stamp")+" AS stamp FROM (", 1)
		return "SELECT id,title,summary,state,''::text AS detail,stamp FROM (" + query + ") AS original(id,title,summary,state,stamp)", args, nil
	}
	if section == "harvests" {
		query = strings.Replace(query, ",'OBSERVED'\n FROM", ",'OBSERVED',"+utc("h.harvested_at")+"\n FROM", 1)
		return "SELECT id,title,summary,state,''::text AS detail,stamp FROM (" + query + ") AS original(id,title,summary,state,stamp)", args, nil
	}
	if section == "notifications" {
		query = strings.Replace(query, ",state FROM", ",state,"+utc("created_at")+" FROM", 1)
		return "SELECT id,title,summary,state,''::text AS detail,stamp FROM (" + query + ") AS original(id,title,summary,state,stamp)", args, nil
	}
	if section == "administration" || section == "genetics" {
		args = args[:1]
	}
	if section == "overview" {
		args = args[:2]
	}
	if section == "genetics" {
		return "SELECT id,title,summary,state,detail,''::text AS stamp FROM (" + query + ") AS original(id,title,summary,state,detail)", args, nil
	}
	return "SELECT id,title,summary,state,''::text AS detail,''::text AS stamp FROM (" + query + ") AS original(id,title,summary,state)", args, nil
}

func aggregatePage(r *http.Request, tx *sql.Tx, session Session, p pageQuery, facility, zone string) ([]Item, error) {
	var count int64
	var total string
	var mean, deviation float64
	err := tx.QueryRowContext(r.Context(), `SELECT count(*),coalesce(sum(weight_grams),0)::text,
 coalesce(avg(weight_grams),0)::float8,coalesce(stddev_samp(weight_grams),0)::float8
 FROM grow_private.harvest_records WHERE tenant_id=$1::uuid AND facility_id=$2::uuid AND zone_id=$3::uuid
 AND harvested_at >= $4 AND harvested_at < $5`, session.TenantID, facility, zone, p.from, p.to).Scan(&count, &total, &mean, &deviation)
	if err != nil {
		return nil, err
	}
	state, detail := "INSUFFICIENT_DATA", "Insufficient data (minimum three recorded harvests); no forecast."
	if count >= 3 {
		if mean <= 0 || deviation/mean > 1 {
			state, detail = "HIGH_VARIANCE", "Historical variance too high for an informative forecast."
		} else {
			state = "AVAILABLE"
			margin := 1.96 * deviation / math.Sqrt(float64(count))
			detail = fmt.Sprintf("Estimate: %.6f g | Range: %.6f–%.6f g | Historical per-record mean and heuristic standard-error range", mean, math.Max(0, mean-margin), mean+margin)
		}
	}
	return []Item{
		{ID: "observed", Title: "Observed dry harvest", Summary: fmt.Sprintf("%d records | Total: %s g | Mean: %.6f g", count, total, mean), State: "OBSERVED", TenantID: session.TenantID},
		{ID: "estimate", Title: "Historical estimate — not inventory", Summary: fmt.Sprintf("%d samples | %s", count, detail), State: state, Detail: "Estimate only; no stock credit or guaranteed yield.", TenantID: session.TenantID},
	}, nil
}

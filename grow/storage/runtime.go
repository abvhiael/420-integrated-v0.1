// Package storage attests the private Grow database before serving traffic.
package storage

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

//go:embed migrations/*.up.sql
var migrations embed.FS

var migrationNames = []string{
	"0001_initial", "0002_rooms", "0003_plant_lifecycle", "0004_telemetry",
	"0005_equipment", "0006_cultivation_history", "0007_harvest_analytics",
	"0008_harvest_plans", "0009_inventory_ledger", "0010_ai_assistance",
	"0011_ecosystem_outbox", "0012_dashboard_sessions",
	"0013_dashboard_certificates", "0014_dashboard_dual_identity", "0015_database_isolation",
	"0016_tenant_administration", "0017_lifecycle_provenance", "0018_authenticated_observations", "0019_harvest_inventory_reconciliation", "0020_dashboard_local_workflows", "0021_notification_delivery",
}

var tablePattern = regexp.MustCompile(`(?i)CREATE TABLE (?:IF NOT EXISTS )?grow_private\.([a-z0-9_]+)`)
var selectTables = []string{"schema_attestation", "tenants", "memberships", "facilities", "rooms", "zones", "plants", "cultivars", "plant_lineage", "plant_events", "observations", "sensor_registry", "equipment", "cultivation_events", "harvest_records", "harvest_plans", "harvest_plan_events", "inventory_lots_v2", "inventory_ledger_v2", "audit_events", "ai_consents", "ai_consent_events", "ai_advice_jobs", "ai_recommendations", "ai_reviews", "integration_opt_ins", "integration_outbox", "dashboard_sessions", "dashboard_identities", "dashboard_account_bindings", "dashboard_action_requests"}
var insertTables = []string{"facilities", "rooms", "zones", "ai_reviews", "dashboard_sessions", "dashboard_action_requests"}
var insertColumns = map[string][]string{}
var updateColumns = map[string][]string{
	"facilities": {"name", "revision"},

	"rooms": {"name", "revision"},

	"zones": {"name", "revision"},

	"dashboard_sessions": {"revoked_at"},
}

func contains(values []string, v string) bool {
	for _, value := range values {
		if value == v {
			return true
		}
	}
	return false
}

func expectedSchema() (map[string]string, map[string]bool, error) {
	entries, err := migrations.ReadDir("migrations")
	if err != nil || len(entries) != len(migrationNames) {
		return nil, nil, errors.New("unexpected embedded Grow migration inventory")
	}
	ledger := make(map[string]string, len(entries))
	tables := map[string]bool{}
	for _, name := range migrationNames {
		data, err := migrations.ReadFile("migrations/" + name + ".up.sql")
		if err != nil {
			return nil, nil, err
		}
		hash := sha256.Sum256(data)
		ledger[name] = hex.EncodeToString(hash[:])
		for _, match := range tablePattern.FindAllStringSubmatch(string(data), -1) {
			tables[match[1]] = true
		}
	}
	return ledger, tables, nil
}

// VerifyRuntime is a fail-closed, read-only attestation. The offline owner is
// the trust root; the application cannot rewrite the ledger or fingerprint.
// RLS is defense in depth, not protection against a compromised runtime login
// choosing an arbitrary tenant GUC. Only the server holds that login.
func VerifyRuntime(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return errors.New("private Grow database required")
	}
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return errors.New("Grow database attestation unavailable")
	}
	defer tx.Rollback()
	var safe bool
	err = tx.QueryRowContext(ctx, `SELECT current_setting('server_version_num')::int BETWEEN 160000 AND 169999
 AND current_user=session_user AND r.rolcanlogin AND NOT (r.rolsuper OR r.rolbypassrls OR r.rolcreaterole OR r.rolcreatedb OR r.rolreplication)
 AND NOT EXISTS(SELECT 1 FROM pg_auth_members WHERE member=r.oid)
 AND NOT has_database_privilege(current_user,current_database(),'CREATE')
 AND NOT has_database_privilege(current_user,current_database(),'TEMP')
 AND NOT has_schema_privilege(current_user,'grow_private','CREATE')
 AND NOT has_schema_privilege(current_user,'public','CREATE')
 AND has_schema_privilege(current_user,'grow_private','USAGE')
 AND has_database_privilege(current_user,current_database(),'CONNECT')
 AND NOT EXISTS(SELECT 1 FROM pg_namespace n CROSS JOIN LATERAL aclexplode(coalesce(n.nspacl,acldefault('n',n.nspowner))) a WHERE n.nspname='grow_private' AND a.grantee=0)
 AND nullif(current_setting('grow.tenant_id',true),'') IS NULL
 FROM pg_roles r WHERE r.rolname=current_user`).Scan(&safe)
	if err != nil || !safe {
		return errors.New("unsafe Grow runtime role, PostgreSQL version or connection scope")
	}
	ledger, tables, err := expectedSchema()
	if err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, "SELECT version,checksum FROM grow_private.migration_readiness")
	if err != nil {
		return errors.New("Grow migration ledger unavailable")
	}
	for rows.Next() {
		var name, digest string
		if rows.Scan(&name, &digest) != nil || ledger[name] == "" || ledger[name] != digest {
			rows.Close()
			return errors.New("Grow migration ledger drift")
		}
		delete(ledger, name)
	}
	err = rows.Err()
	rows.Close()
	if err != nil || len(ledger) != 0 {
		return errors.New("Grow migration prefix incomplete")
	}
	err = tx.QueryRowContext(ctx, `SELECT c.relkind='v' AND c.relowner=n.nspowner
 AND NOT pg_has_role(current_user,c.relowner,'MEMBER')
 AND has_table_privilege(current_user,c.oid,'SELECT')
 AND NOT has_any_column_privilege(current_user,c.oid,'INSERT,UPDATE,REFERENCES')
 AND NOT has_table_privilege(current_user,c.oid,'DELETE,TRUNCATE,TRIGGER')
 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
 WHERE n.nspname='grow_private' AND c.relname='migration_readiness'`).Scan(&safe)
	if err != nil || !safe {
		return errors.New("unsafe Grow migration readiness view grants")
	}
	var current, recorded string
	err = tx.QueryRowContext(ctx, "SELECT fingerprint,grow_private.schema_snapshot() FROM grow_private.schema_attestation WHERE version=21").Scan(&recorded, &current)
	if err != nil || recorded == "" || recorded != current {
		return errors.New("Grow schema fingerprint mismatch")
	}
	rows, err = tx.QueryContext(ctx, `SELECT c.relname,c.relrowsecurity,c.relforcerowsecurity,
 c.relowner=n.nspowner AND NOT (o.rolsuper OR o.rolbypassrls OR o.rolcreaterole OR o.rolcreatedb OR o.rolreplication)
 AND NOT pg_has_role(current_user,c.relowner,'MEMBER')
 AND NOT EXISTS(SELECT 1 FROM pg_auth_members WHERE member=o.oid),
 has_table_privilege(current_user,c.oid,'SELECT'),
 has_table_privilege(current_user,c.oid,'INSERT'),
 has_table_privilege(current_user,c.oid,'UPDATE'),
 has_table_privilege(current_user,c.oid,'DELETE') OR has_table_privilege(current_user,c.oid,'TRUNCATE')
 OR has_table_privilege(current_user,c.oid,'REFERENCES') OR has_table_privilege(current_user,c.oid,'TRIGGER')
 OR EXISTS(SELECT 1 FROM aclexplode(coalesce(c.relacl,acldefault('r',c.relowner))) a WHERE a.grantee=0)
 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace JOIN pg_roles o ON o.oid=c.relowner
 WHERE n.nspname='grow_private' AND c.relkind='r'`)
	if err != nil {
		return errors.New("Grow catalog unavailable")
	}
	for rows.Next() {
		var name string
		var rls, force, owner, read, insert, update, dangerous bool
		if rows.Scan(&name, &rls, &force, &owner, &read, &insert, &update, &dangerous) != nil {
			rows.Close()
			return errors.New("Grow catalog unreadable")
		}
		metadata := name == "schema_migrations" || name == "schema_attestation"
		if !tables[name] || !owner || (!metadata && (!rls || !force)) ||
			(metadata && (rls || force)) || dangerous || update ||
			read != contains(selectTables, name) || insert != contains(insertTables, name) {
			rows.Close()
			return fmt.Errorf("unsafe Grow relation or table grants: %s", name)
		}
		delete(tables, name)
	}
	err = rows.Err()
	rows.Close()
	if err != nil || len(tables) != 0 {
		return errors.New("Grow relation inventory mismatch")
	}
	rows, err = tx.QueryContext(ctx, `SELECT c.relname,a.attname,
 has_column_privilege(current_user,c.oid,a.attnum,'SELECT'),
 has_column_privilege(current_user,c.oid,a.attnum,'INSERT'),
 has_column_privilege(current_user,c.oid,a.attnum,'UPDATE'),
 has_column_privilege(current_user,c.oid,a.attnum,'REFERENCES')
 OR EXISTS(SELECT 1 FROM aclexplode(a.attacl) acl WHERE acl.grantee=0)
 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace JOIN pg_attribute a ON a.attrelid=c.oid
 WHERE n.nspname='grow_private' AND c.relkind='r' AND a.attnum>0 AND NOT a.attisdropped`)
	if err != nil {
		return errors.New("Grow column grants unavailable")
	}
	for rows.Next() {
		var table, col string
		var read, insert, update, reference bool
		if rows.Scan(&table, &col, &read, &insert, &update, &reference) != nil ||
			read != contains(selectTables, table) ||
			insert != (contains(insertTables, table) || contains(insertColumns[table], col)) ||
			update != contains(updateColumns[table], col) || reference {
			rows.Close()
			return fmt.Errorf("unsafe Grow column grants: %s.%s", table, col)
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return errors.New("Grow column grant inspection failed")
	}
	// Only attested read helpers and the constrained administration function
	// are available to the runtime.
	err = tx.QueryRowContext(ctx, `SELECT coalesce(bool_and(
 p.proowner=n.nspowner AND NOT(o.rolsuper OR o.rolbypassrls OR o.rolcreaterole OR o.rolcreatedb OR o.rolreplication)
 AND has_function_privilege(current_user,p.oid,'EXECUTE')=(p.proname IN ('current_tenant','schema_snapshot','admin_change','plant_write','record_cultivation','sensor_change','record_signed_observation','record_manual_observation','record_harvest','inventory_change','inventory_transfer','save_harvest_plan','dashboard_local_workflow'))
 AND NOT EXISTS (SELECT 1 FROM aclexplode(coalesce(p.proacl,acldefault('f',p.proowner))) a WHERE a.grantee=0 AND a.privilege_type='EXECUTE')),false)
 FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace JOIN pg_roles o ON o.oid=p.proowner
 WHERE n.nspname='grow_private'`).Scan(&safe)
	if err != nil || !safe {
		return errors.New("unsafe Grow function owner or grants")
	}
	return tx.Commit()
}

// GrantInventory exposes no credentials; used by the test to reconcile the
// explicit operator grant manifest with the compiled startup contract.
func GrantInventory() []string {
	result := []string{"SELECT:migration_readiness"}
	for _, table := range selectTables {
		result = append(result, "SELECT:"+table)
	}
	for _, table := range insertTables {
		result = append(result, "INSERT:"+table)
	}
	for table, cols := range insertColumns {
		result = append(result, "INSERT:"+table+"("+strings.Join(cols, ",")+")")
	}
	for table, cols := range updateColumns {
		result = append(result, "UPDATE:"+table+"("+strings.Join(cols, ",")+")")
	}
	sort.Strings(result)
	return result
}

package dashboard

import (
	"context"
	"database/sql"
	"errors"
)

// VerifyIdentityPrivileges is deliberately scoped to the authentication
// tables. Enrollment is an operator task, not a web runtime capability.
func VerifyIdentityPrivileges(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return errors.New("identity database required")
	}
	var safeRole bool
	err := db.QueryRowContext(ctx, `SELECT NOT(rolsuper OR rolbypassrls OR rolcreaterole OR rolcreatedb)
FROM pg_roles WHERE rolname=current_user`).Scan(&safeRole)
	if err != nil || !safeRole {
		return errors.New("unsafe identity runtime role")
	}
	var count int
	var safeTables bool
	err = db.QueryRowContext(ctx, `SELECT count(*),coalesce(bool_and(
 c.relrowsecurity AND c.relforcerowsecurity AND NOT pg_has_role(current_user,c.relowner,'MEMBER')
 AND has_table_privilege(current_user,c.oid,'SELECT')
 AND NOT has_table_privilege(current_user,c.oid,'DELETE')
 AND NOT has_table_privilege(current_user,c.oid,'TRUNCATE')
 AND CASE
 WHEN c.relname IN ('memberships','dashboard_identities','dashboard_account_bindings')
 THEN NOT has_any_column_privilege(current_user,c.oid,'INSERT')
 AND NOT has_any_column_privilege(current_user,c.oid,'UPDATE')
 WHEN c.relname='dashboard_sessions'
 THEN has_table_privilege(current_user,c.oid,'INSERT')
 AND has_column_privilege(current_user,c.oid,'revoked_at','UPDATE')
 AND NOT EXISTS (SELECT 1 FROM pg_attribute a WHERE a.attrelid=c.oid AND a.attnum>0
 AND NOT a.attisdropped AND a.attname<>'revoked_at'
 AND has_column_privilege(current_user,c.oid,a.attnum,'UPDATE'))
 WHEN c.relname='dashboard_action_requests'
 THEN has_table_privilege(current_user,c.oid,'INSERT')
 AND NOT has_any_column_privilege(current_user,c.oid,'UPDATE')
 ELSE false END),false)
FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
WHERE n.nspname='grow_private' AND c.relname IN
('memberships','dashboard_identities','dashboard_account_bindings','dashboard_sessions','dashboard_action_requests')`).Scan(&count, &safeTables)
	if err != nil || count != 5 || !safeTables {
		return errors.New("identity schema or runtime grants unsafe")
	}
	return nil
}

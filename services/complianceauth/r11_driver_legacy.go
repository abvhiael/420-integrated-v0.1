//go:build !compliance_strict_postgres

package complianceauth

import "database/sql"

const R11StrictPostgres = false

// Legacy repository tests and development consumers only. The supported
// operational and recovery binaries require the separately locked strict profile.
func OpenR11PostgresSQL(dsn string)(*sql.DB,error){return sql.Open("postgres",dsn)}

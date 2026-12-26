//go:build grow_database_integration

package storage

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/lib/pq"
)

const tenantA = "aaaaaaaa-1111-4111-8111-111111111111"
const tenantB = "bbbbbbbb-2222-4222-8222-222222222222"
const facilityA = "aaaaaaaa-3333-4333-8333-333333333333"
const facilityB = "bbbbbbbb-3333-4333-8333-333333333333"

func openDB(t *testing.T, name string) *sql.DB {
	t.Helper()
	dsn := os.Getenv(name)
	if dsn == "" {
		t.Fatalf("%s required", name)
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err = db.Ping(); err != nil {
		t.Fatal(err)
	}
	return db
}

func scope(t *testing.T, db *sql.DB, tenant string, fn func(*sql.Tx)) {
	t.Helper()
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err = tx.Exec("SELECT set_config('grow.tenant_id',$1,true)", tenant); err != nil {
		t.Fatal(err)
	}
	fn(tx)
}

func denied(t *testing.T, err error, code string) {
	t.Helper()
	if pe, ok := err.(*pq.Error); !ok || string(pe.Code) != code {
		t.Fatalf("wanted SQLSTATE %s, got %v", code, err)
	}
}

func TestR04AttestationIsolationAndRollback(t *testing.T) {
	db := openDB(t, "GROW_DATABASE_RUNTIME_DSN")
	owner := openDB(t, "GROW_MIGRATION_DATABASE_URL")
	admin := openDB(t, "GROW_DATABASE_ADMIN_DSN")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	if err := VerifyRuntime(ctx, db); err != nil {
		t.Fatal(err)
	}
	for name, unsafe := range map[string]*sql.DB{"migration owner": owner, "superuser": admin} {
		t.Run(name, func(t *testing.T) {
			if VerifyRuntime(ctx, unsafe) == nil {
				t.Fatal("unsafe role admitted")
			}
		})
	}
	t.Run("unsafe role and dirty connection", func(t *testing.T) {
		for _, change := range []struct{ do, undo string }{
			{"ALTER ROLE grow_r04_runtime BYPASSRLS", "ALTER ROLE grow_r04_runtime NOBYPASSRLS"},
			{"ALTER ROLE grow_r04_runtime CREATEDB", "ALTER ROLE grow_r04_runtime NOCREATEDB"},
			{"GRANT grow_r04_owner TO grow_r04_runtime", "REVOKE grow_r04_owner FROM grow_r04_runtime"},
		} {
			if _, err := admin.Exec(change.do); err != nil {
				t.Fatal(err)
			}
			err := VerifyRuntime(ctx, db)
			if _, restore := admin.Exec(change.undo); restore != nil {
				t.Fatal(restore)
			}
			if err == nil {
				t.Fatalf("unsafe runtime admitted: %s", change.do)
			}
		}
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)
		if _, err := db.Exec("SELECT set_config('grow.tenant_id',$1,false)", tenantA); err != nil {
			t.Fatal(err)
		}
		err := VerifyRuntime(ctx, db)
		if _, reset := db.Exec("RESET grow.tenant_id"); reset != nil {
			t.Fatal(reset)
		}
		if err == nil {
			t.Fatal("dirty pooled startup connection accepted")
		}
	})
	t.Run("ledger and catalog tampering", func(t *testing.T) {
		for _, change := range []struct {
			do, undo string
		}{
			{"UPDATE grow_private.schema_migrations SET checksum=repeat('0',64) WHERE version='0001_initial'", ""},
			{"ALTER TABLE grow_private.facilities NO FORCE ROW LEVEL SECURITY", "ALTER TABLE grow_private.facilities FORCE ROW LEVEL SECURITY"},
			{"CREATE POLICY extra_open ON grow_private.facilities USING(true)", "DROP POLICY extra_open ON grow_private.facilities"},
			{"ALTER TABLE grow_private.harvest_records DROP CONSTRAINT harvest_plant_scope_fk", "ALTER TABLE grow_private.harvest_records ADD CONSTRAINT harvest_plant_scope_fk FOREIGN KEY(tenant_id,plant_id,facility_id,zone_id) REFERENCES grow_private.plants(tenant_id,plant_id,facility_id,zone_id)"},
			{"GRANT UPDATE(balance) ON grow_private.inventory_lots_v2 TO grow_r04_runtime", "REVOKE UPDATE(balance) ON grow_private.inventory_lots_v2 FROM grow_r04_runtime"},
			{"GRANT SELECT ON grow_private.schema_migrations TO grow_r04_runtime", "REVOKE SELECT ON grow_private.schema_migrations FROM grow_r04_runtime"},
			{"GRANT INSERT ON grow_private.memberships TO grow_r04_runtime", "REVOKE INSERT ON grow_private.memberships FROM grow_r04_runtime"},
			{"GRANT EXECUTE ON FUNCTION grow_private.apply_inventory_ledger_v2() TO grow_r04_runtime", "REVOKE EXECUTE ON FUNCTION grow_private.apply_inventory_ledger_v2() FROM grow_r04_runtime"},
		} {
			undo := change.undo
			if undo == "" {
				var original string
				if err := owner.QueryRow("SELECT checksum FROM grow_private.schema_migrations WHERE version='0001_initial'").Scan(&original); err != nil {
					t.Fatal(err)
				}
				undo = "UPDATE grow_private.schema_migrations SET checksum='" + original + "' WHERE version='0001_initial'"
			}
			if _, err := owner.Exec(change.do); err != nil {
				t.Fatal(err)
			}
			err := VerifyRuntime(ctx, db)
			if _, restore := owner.Exec(undo); restore != nil {
				t.Fatal(restore)
			}
			if err == nil {
				t.Fatalf("unsafe state admitted: %s", change.do)
			}
			if err := VerifyRuntime(ctx, db); err != nil {
				t.Fatalf("restored schema rejected: %v", err)
			}
		}
	})
	t.Run("unscoped and pooled concurrency", func(t *testing.T) {
		db.SetMaxOpenConns(4)
		db.SetMaxIdleConns(4)
		var wg sync.WaitGroup
		errs := make(chan error, 24)
		for i := 0; i < 24; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				tenant := tenantA
				if i%2 != 0 {
					tenant = tenantB
				}
				tx, err := db.BeginTx(ctx, nil)
				if err != nil {
					errs <- err
					return
				}
				defer tx.Rollback()
				var count int
				if err = tx.QueryRow("SELECT count(*) FROM grow_private.facilities").Scan(&count); err != nil || count != 0 {
					errs <- fmt.Errorf("unscoped read: %d %v", count, err)
					return
				}
				if _, err = tx.Exec("SELECT set_config('grow.tenant_id',$1,true)", tenant); err != nil {
					errs <- err
					return
				}
				var actual string
				if err = tx.QueryRow("SELECT tenant_id::text FROM grow_private.facilities").Scan(&actual); err != nil || actual != tenant {
					errs <- fmt.Errorf("tenant mismatch: %s %v", actual, err)
					return
				}
				if i%3 == 0 {
					err = tx.Rollback()
				} else {
					err = tx.Commit()
				}
				if err != nil {
					errs <- err
				}
			}(i)
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			t.Error(err)
		}
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)
		for _, tenant := range []string{tenantA, tenantB, tenantA} {
			scope(t, db, tenant, func(tx *sql.Tx) {
				var count int
				if err := tx.QueryRow("SELECT count(*) FROM grow_private.facilities").Scan(&count); err != nil || count != 1 {
					t.Fatalf("scoped read %d %v", count, err)
				}
			})
			var count int
			if err := db.QueryRow("SELECT count(*) FROM grow_private.facilities").Scan(&count); err != nil || count != 0 {
				t.Fatalf("pooled connection scope leaked %d %v", count, err)
			}
		}
	})
	t.Run("owner forced RLS and cross-tenant writes", func(t *testing.T) {
		var count int
		if err := owner.QueryRow("SELECT count(*) FROM grow_private.facilities").Scan(&count); err != nil || count != 0 {
			t.Fatalf("owner RLS bypass %d %v", count, err)
		}
		scope(t, db, tenantA, func(tx *sql.Tx) {
			_, err := tx.Exec("INSERT INTO grow_private.facilities(tenant_id,facility_id,name) VALUES($1,gen_random_uuid(),'denied')", tenantB)
			denied(t, err, "42501")
		})
		scope(t, db, tenantA, func(tx *sql.Tx) {
			_, err := tx.Exec("INSERT INTO grow_private.rooms(tenant_id,facility_id,room_id,name) VALUES($1,$2,gen_random_uuid(),'denied')", tenantA, facilityB)
			denied(t, err, "23503")
		})
		scope(t, db, tenantA, func(tx *sql.Tx) {
			_, err := tx.Exec("UPDATE grow_private.facilities SET name='not committed' WHERE tenant_id=$1", tenantA)
			if err != nil {
				t.Fatal(err)
			}
		})
		scope(t, db, tenantA, func(tx *sql.Tx) {
			var name string
			if err := tx.QueryRow("SELECT name FROM grow_private.facilities WHERE facility_id=$1", facilityA).Scan(&name); err != nil || name != "Facility A" {
				t.Fatalf("rollback failed: %s %v", name, err)
			}
		})
	})
	t.Run("least privilege and append-only balance", func(t *testing.T) {
		for _, statement := range []string{
			"UPDATE grow_private.inventory_lots_v2 SET balance=99",
			"INSERT INTO grow_private.inventory_lots_v2(tenant_id,lot_id,balance) VALUES(gen_random_uuid(),gen_random_uuid(),99)",
			"UPDATE grow_private.memberships SET role='OWNER'",
			"INSERT INTO grow_private.dashboard_account_bindings(tenant_id,subject_id,app_subject) VALUES(gen_random_uuid(),'forged',gen_random_uuid())",
			"SELECT * FROM grow_private.schema_migrations",
			"UPDATE grow_private.schema_migrations SET checksum='forged'",
			"UPDATE grow_private.schema_attestation SET fingerprint=repeat('a',64)",
			"DELETE FROM grow_private.inventory_ledger_v2",
			"TRUNCATE grow_private.facilities",
			"CREATE TABLE grow_private.forbidden(id integer)",
		} {
			scope(t, db, tenantA, func(tx *sql.Tx) {
				_, err := tx.Exec(statement)
				denied(t, err, "42501")
			})
		}
		scope(t, db, tenantA, func(tx *sql.Tx) {
			_, err := tx.Exec(`INSERT INTO grow_private.inventory_ledger_v2
(tenant_id,event_id,lot_id,facility_id,zone_id,kind,quantity,reason,actor_subject,source,idempotency_key,occurred_at)
VALUES($1,gen_random_uuid(),'aaaaaaaa-0000-4000-8000-000000000321',$2,'aaaaaaaa-4444-4444-8444-444444444444',
'RECEIVE',5,'test','owner','fixture','r04-stock',now())`, tenantA, facilityA)
			if err != nil {
				t.Fatal(err)
			}
			var balance float64
			if err := tx.QueryRow("SELECT balance FROM grow_private.inventory_lots_v2").Scan(&balance); err != nil || balance != 5 {
				t.Fatalf("trigger-mediated balance: %v %v", balance, err)
			}
		})
	})
	t.Run("same tenant wrong zone rejected", func(t *testing.T) {
		scope(t, db, tenantA, func(tx *sql.Tx) {
			_, err := tx.Exec(`INSERT INTO grow_private.harvest_records
(tenant_id,harvest_id,facility_id,zone_id,plant_id,weight_grams,harvested_at,actor_subject,source,idempotency_key)
VALUES($1,gen_random_uuid(),$2,'aaaaaaaa-4444-4444-8444-444444444445','aaaaaaaa-6666-4666-8666-666666666666',10,now(),'owner','fixture','r04-harvest')`, tenantA, facilityA)
			denied(t, err, "23503")
		})
		scope(t, db, tenantA, func(tx *sql.Tx) {
			_, err := tx.Exec(`INSERT INTO grow_private.inventory_ledger_v2
(tenant_id,event_id,lot_id,facility_id,zone_id,kind,quantity,reason,actor_subject,source,idempotency_key,occurred_at)
VALUES($1,gen_random_uuid(),'aaaaaaaa-0000-4000-8000-000000000321',$2,'aaaaaaaa-4444-4444-8444-444444444445',
'RECEIVE',5,'test','owner','fixture','r04-wrong-zone',now())`, tenantA, facilityA)
			// Existing trigger also enforces parent scope, so either composite
			// FK or trigger check may reject before commit.
			if pe, ok := err.(*pq.Error); !ok || (string(pe.Code) != "23503" && string(pe.Code) != "23514") {
				t.Fatalf("wrong-zone inventory allowed: %v", err)
			}
		})
	})
}

func TestR04RestoredDatabase(t *testing.T) {
	db := openDB(t, "GROW_DATABASE_RESTORED_DSN")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := VerifyRuntime(ctx, db); err != nil {
		t.Fatal(err)
	}
	scope(t, db, tenantA, func(tx *sql.Tx) {
		var name string
		if err := tx.QueryRow("SELECT name FROM grow_private.facilities WHERE facility_id=$1", facilityA).Scan(&name); err != nil || name != "Facility A" {
			t.Fatalf("restored tenant fixture: %s %v", name, err)
		}
	})
}

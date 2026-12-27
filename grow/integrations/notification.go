package integrations

import (
	"context"
	"database/sql"
	"time"

	"github.com/420integrated/420-integrated/notifications/grownotice"
)

type NotificationAdapter struct {
	Client *grownotice.Client
}

func (n NotificationAdapter) Send(ctx context.Context, d Delivery) (Receipt, error) {
	if n.Client == nil {
		return Receipt{}, ErrDenied
	}
	r, signed, err := n.Client.Send(ctx, grownotice.Event{
		Tenant: d.TenantID, Facility: d.FacilityID, Zone: d.ZoneID,
		EventID: d.EventID, Kind: d.Kind, SourceID: d.SourceID, Subject: d.RequestedBy,
	})
	if err != nil {
		return Receipt{}, err
	}
	return Receipt{Status: r.Status, ID: r.ID, Proof: signed.Payload, Signature: signed.Signature}, nil
}

// VerifyWorker checks the actual database login, bound tenant, and minimal
// worker privileges. A caller-provided worker label cannot grant access.
func (s SQLStore) VerifyWorker(ctx context.Context, tenant, worker string) error {
	if worker == "" || !grownotice.ValidTenant(tenant) {
		return ErrDenied
	}
	return s.tx(ctx, tenant, func(tx *sql.Tx) error {
		var scope string
		if err := tx.QueryRowContext(ctx, "SELECT grow_private.notification_worker_scope()::text").Scan(&scope); err != nil || scope != tenant {
			return ErrDenied
		}
		var safe bool
		if err := tx.QueryRowContext(ctx, `SELECT current_user=session_user
 AND NOT has_schema_privilege(current_user,'grow_private','CREATE')
 AND NOT has_schema_privilege(current_user,'public','CREATE')
 AND NOT has_database_privilege(current_user,current_database(),'CREATE')
 AND NOT has_database_privilege(current_user,current_database(),'TEMP')
 AND NOT EXISTS(SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace
 WHERE n.nspname='grow_private' AND c.relkind IN ('r','v') AND (has_any_column_privilege(current_user,c.oid,'SELECT,INSERT,UPDATE,REFERENCES') OR has_table_privilege(current_user,c.oid,'DELETE,TRUNCATE,TRIGGER')))
 AND NOT EXISTS(SELECT 1 FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace
 WHERE n.nspname='grow_private' AND has_function_privilege(current_user,p.oid,'EXECUTE')<>(p.proname IN ('notification_worker_scope','notification_claim','notification_begin','notification_complete')))`).Scan(&safe); err != nil || !safe {
			return ErrDenied
		}
		return nil
	})
}

// Run polls durably queued work. No in-memory delivery success is synthesized.
// The observer receives classified outcomes only, never tenant or event data.
func (s Service) Run(ctx context.Context, tenant, worker string, interval time.Duration, observe func(error)) error {
	if interval < time.Second || s.Worker == nil || s.Notifier == nil {
		return ErrDenied
	}
	if err := s.Worker.VerifyWorker(ctx, tenant, worker); err != nil {
		return ErrDenied
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		attempt, cancel := context.WithTimeout(ctx, 30*time.Second)
		err := s.Dispatch(attempt, tenant, worker, time.Time{})
		cancel()
		if observe != nil {
			observe(err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

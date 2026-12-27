package integrations

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type SQLStore struct {
	DB *sql.DB
}

func (s SQLStore) tx(ctx context.Context, tenant string, fn func(*sql.Tx) error) error {
	if s.DB == nil || tenant == "" {
		return ErrDenied
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "SELECT set_config('grow.tenant_id',$1,true)", tenant); err != nil {
		return err
	}
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (s SQLStore) OptIn(ctx context.Context, scope Scope, facility, zone string, enabled bool) error {
	return s.tx(ctx, scope.TenantID, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `INSERT INTO grow_private.integration_opt_ins
(tenant_id,facility_id,zone_id,actor_subject,enabled)
VALUES($1::uuid,$2::uuid,$3::uuid,$4,$5)
ON CONFLICT(tenant_id,facility_id,zone_id,actor_subject)
DO UPDATE SET enabled=EXCLUDED.enabled,updated_at=now()`,
			scope.TenantID, facility, zone, scope.Principal.SubjectID, enabled)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrConflict
		}
		return nil
	})
}

func (s SQLStore) Queue(ctx context.Context, event Event, actor string) error {
	return s.tx(ctx, event.TenantID, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `INSERT INTO grow_private.integration_outbox
(tenant_id,event_id,facility_id,zone_id,kind,source_id,requested_by,created_at)
VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5,$6::uuid,$7,$8)
ON CONFLICT DO NOTHING`, event.TenantID, event.ID, event.FacilityID, event.ZoneID,
			event.Kind, event.SourceID, actor, event.CreatedAt)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrConflict
		}
		return nil
	})
}

// Claim uses the database clock and a fresh fencing token per attempt.
// The no-work path commits terminal expiry cleanup instead of rolling it back.
func (s SQLStore) Claim(ctx context.Context, tenant, worker string) (Delivery, error) {
	var out Delivery
	if worker == "" {
		return out, ErrDenied
	}
	err := s.tx(ctx, tenant, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, `SELECT tenant_id,facility_id,zone_id,event_id,kind,source_id,requested_by,claim_token,lease_until
FROM grow_private.notification_claim()`).Scan(&out.TenantID, &out.FacilityID, &out.ZoneID, &out.EventID,
			&out.Kind, &out.SourceID, &out.RequestedBy, &out.ClaimToken, &out.LeaseUntil)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return err
	})
	if err != nil {
		return Delivery{}, err
	}
	if out.EventID == "" {
		return Delivery{}, ErrIdle
	}
	return out, nil
}

// Deliver holds the current membership and consent locks for a bounded send.
// A crashed process releases the transaction; the durable lease and stable
// downstream idempotency key permit recovery without a second delivery.
func (s SQLStore) Deliver(ctx context.Context, d Delivery, send func(context.Context) (Receipt, error)) error {
	if send == nil {
		return ErrDenied
	}
	var outcome error
	err := s.tx(ctx, d.TenantID, func(tx *sql.Tx) error {
		var admitted bool
		if err := tx.QueryRowContext(ctx, `SELECT grow_private.notification_begin($1::uuid,$2,$3::uuid,$4::uuid,$5,$6::uuid,$7)`,
			d.EventID, d.ClaimToken, d.FacilityID, d.ZoneID, d.Kind, d.SourceID, d.RequestedBy).Scan(&admitted); err != nil {
			return err
		}
		if !admitted {
			outcome = ErrDenied
			return nil
		}
		sendCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		receipt, sendErr := send(sendCtx)
		if sendErr != nil || !validReceipt(receipt) {
			receipt = Receipt{Status: "retry"}
			outcome = ErrRetry
		} else if receipt.Status != "delivered" {
			outcome = ErrRetry
			if receipt.Status == "suppressed" {
				outcome = ErrDenied
			}
		}
		var completed bool
		if err := tx.QueryRowContext(ctx, `SELECT grow_private.notification_complete($1::uuid,$2,$3,$4,$5,$6)`,
			d.EventID, d.ClaimToken, receipt.Status, receipt.ID, receipt.Proof, receipt.Signature).Scan(&completed); err != nil {
			return err
		}
		if !completed {
			return ErrConflict
		}
		return nil
	})
	if err != nil {
		return err
	}
	return outcome
}

func validReceipt(r Receipt) bool {
	switch r.Status {
	case "delivered", "pending", "permanent_failure", "suppressed":
		return len(r.ID) > 0 && len(r.ID) <= 128 && len(r.Proof) > 0 && len(r.Proof) <= 8192 && len(r.Signature) > 0 && len(r.Signature) <= 128
	default:
		return false
	}
}

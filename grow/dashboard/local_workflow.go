package dashboard

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/420integrated/420-integrated/grow/assistance"
	"github.com/420integrated/420-integrated/grow/integrations"
	"github.com/420integrated/420-integrated/grow/security"
)

// The provider-neutral service contracts remain the validation boundary. These
// dashboard-specific stores override only local mutations; provider/worker
// operations are not reachable from this adapter.
type localWorkflows struct {
	db        *sql.DB
	requestID string
}

func (s localWorkflows) mutate(ctx context.Context, tenant, actor, op, facility, zone, target, parent, kind string) error {
	if s.db == nil || !tenantUUID.MatchString(facility) || !tenantUUID.MatchString(zone) || !tenantUUID.MatchString(s.requestID) {
		return ErrPageScope
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "SELECT set_config('grow.tenant_id',$1,true)", tenant); err != nil {
		return err
	}
	var accepted bool
	if err = tx.QueryRowContext(ctx, `SELECT grow_private.dashboard_local_workflow($1,$2,$3::uuid,$4::uuid,$5::uuid,NULLIF($6,'')::uuid,NULLIF($7,'')::uuid,$8)`,
		op, actor, s.requestID, facility, zone, target, parent, kind).Scan(&accepted); err != nil || !accepted {
		return errors.New("local workflow denied")
	}
	return tx.Commit()
}

type localAdvice struct {
	assistance.SQLStore
	localWorkflows
}

func (s localAdvice) SetConsent(ctx context.Context, scope assistance.Scope, consentID, facility, zone string, granted bool) error {
	op := "advice.withdraw"
	if granted {
		op = "advice.consent"
		if consentID != s.requestID {
			return assistance.ErrInvalid
		}
	}
	return s.mutate(ctx, scope.TenantID, scope.Principal.SubjectID, op, facility, zone, consentID, "", "")
}

func (s localAdvice) Enqueue(ctx context.Context, in assistance.Input, actor string) error {
	if in.JobID != s.requestID {
		return assistance.ErrInvalid
	}
	return s.mutate(ctx, in.TenantID, actor, "advice.submit", in.FacilityID, in.ZoneID, in.SourceID, in.ConsentID, in.SourceKind)
}

type localNotifications struct {
	integrations.SQLStore
	localWorkflows
}

func (s localNotifications) OptIn(ctx context.Context, scope integrations.Scope, facility, zone string, enabled bool) error {
	op := "notifications.opt_out"
	if enabled {
		op = "notifications.opt_in"
	}
	return s.mutate(ctx, scope.TenantID, scope.Principal.SubjectID, op, facility, zone, "", "", "")
}

func (s localNotifications) Queue(ctx context.Context, in integrations.Event, actor string) error {
	if in.ID != s.requestID {
		return integrations.ErrInvalid
	}
	return s.mutate(ctx, in.TenantID, actor, "notifications.queue", in.FacilityID, in.ZoneID, in.SourceID, "", in.Kind)
}

func (a SQLActions) localWorkflow(r *http.Request, session Session, section string, in ActionInput) error {
	grant, err := a.grant(r, session)
	if err != nil {
		return err
	}
	principal := security.Principal{Authenticated: true, SubjectID: session.SubjectID}
	store := localWorkflows{db: a.DB, requestID: in.RequestID}
	ctx, now := r.Context(), time.Now().UTC()
	switch section + "." + in.Operation {
	case "advice.consent", "advice.withdraw", "advice.submit":
		svc := assistance.New(localAdvice{SQLStore: assistance.SQLStore{DB: a.DB}, localWorkflows: store})
		scope := assistance.Scope{TenantID: session.TenantID, Principal: principal, Grant: grant}
		switch in.Operation {
		case "consent":
			return svc.Consent(ctx, scope, in.RequestID, in.FacilityID, in.ZoneID, true)
		case "withdraw":
			return svc.Consent(ctx, scope, in.SourceID, in.FacilityID, in.ZoneID, false)
		default:
			return svc.Submit(ctx, scope, assistance.Input{TenantID: session.TenantID, FacilityID: in.FacilityID, ZoneID: in.ZoneID,
				JobID: in.RequestID, Purpose: "CULTIVATION_ADVICE", SourceKind: in.Kind, SourceID: in.SourceID, ConsentID: in.ParentID, RequestedAt: now}, now)
		}
	case "notifications.opt_in", "notifications.opt_out", "notifications.queue":
		svc := integrations.Service{Store: localNotifications{SQLStore: integrations.SQLStore{DB: a.DB}, localWorkflows: store}}
		scope := integrations.Scope{TenantID: session.TenantID, Principal: principal, Grant: grant}
		if in.Operation == "queue" {
			return svc.Queue(ctx, scope, integrations.Event{TenantID: session.TenantID, FacilityID: in.FacilityID, ZoneID: in.ZoneID,
				ID: in.RequestID, Kind: in.Kind, SourceID: in.SourceID, CreatedAt: now}, now)
		}
		return svc.SetOptIn(ctx, scope, in.FacilityID, in.ZoneID, in.Operation == "opt_in")
	default:
		return ErrPageScope
	}
}

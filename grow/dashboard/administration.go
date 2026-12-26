package dashboard

import (
	"errors"
	"net/http"
	"strings"
)

// Administrative mutations, current authority, revision and request replay
// protection commit in a single tenant-scoped database transaction.
func (a SQLActions) administrative(r *http.Request, s Session, section string, in ActionInput) error {
	cookie, err := singleCookie(r, CookieName)
	if err != nil {
		return err
	}
	parts := strings.Split(cookie.Value, ".")
	if len(parts) != 3 || parts[0] != s.TenantID || !tenantUUID.MatchString(parts[1]) {
		return errors.New("invalid administrative session")
	}
	var operation, target string
	switch section {
	case "administration":
		switch in.Operation {
		case "rename_tenant":
			operation = "tenant.rename"
		case "invite", "delegate", "activate", "suspend", "revoke":
			operation = "member." + in.Operation
			target = in.SubjectID
		default:
			return errors.New("unsupported administration action")
		}
	case "facilities":
		if in.Kind != "FACILITY" && in.Kind != "ROOM" && in.Kind != "ZONE" {
			return errors.New("invalid hierarchy kind")
		}
		if in.Operation != "create" && in.Operation != "rename" {
			return errors.New("invalid hierarchy action")
		}
		operation = strings.ToLower(in.Kind) + "." + in.Operation
		target = in.ID
	default:
		return errors.New("invalid administration section")
	}
	tx, err := a.DB.BeginTx(r.Context(), nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(r.Context(), "SELECT set_config('grow.tenant_id',$1,true)", s.TenantID); err != nil {
		return err
	}
	_, err = tx.ExecContext(r.Context(), `SELECT grow_private.admin_change(
$1,$2::uuid,$3,$4,$5,NULLIF($6,'')::uuid,NULLIF($7,'')::uuid,NULLIF($8,'')::uuid,$9,$10,$11::uuid)`,
		s.SubjectID, parts[1], operation, target, in.Role, in.FacilityID, in.ZoneID, in.ParentID, in.Label, in.Revision, in.RequestID)
	if err != nil {
		return err
	}
	return tx.Commit()
}

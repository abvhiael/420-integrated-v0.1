package dashboard

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const CookieName = "__Host-grow_session"
const accountCookie = "__Host-app420_session"

var appSubjectUUID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// The production verifier is the pinned, confidential 420Grow app gateway.
// Current re-introspects the central account and parent/app session each time.
type accountVerifier interface {
	Current(context.Context, *http.Request) (string, error)
}

type SQLAuthenticator struct {
	DB      *sql.DB
	account accountVerifier
}

func singleCookie(r *http.Request, name string) (*http.Cookie, error) {
	var found *http.Cookie
	for _, c := range r.Cookies() {
		if c.Name == name {
			if found != nil {
				return nil, errors.New("ambiguous session cookie")
			}
			found = c
		}
	}
	if found == nil {
		return nil, errors.New("missing session cookie")
	}
	return found, nil
}

func (a SQLAuthenticator) accountBinding(r *http.Request) (string, []byte, error) {
	if a.account == nil {
		return "", nil, errors.New("420ID authority required")
	}
	cookie, err := singleCookie(r, accountCookie)
	if err != nil {
		return "", nil, err
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(cookie.Value)
	if err != nil || len(raw) != 32 || len(cookie.Value) != 43 {
		return "", nil, errors.New("invalid 420ID app cookie")
	}
	subject, err := a.account.Current(r.Context(), r)
	if err != nil || !appSubjectUUID.MatchString(subject) {
		return "", nil, errors.New("active Grow-scoped 420ID account required")
	}
	hash := sha256.Sum256([]byte("420grow-app-session-v1:" + cookie.Value))
	return subject, hash[:], nil
}

// Issue requires both live authorities and the operator-managed mapping.
// A fresh sign-in rotates existing sessions for this tenant/member/certificate.
func (a SQLAuthenticator) Issue(r *http.Request, sessionID string, now time.Time) (*http.Cookie, error) {
	if a.DB == nil || !tenantUUID.MatchString(sessionID) {
		return nil, errors.New("private database and session identifier required")
	}
	tenant, subject, fingerprint, certExpiry, err := verifiedLeaf(r, now)
	if err != nil {
		return nil, err
	}
	account, binding, err := a.accountBinding(r)
	if err != nil {
		return nil, err
	}
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return nil, err
	}
	secret := hex.EncodeToString(random)
	hash := sha256.Sum256([]byte(secret))
	ctx := r.Context()
	tx, err := a.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "SELECT set_config('grow.tenant_id',$1,true)", tenant); err != nil {
		return nil, err
	}
	// Serialize issuance and local enrollment/state changes for this member.
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1::text || ':' || $2::text,420303))", tenant, subject); err != nil {
		return nil, err
	}
	var active bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(
SELECT 1 FROM grow_private.memberships m
JOIN grow_private.dashboard_identities i ON i.tenant_id=m.tenant_id AND i.subject_id=m.subject_id
JOIN grow_private.dashboard_account_bindings b ON b.tenant_id=m.tenant_id AND b.subject_id=m.subject_id
WHERE m.tenant_id=$1::uuid AND m.subject_id=$2 AND m.state='ACTIVE'
AND i.cert_fingerprint=$3 AND i.enabled AND i.revoked_at IS NULL
AND b.app_subject=$4::uuid AND b.enabled AND b.revoked_at IS NULL)`, tenant, subject, fingerprint, account).Scan(&active)
	if err != nil || !active {
		return nil, errors.New("inactive or unmapped identity")
	}
	expiry := now.UTC().Add(8 * time.Hour)
	if certExpiry.Before(expiry) {
		expiry = certExpiry.UTC()
	}
	if _, err = tx.ExecContext(ctx, `UPDATE grow_private.dashboard_sessions SET revoked_at=clock_timestamp()
WHERE tenant_id=$1::uuid AND subject_id=$2 AND identity_fingerprint=$3 AND revoked_at IS NULL`, tenant, subject, fingerprint); err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO grow_private.dashboard_sessions
(tenant_id,session_id,subject_id,token_hash,issued_at,expires_at,identity_fingerprint,account_subject,account_session_hash)
VALUES($1::uuid,$2::uuid,$3,$4,$5,$6,$7,$8::uuid,$9)`, tenant, sessionID, subject, hash[:], now.UTC(), expiry, fingerprint, account, binding)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return &http.Cookie{Name: CookieName, Value: tenant + "." + sessionID + "." + secret,
		Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode,
		Expires: expiry, MaxAge: int(expiry.Sub(now).Seconds())}, nil
}

func (a SQLAuthenticator) Verify(r *http.Request) (Session, error) {
	if a.DB == nil {
		return Session{}, errors.New("private session database required")
	}
	tenant, subject, fingerprint, _, err := verifiedLeaf(r, time.Now())
	if err != nil {
		return Session{}, err
	}
	cookie, err := singleCookie(r, CookieName)
	if err != nil {
		return Session{}, err
	}
	parts := strings.Split(cookie.Value, ".")
	if len(parts) != 3 || parts[0] != tenant || !tenantUUID.MatchString(parts[1]) || len(parts[2]) != 64 {
		return Session{}, errors.New("malformed or cross-tenant session")
	}
	token, err := hex.DecodeString(parts[2])
	if err != nil || len(token) != 32 {
		return Session{}, errors.New("malformed token")
	}
	account, binding, err := a.accountBinding(r)
	if err != nil {
		return Session{}, err
	}
	hash := sha256.Sum256([]byte(parts[2]))
	tx, err := a.DB.BeginTx(r.Context(), nil)
	if err != nil {
		return Session{}, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(r.Context(), "SELECT set_config('grow.tenant_id',$1,true)", tenant); err != nil {
		return Session{}, err
	}
	var s Session
	var role string
	var facility, zone sql.NullString
	err = tx.QueryRowContext(r.Context(), `SELECT s.tenant_id::text,s.subject_id,s.expires_at,m.role,m.facility_id::text,m.zone_id::text
FROM grow_private.dashboard_sessions s
JOIN grow_private.memberships m ON m.tenant_id=s.tenant_id AND m.subject_id=s.subject_id
JOIN grow_private.dashboard_identities i ON i.tenant_id=s.tenant_id AND i.subject_id=s.subject_id
 AND i.cert_fingerprint=s.identity_fingerprint AND i.enabled AND i.revoked_at IS NULL
JOIN grow_private.dashboard_account_bindings b ON b.tenant_id=s.tenant_id AND b.subject_id=s.subject_id
 AND b.app_subject=s.account_subject AND b.enabled AND b.revoked_at IS NULL
WHERE s.tenant_id=$1::uuid AND s.session_id=$2::uuid AND s.token_hash=$3
AND s.subject_id=$4 AND s.identity_fingerprint=$5 AND s.account_subject=$6::uuid AND s.account_session_hash=$7
AND s.revoked_at IS NULL AND s.expires_at>clock_timestamp() AND m.state='ACTIVE'`,
		tenant, parts[1], hash[:], subject, fingerprint, account, binding).Scan(&s.TenantID, &s.SubjectID, &s.ExpiresAt, &role, &facility, &zone)
	if err != nil {
		return Session{}, errors.New("expired, revoked or invalid session")
	}
	if role != "OWNER" && role != "MANAGER" && role != "TECHNICIAN" && role != "REVIEWER" && role != "MAINTAINER" {
		return Session{}, errors.New("unknown membership role")
	}
	s.Role, s.FacilityID, s.ZoneID = role, facility.String, zone.String
	s.Sections = []string{"overview", "facilities", "plants", "genetics", "lineage", "plant_history", "environment", "cultivation", "harvests", "inventory", "advice", "notifications"}
	if role == "MAINTAINER" {
		s.Sections = []string{"equipment"}
	} else {
		if role != "REVIEWER" {
			s.Sections = append(s.Sections, "equipment")
		}
		switch role {
		case "OWNER", "MANAGER":
			s.Actions = []string{"facilities.create", "facilities.rename", "plants.create", "plants.transition", "plants.clone", "plants.link",
				"environment.register", "environment.revoke", "environment.record", "cultivation.record", "harvests.record", "harvests.plan", "harvests.export", "inventory.create", "inventory.adjust", "inventory.transfer",
				"inventory.export", "advice.review"}
		case "TECHNICIAN":
			s.Actions = []string{"plants.create", "plants.transition", "plants.clone", "plants.link", "environment.record", "cultivation.record", "harvests.record", "harvests.plan", "advice.review"}
		case "REVIEWER":
			s.Actions = []string{"inventory.export", "harvests.export"}
		}
	}
	if role == "OWNER" || role == "MANAGER" || role == "TECHNICIAN" {
		s.Actions = append(s.Actions, "advice.consent", "advice.withdraw", "advice.submit", "notifications.opt_in", "notifications.opt_out", "notifications.queue")
	}
	if zone.Valid {
		// A zone-scoped administrator may rename that zone, not create
		// another hierarchy node.
		actions := s.Actions[:0]
		for _, action := range s.Actions {
			if action != "facilities.create" {
				actions = append(actions, action)
			}
		}
		s.Actions = actions
	}
	if (role == "OWNER" || role == "MANAGER" || role == "TECHNICIAN") && !facility.Valid && !zone.Valid {
		s.Actions = append(s.Actions, "genetics.register")
	}
	if role == "OWNER" && !facility.Valid && !zone.Valid {
		s.Sections = append(s.Sections, "administration")
		s.Actions = append(s.Actions, "administration.rename_tenant", "administration.invite", "administration.delegate", "administration.activate", "administration.suspend", "administration.revoke")
	}
	if err = tx.Commit(); err != nil {
		return Session{}, err
	}
	return s, nil
}

func (a SQLAuthenticator) Revoke(ctx context.Context, tenant, sessionID, verifiedSubject string) error {
	if a.DB == nil || verifiedSubject == "" {
		return errors.New("authenticated subject required")
	}
	tx, err := a.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "SELECT set_config('grow.tenant_id',$1,true)", tenant); err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `UPDATE grow_private.dashboard_sessions
SET revoked_at=now() WHERE tenant_id=$1::uuid AND session_id=$2::uuid
AND subject_id=$3 AND revoked_at IS NULL`, tenant, sessionID, verifiedSubject)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("session already revoked or missing")
	}
	return tx.Commit()
}

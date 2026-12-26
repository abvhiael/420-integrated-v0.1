package dashboard

import (
	"bytes"
	"crypto/sha256"
	"crypto/tls"
	"database/sql"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var tenantUUID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
var subjectName = regexp.MustCompile(`^[A-Za-z0-9_.@:-]{1,180}$`)

// CertificateIdentity accepts only certificates already verified by the TLS
// handshake against the configured private operator CA. A matching SPIFFE SAN
// and active tenant/database fingerprint binding are both mandatory.
type CertificateIdentity struct{ DB *sql.DB }

// verifiedLeaf is the only certificate identity extraction boundary. It is
// applied to login and every subsequent private request, including resumed TLS.
func verifiedLeaf(r *http.Request, now time.Time) (string, string, []byte, time.Time, error) {
	deny := errors.New("verified Grow client certificate required")
	if r.TLS == nil || r.TLS.Version != tls.VersionTLS13 || len(r.TLS.PeerCertificates) == 0 {
		return "", "", nil, time.Time{}, deny
	}
	cert := r.TLS.PeerCertificates[0]
	if cert == nil || cert.IsCA || len(cert.Raw) == 0 || now.Before(cert.NotBefore) || !now.Before(cert.NotAfter) {
		return "", "", nil, time.Time{}, deny
	}
	verified := false
	for _, chain := range r.TLS.VerifiedChains {
		if len(chain) > 0 && chain[0] != nil && bytes.Equal(chain[0].Raw, cert.Raw) {
			verified = true
		}
	}
	if !verified || len(cert.URIs) != 1 || cert.URIs[0] == nil {
		return "", "", nil, time.Time{}, deny
	}
	uri := cert.URIs[0]
	if uri.Scheme != "spiffe" || uri.Host != "420integrated.org" || uri.User != nil ||
		uri.RawPath != "" || uri.RawQuery != "" || uri.Fragment != "" || uri.Opaque != "" || uri.ForceQuery {
		return "", "", nil, time.Time{}, deny
	}
	parts := strings.Split(uri.Path, "/")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "grow" || parts[2] != "tenants" ||
		parts[4] != "subjects" || !tenantUUID.MatchString(parts[3]) || !subjectName.MatchString(parts[5]) {
		return "", "", nil, time.Time{}, deny
	}
	fingerprint := sha256.Sum256(cert.Raw)
	return parts[3], parts[5], fingerprint[:], cert.NotAfter, nil
}

func (v CertificateIdentity) Authenticate(r *http.Request) (string, string, []byte, error) {
	if v.DB == nil {
		return "", "", nil, errors.New("certificate database required")
	}
	tenant, subject, fingerprint, _, err := verifiedLeaf(r, time.Now())
	if err != nil {
		return "", "", nil, err
	}
	tx, err := v.DB.BeginTx(r.Context(), nil)
	if err != nil {
		return "", "", nil, err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(r.Context(), "SELECT set_config('grow.tenant_id',$1,true)", tenant); err != nil {
		return "", "", nil, err
	}
	var permitted bool
	err = tx.QueryRowContext(r.Context(), `SELECT EXISTS(
SELECT 1 FROM grow_private.dashboard_identities i
JOIN grow_private.memberships m ON m.tenant_id=i.tenant_id AND m.subject_id=i.subject_id
WHERE i.tenant_id=$1::uuid AND i.subject_id=$2 AND i.cert_fingerprint=$3
AND i.enabled=true AND i.revoked_at IS NULL AND m.state='ACTIVE')`,
		tenant, subject, fingerprint).Scan(&permitted)
	if err != nil || !permitted {
		return "", "", nil, errors.New("certificate not enrolled or membership inactive")
	}
	if err = tx.Commit(); err != nil {
		return "", "", nil, err
	}
	return tenant, subject, fingerprint, nil
}

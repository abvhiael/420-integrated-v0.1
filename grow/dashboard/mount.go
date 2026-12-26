package dashboard

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/420integrated/420-integrated/grow/telemetry"
	gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
)

// MountPrivate installs the private API in a dedicated mux. It cannot be enabled
// without an explicitly supplied unprivileged PostgreSQL pool and server-side
// authenticated session authority. This never mounts on anonymous 420Location.
func MountPrivate(mux *http.ServeMux, db *sql.DB, account *gateway.Gateway) error {
	if account == nil || account.App.ID != "420grow" || account.App.Origin != "https://grow.420integrated.org" {
		return errors.New("Grow-specific confidential 420ID authority required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := VerifyIdentityPrivileges(ctx, db); err != nil {
		return err
	}
	return mountPrivate(mux, db, account)
}

func mountPrivate(mux *http.ServeMux, db *sql.DB, account accountVerifier) error {
	if mux == nil || db == nil || account == nil {
		return errors.New("private API requires its database and router")
	}
	auth := SQLAuthenticator{DB: db, account: account}
	service := PrivateServer{
		Login: func(w http.ResponseWriter, r *http.Request) error {
			id, err := uuidV4()
			if err != nil {
				return err
			}
			cookie, err := auth.Issue(r, id, time.Now().UTC())
			if err != nil {
				return err
			}
			http.SetCookie(w, cookie)
			return nil
		},
		Handler: Handler{Auth: auth, Reader: SQLReader{DB: db}},
		Actions: SQLActions{DB: db},
		Revoke: func(r *http.Request, session Session) error {
			c, err := singleCookie(r, CookieName)
			if err != nil {
				return err
			}
			parts := strings.Split(c.Value, ".")
			if len(parts) != 3 || parts[0] != session.TenantID {
				return errors.New("session scope mismatch")
			}
			return auth.Revoke(r.Context(), session.TenantID, parts[1], session.SubjectID)
		},
	}
	mux.Handle("/v1/private/telemetry/ingest", telemetry.DeviceHandler{Store: telemetry.SQLStore{DB: db}})
	mux.Handle("/v1/private/", service)
	return nil
}

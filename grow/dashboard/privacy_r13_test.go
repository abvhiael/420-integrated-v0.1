package dashboard

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type r13Auth struct {
	calls int
	value Session
}

func (a *r13Auth) Verify(_ *http.Request) (Session, error) {
	a.calls++
	return a.value, nil
}

func TestR13PrivateOriginMatrix(t *testing.T) {
	const canary = "R13-PRIVATE-CULTIVATION-CANARY"
	for _, tc := range []struct {
		name   string
		origin []string
		site   []string
		status int
	}{
		{name: "native client", status: 200},
		{name: "same origin", origin: []string{"https://grow.example"}, site: []string{"same-origin"}, status: 200},
		{name: "direct navigation", site: []string{"none"}, status: 200},
		{name: "same site wallet", site: []string{"same-site"}, status: 403},
		{name: "cross site", site: []string{"cross-site"}, status: 403},
		{name: "other app", origin: []string{"https://wallet.example"}, status: 403},
		{name: "null origin", origin: []string{"null"}, status: 403},
		{name: "duplicate origin", origin: []string{"https://grow.example", "https://grow.example"}, status: 403},
		{name: "duplicate fetch metadata", site: []string{"same-origin", "same-origin"}, status: 403},
		{name: "unknown fetch metadata", site: []string{"unknown"}, status: 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, path := range []string{"/v1/private/session", "/v1/private/dashboard/plants"} {
				auth := &r13Auth{value: Session{TenantID: "tenant", SubjectID: "owner", Sections: []string{"plants"}, ExpiresAt: time.Now().Add(time.Hour)}}
				srv := PrivateServer{Handler: Handler{Auth: auth, Reader: fakeReader{rows: []Item{{TenantID: "tenant", ID: "plant", Title: canary}}}}}
				req := httptest.NewRequest("GET", "https://grow.example"+path, nil)
				req.AddCookie(&http.Cookie{Name: CookieName, Value: "tenant.session.secret"})
				for _, v := range tc.origin {
					req.Header.Add("Origin", v)
				}
				for _, v := range tc.site {
					req.Header.Add("Sec-Fetch-Site", v)
				}
				w := httptest.NewRecorder()
				srv.ServeHTTP(w, req)
				if w.Code != tc.status || w.Header().Get("Cache-Control") != "no-store, private" || w.Header().Get("Cross-Origin-Resource-Policy") != "same-origin" || w.Header().Get("Access-Control-Allow-Origin") != "" {
					t.Fatalf("%s status=%d headers=%v", path, w.Code, w.Header())
				}
				if tc.status == 403 && (auth.calls != 0 || strings.Contains(w.Body.String(), canary) || strings.Contains(w.Body.String(), "tenantId")) {
					t.Fatal("cross-origin request reached private authority or returned private data")
				}
				if tc.status == 200 && path == "/v1/private/dashboard/plants" && !strings.Contains(w.Body.String(), canary) {
					t.Fatal("authorized private read lost")
				}
			}
		})
	}
}

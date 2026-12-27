package dashboard

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestR14RejectAmbiguousActionJSON(t *testing.T) {
	session := Session{TenantID: "tenant", SubjectID: "owner", Sections: []string{"plants"}, Actions: []string{"plants.create"}, ExpiresAt: time.Now().Add(time.Hour)}
	for _, tc := range []struct {
		name   string
		body   string
		status int
	}{
		{"canonical", `{"operation":"create","label":"safe"}`, 204},
		{"duplicate operation", `{"operation":"publish","operation":"create"}`, 400},
		{"duplicate facility", `{"operation":"create","facilityId":"one","facilityId":"two"}`, 400},
		{"escaped duplicate", `{"operation":"create","oper\u0061tion":"create"}`, 400},
		{"case alias", `{"operation":"create","Operation":"create"}`, 400},
		{"case-only field", `{"Operation":"create"}`, 400},
		{"null field", `{"operation":"create","label":null}`, 400},
		{"null object", "null", 400},
		{"array", `[{"operation":"create"}]`, 400},
		{"nested object", `{"operation":"create","label":{"label":"x"}}`, 400},
		{"trailing JSON", `{"operation":"create"}{}`, 400},
		{"unknown field", `{"operation":"create","tenantId":"foreign"}`, 400},
		{"invalid UTF-8", "{\"operation\":\"create\",\"label\":\"\xff\"}", 400},
		{"oversize", `{"operation":"create","label":"` + strings.Repeat("x", 8192) + `"}`, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spy := &r02ActionSpy{}
			srv := PrivateServer{Handler: Handler{Auth: fakeAuth{session: session}}, Actions: spy}
			r := httptest.NewRequest(http.MethodPost, "https://grow.example/v1/private/action/plants", strings.NewReader(tc.body))
			r.Header.Set("Origin", "https://grow.example")
			r.Header.Set("Sec-Fetch-Site", "same-origin")
			r.AddCookie(&http.Cookie{Name: CookieName, Value: "opaque"})
			r.Header.Set("X-CSRF-Token", csrfToken("opaque"))
			w := httptest.NewRecorder()
			srv.ServeHTTP(w, r)
			if w.Code != tc.status || (spy.calls == 1) != (tc.status == 204) {
				t.Fatalf("status=%d calls=%d want=%d", w.Code, spy.calls, tc.status)
			}
		})
	}
}

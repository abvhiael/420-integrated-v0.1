package dashboard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type r02ActionSpy struct{ calls int }

func (s *r02ActionSpy) Execute(_ *http.Request, _ Session, _ string, _ json.RawMessage) (ActionResult, error) {
	s.calls++
	return ActionResult{}, nil
}

func TestR02PrivateAuthorityBoundary(t *testing.T) {
	active := Session{TenantID: "tenant", SubjectID: "owner", Sections: []string{"plants", "inventory", "advice", "notifications"}, Actions: []string{"plants.create", "inventory.adjust", "advice.review"}, ExpiresAt: time.Now().Add(time.Hour)}
	for _, tc := range []struct {
		name, section, body, injected string
		status                        int
	}{
		{"valid local action", "plants", `{"operation":"create","label":"seed"}`, "", 204},
		{"claim", "plants", `{"operation":"claim"}`, "plants.claim", 403},
		{"chain write", "plants", `{"operation":"sendTransaction"}`, "plants.sendTransaction", 403},
		{"settlement", "inventory", `{"operation":"settle"}`, "inventory.settle", 403},
		{"publication", "notifications", `{"operation":"publish"}`, "notifications.publish", 403},
		{"advice execution", "advice", `{"operation":"execute"}`, "advice.execute", 403},
		{"wallet payload", "plants", `{"operation":"create","wallet":"0x123"}`, "", 400},
		{"signature payload", "plants", `{"operation":"create","signature":"0x123"}`, "", 400},
		{"public payload", "plants", `{"operation":"create","visibility":"PUBLIC"}`, "", 400},
		{"ownership payload", "plants", `{"operation":"create","owner":"0x123"}`, "", 400},
		{"settlement payload", "inventory", `{"operation":"adjust","settlement":{"amount":12}}`, "", 400},
		{"trailing JSON", "plants", `{"operation":"create"} {"operation":"publish"}`, "", 400},
		{"overbroad session", "plants", `{"operation":"create"}`, "inventory.settle", 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session := active
			session.Actions = append([]string(nil), active.Actions...)
			if tc.injected != "" {
				session.Actions = append(session.Actions, tc.injected)
			}
			spy := &r02ActionSpy{}
			srv := PrivateServer{Handler: Handler{Auth: fakeAuth{session: session}}, Actions: spy}
			req := httptest.NewRequest("POST", "https://grow.example/v1/private/action/"+tc.section, strings.NewReader(tc.body))
			req.Header.Set("Origin", "https://grow.example")
			cookie := &http.Cookie{Name: CookieName, Value: "tenant.session.secret"}
			req.AddCookie(cookie)
			req.Header.Set("X-CSRF-Token", csrfToken(cookie.Value))
			w := httptest.NewRecorder()
			srv.ServeHTTP(w, req)
			if w.Code != tc.status || (spy.calls == 1) != (tc.status == 204) {
				t.Fatalf("status %d, adapter calls %d; want status %d", w.Code, spy.calls, tc.status)
			}
			if w.Header().Get("Cache-Control") != "no-store, private" {
				t.Fatal("private response cacheable")
			}
		})
	}
}

func TestR02SessionDoesNotAdvertiseProtocolAuthority(t *testing.T) {
	session := Session{TenantID: "tenant", SubjectID: "owner", Sections: []string{"inventory"}, Actions: []string{"inventory.settle"}, ExpiresAt: time.Now().Add(time.Hour)}
	srv := PrivateServer{Handler: Handler{Auth: fakeAuth{session: session}}}
	req := httptest.NewRequest("GET", "https://grow.example/v1/private/session", nil)
	req.AddCookie(&http.Cookie{Name: CookieName, Value: "tenant.session.secret"})
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)
	if w.Code != 403 || strings.Contains(w.Body.String(), "inventory.settle") {
		t.Fatalf("advertised authority: %d %s", w.Code, w.Body.String())
	}
}

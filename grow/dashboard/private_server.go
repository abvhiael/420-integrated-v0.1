package dashboard

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/420integrated/420-integrated/grow/assistance"
)

type ActionResult struct {
	CSV      []byte
	Filename string
}

type Actions interface {
	Execute(*http.Request, Session, string, json.RawMessage) (ActionResult, error)
}

type PrivateServer struct {
	Handler Handler
	Actions Actions
	Revoke  func(*http.Request, Session) error
	Login   func(http.ResponseWriter, *http.Request) error
}

// CSRF tokens bind state-changing requests to the unreadable, Host-only session
// cookie. Both the Origin and token must be valid; remote redirects are rejected.
func csrfToken(cookieValue string) string {
	digest := sha256.Sum256([]byte("420grow-private-csrf-v1:" + cookieValue))
	return hex.EncodeToString(digest[:])
}
func samePrivateOrigin(r *http.Request) bool {
	return r.TLS != nil && r.Host != "" && len(r.Header.Values("Origin")) == 1 &&
		r.Header.Get("Origin") == "https://"+r.Host &&
		(len(r.Header.Values("Sec-Fetch-Site")) == 0 ||
			len(r.Header.Values("Sec-Fetch-Site")) == 1 && r.Header.Get("Sec-Fetch-Site") == "same-origin")
}

// Private read requests may be direct native clients or same-origin browser
// requests. Same-site sibling apps are not the Grow origin and cannot use
// browser ambient credentials to request private records.
func privateReadOrigin(r *http.Request) bool {
	origins := r.Header.Values("Origin")
	if len(origins) > 1 || len(origins) == 1 && (r.TLS == nil || origins[0] != "https://"+r.Host) {
		return false
	}
	sites := r.Header.Values("Sec-Fetch-Site")
	return len(sites) == 0 || len(sites) == 1 && (sites[0] == "same-origin" || sites[0] == "none")
}

func verifyCSRF(r *http.Request) bool {
	if !samePrivateOrigin(r) || len(r.Header.Values("X-CSRF-Token")) != 1 {
		return false
	}
	cookie, err := singleCookie(r, CookieName)
	if err != nil {
		return false
	}
	header, err := hex.DecodeString(r.Header.Get("X-CSRF-Token"))
	if err != nil || len(header) != 32 {
		return false
	}
	want, _ := hex.DecodeString(csrfToken(cookie.Value))
	return subtle.ConstantTimeCompare(header, want) == 1
}

// Only these application-local operations may be delegated to an Actions adapter.
// A session assertion is a restriction on this set, never a new authority.
func localAction(section, operation string) bool {
	switch section + "." + operation {
	case "administration.rename_tenant", "administration.invite", "administration.delegate",
		"administration.activate", "administration.suspend", "administration.revoke",
		"facilities.create", "facilities.rename", "plants.create", "plants.transition", "plants.clone", "plants.link", "genetics.register",
		"environment.register", "environment.revoke", "environment.record", "cultivation.record", "harvests.record", "harvests.plan", "harvests.export", "inventory.create", "inventory.adjust", "inventory.transfer",
		"inventory.export", "advice.review", "advice.consent", "advice.withdraw", "advice.submit", "notifications.opt_in", "notifications.opt_out", "notifications.queue":
		return true
	default:
		return false
	}
}

func localSessionActions(session Session) bool {
	seen := make(map[string]bool, len(session.Actions))
	for _, action := range session.Actions {
		section, operation, ok := strings.Cut(action, ".")
		if !ok || !localAction(section, operation) || seen[action] {
			return false
		}
		scoped := false
		for _, allowed := range session.Sections {
			if allowed == section {
				scoped = true
				break
			}
		}
		if !scoped {
			return false
		}
		seen[action] = true
	}
	return true
}

func (s PrivateServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store, private")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	if (r.Method == http.MethodGet || r.Method == http.MethodHead) && !privateReadOrigin(r) {
		http.Error(w, "private origin forbidden", http.StatusForbidden)
		return
	}
	if r.URL.Path == "/v1/private/login" {
		if r.Method != "POST" || !samePrivateOrigin(r) {
			http.Error(w, "private login forbidden", http.StatusForbidden)
			return
		}
		if s.Login == nil {
			http.Error(w, "login unavailable", http.StatusServiceUnavailable)
			return
		}
		if err := s.Login(w, r); err != nil {
			http.Error(w, "verified certificate or active membership required", http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.URL.Path == "/v1/private/logout" {
		if r.Method != "POST" || !verifyCSRF(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if s.Handler.Auth == nil || s.Revoke == nil {
			http.Error(w, "private service unavailable", http.StatusServiceUnavailable)
			return
		}
		session, err := s.Handler.Auth.Verify(r)
		if err != nil || session.TenantID == "" || session.SubjectID == "" || !session.ExpiresAt.After(time.Now()) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if err = s.Revoke(r, session); err != nil {
			http.Error(w, "logout unavailable", http.StatusServiceUnavailable)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: CookieName, Value: "", Path: "/", MaxAge: -1, Expires: time.Unix(0, 0), Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		w.WriteHeader(http.StatusNoContent)
		return
	}
	const prefix = "/v1/private/action/"
	if strings.HasPrefix(r.URL.Path, prefix) {
		if r.Method != "POST" || !verifyCSRF(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if s.Handler.Auth == nil || s.Actions == nil {
			http.Error(w, "private action service unavailable", http.StatusServiceUnavailable)
			return
		}
		session, err := s.Handler.Auth.Verify(r)
		if err != nil || session.TenantID == "" || session.SubjectID == "" || !session.ExpiresAt.After(time.Now()) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		section := strings.TrimPrefix(r.URL.Path, prefix)
		if !known[section] {
			http.NotFound(w, r)
			return
		}
		authorized := false
		for _, s := range session.Sections {
			if s == section {
				authorized = true
				break
			}
		}
		if !authorized {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 8192)
		var body json.RawMessage
		decoder := json.NewDecoder(r.Body)
		if err = decoder.Decode(&body); err != nil || len(body) == 0 || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		// Validate the complete request before an adapter sees it. Unknown fields
		// (such as wallet, signature, public visibility or settlement payloads)
		// cannot be smuggled through an otherwise permitted local operation.
		var request ActionInput
		input := json.NewDecoder(strings.NewReader(string(body)))
		input.DisallowUnknownFields()
		if input.Decode(&request) != nil || request.Operation == "" {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		if !localSessionActions(session) || !localAction(section, request.Operation) {
			http.Error(w, "action not authorized", http.StatusForbidden)
			return
		}
		allowedAction := false
		for _, v := range session.Actions {
			if v == section+"."+request.Operation {
				allowedAction = true
				break
			}
		}
		if !allowedAction {
			http.Error(w, "action not authorized", http.StatusForbidden)
			return
		}
		result, err := s.Actions.Execute(r, session, section, body)
		if err != nil {
			http.Error(w, "action unavailable or denied", http.StatusForbidden)
			return
		}
		if len(result.CSV) > 0 {
			if len(result.CSV) > maxDashboardCSV || !strings.HasSuffix(result.Filename, ".csv") {
				http.Error(w, "invalid export", http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			filename := "grow-inventory.csv"
			if section == "harvests" {
				filename = "grow-harvest.csv"
			}
			w.Header().Set("Content-Disposition", "attachment; filename=\""+filename+"\"")
			_, _ = w.Write(result.CSV)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.URL.Path == "/v1/private/session" && r.Method == "GET" {
		// The session service's JSON contract is preserved, with a derived
		// CSRF proof readable only to the already authenticated same-origin page.
		if s.Handler.Auth == nil {
			http.Error(w, "unavailable", 503)
			return
		}
		session, err := s.Handler.Auth.Verify(r)
		if err != nil || session.TenantID == "" || session.SubjectID == "" || !session.ExpiresAt.After(time.Now()) {
			http.Error(w, "unauthorized", 401)
			return
		}
		if !localSessionActions(session) {
			http.Error(w, "invalid session", 403)
			return
		}
		cookie, err := singleCookie(r, CookieName)
		if err != nil {
			http.Error(w, "unauthorized", 401)
			return
		}
		sections := make([]string, 0, len(session.Sections))
		seen := map[string]bool{}
		for _, v := range session.Sections {
			if !known[v] || seen[v] {
				http.Error(w, "invalid session", 403)
				return
			}
			seen[v] = true
			sections = append(sections, v)
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{"version": "grow-private-v1", "authenticated": true, "tenantId": session.TenantID, "subjectId": session.SubjectID, "sections": sections, "expiresAt": session.ExpiresAt.UTC().Format(time.RFC3339Nano), "csrf": csrfToken(cookie.Value), "actions": append([]string{}, session.Actions...), "role": session.Role, "facilityId": session.FacilityID, "zoneId": session.ZoneID, "externalFeatures": assistance.ExternalFeatures()})
		return
	}
	s.Handler.ServeHTTP(w, r)
}

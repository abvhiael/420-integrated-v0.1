//go:build grow_integration && grow_identity_integration

package dashboard

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	gateway "github.com/420integrated/420-integrated/services/420id/app-gateway"
)

const r03Host = "grow.420integrated.org"
const r03Origin = "https://" + r03Host
const r03Tenant = "cccccccc-1111-4111-8111-111111111111"
const r03OtherTenant = "dddddddd-2222-4222-8222-222222222222"

type r03Account struct {
	subject string
	app     string
	active  bool
}

type r03Provider struct {
	mu       sync.Mutex
	codes    map[string]r03Account
	tokens   map[string]r03Account
	outage   bool
	requests int
}

func (p *r03Provider) RoundTrip(r *http.Request) (*http.Response, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.requests++
	if p.outage {
		return nil, errors.New("fixture identity authority unavailable")
	}
	name, _, ok := r.BasicAuth()
	if r.URL.Scheme != "https" || r.URL.Host != "auth.420integrated.org" || r.Method != "POST" || !ok || name != "420grow" {
		return nil, errors.New("incorrect confidential authority")
	}
	var data map[string]string
	if json.NewDecoder(r.Body).Decode(&data) != nil {
		return nil, errors.New("invalid provider request")
	}
	var result any
	switch r.URL.Path {
	case "/v1/sso/token":
		account, exists := p.codes[data["code"]]
		if !exists || data["redirectUri"] != r03Origin+"/420id-api/auth/callback" || len(data["codeVerifier"]) != 43 {
			return nil, errors.New("invalid confidential code exchange")
		}
		delete(p.codes, data["code"])
		token := sha256.Sum256([]byte("token:" + data["code"]))
		encoded := base64.RawURLEncoding.EncodeToString(token[:])
		p.tokens[encoded] = account
		result = map[string]any{"accessToken": encoded, "tokenType": "Bearer", "session": map[string]any{
			"id": "aaaaaaaa-1111-4111-8111-111111111111", "subject": map[string]string{"app": account.app, "sub": account.subject},
			"method": "sso", "issuedAt": time.Now().UTC(), "expiresAt": time.Now().Add(time.Hour).UTC(), "idleUntil": time.Now().Add(time.Hour).UTC(),
		}}
	case "/v1/sso/introspect":
		account, exists := p.tokens[data["token"]]
		if !exists || !account.active {
			result = map[string]any{"active": false}
		} else {
			result = map[string]any{"active": true, "subject": map[string]string{"app": account.app, "sub": account.subject},
				"method": "sso", "expiresAt": time.Now().Add(time.Hour).UTC(), "idleUntil": time.Now().Add(time.Hour).UTC()}
		}
	case "/v1/sso/revoke":
		account := p.tokens[data["token"]]
		account.active = false
		p.tokens[data["token"]] = account
		result = map[string]any{"revoked": true}
	default:
		return nil, errors.New("unexpected provider route")
	}
	raw, _ := json.Marshal(result)
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(bytes.NewReader(raw))}, nil
}

type r03Browser struct {
	client  *http.Client
	address string
}

func (b r03Browser) request(t *testing.T, method, path, body string, csrf string, cookies ...*http.Cookie) (int, string, http.Header, []*http.Cookie) {
	t.Helper()
	r, err := http.NewRequest(method, b.address+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	r.Host = r03Host
	if method == "POST" {
		r.Header.Set("Origin", r03Origin)
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		r.Header.Set("Content-Type", "application/json")
	}
	if csrf != "" {
		r.Header.Set("X-CSRF-Token", csrf)
	}
	for _, cookie := range cookies {
		if cookie != nil {
			r.AddCookie(cookie)
		}
	}
	resp, err := b.client.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(raw), resp.Header, resp.Cookies()
}

func r03FindCookie(t *testing.T, cookies []*http.Cookie, name string) *http.Cookie {
	t.Helper()
	for _, cookie := range cookies {
		if cookie.Name == name && cookie.Value != "" {
			return cookie
		}
	}
	t.Fatalf("missing %s", name)
	return nil
}

func r03AppLogin(t *testing.T, b r03Browser, provider *r03Provider, subject string, sequence int) (*http.Cookie, string) {
	t.Helper()
	seed := sha256.Sum256([]byte(fmt.Sprintf("r03-code-%d", sequence)))
	code := base64.RawURLEncoding.EncodeToString(seed[:])
	provider.mu.Lock()
	provider.codes[code] = r03Account{subject: subject, app: "420grow", active: true}
	provider.mu.Unlock()
	status, _, headers, cookies := b.request(t, "GET", "/420id-api/auth/start", "", "")
	if status != 303 {
		t.Fatalf("app login start: %d", status)
	}
	location, err := url.Parse(headers.Get("Location"))
	if err != nil || location.Host != "auth.420integrated.org" || location.Query().Get("app") != "420grow" {
		t.Fatal("wrong central authorization origin or application")
	}
	flow := r03FindCookie(t, cookies, gateway.CookieFlow)
	path := "/420id-api/auth/callback?code=" + code + "&state=" + url.QueryEscape(location.Query().Get("state"))
	status, _, _, cookies = b.request(t, "GET", path, "", "", flow)
	if status != 303 {
		t.Fatalf("app callback: %d", status)
	}
	app := r03FindCookie(t, cookies, gateway.CookieSession)
	if !app.HttpOnly || !app.Secure {
		t.Fatal("unsafe account cookie")
	}
	if status, _, _, _ := b.request(t, "GET", path, "", "", flow); status != 401 {
		t.Fatalf("OAuth callback replay accepted: %d", status)
	}
	token := sha256.Sum256([]byte("token:" + code))
	return app, base64.RawURLEncoding.EncodeToString(token[:])
}

func r03Unlock(t *testing.T, b r03Browser, account *http.Cookie) *http.Cookie {
	t.Helper()
	status, body, _, cookies := b.request(t, "POST", "/v1/private/login", "", "", account)
	if status != 204 {
		t.Fatalf("dual login: %d %s", status, body)
	}
	cookie := r03FindCookie(t, cookies, CookieName)
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode || cookie.Path != "/" {
		t.Fatal("unsafe Grow session cookie")
	}
	return cookie
}

func TestR03RealGatewayTLSRoleAndRevocationMatrix(t *testing.T) {
	db := integrationDB(t)
	ctx := context.Background()
	admin, err := sql.Open("postgres", os.Getenv("GROW_MIGRATION_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	ssoDB, err := sql.Open("postgres", os.Getenv("GROW_420ID_TEST_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	defer ssoDB.Close()
	if err := VerifyIdentityPrivileges(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := VerifyIdentityPrivileges(ctx, admin); err == nil {
		t.Fatal("operator role accepted as application runtime")
	}
	provider := &r03Provider{codes: map[string]r03Account{}, tokens: map[string]r03Account{}}
	cfg := gateway.Config{AppID: "420grow", DB: ssoDB, ClientSecret: bytes.Repeat([]byte{31}, 32),
		SessionKey: bytes.Repeat([]byte{32}, 32), TrustedTLSProxy: true, Client: &http.Client{Transport: provider}}
	g, err := gateway.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Ready(ctx); err != nil {
		t.Fatal(err)
	}
	cfg.AppID = "420mail"
	wrongGateway, err := gateway.New(cfg)
	if err != nil || MountPrivate(http.NewServeMux(), db, wrongGateway) == nil || MountPrivate(http.NewServeMux(), db, nil) == nil {
		t.Fatal("wrong application or missing gateway accepted")
	}
	mux := http.NewServeMux()
	if err := MountPrivate(mux, db, g); err != nil {
		t.Fatal(err)
	}
	mux.Handle(gateway.APIPath, g)
	now := time.Now()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	ca, err = x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(ca)
	srv := httptest.NewUnstartedServer(mux)
	srv.TLS = &tls.Config{MinVersion: tls.VersionTLS13, ClientAuth: tls.VerifyClientCertIfGiven, ClientCAs: pool}
	srv.StartTLS()
	defer srv.Close()
	browser := func(cert *tls.Certificate) r03Browser {
		tr := srv.Client().Transport.(*http.Transport).Clone()
		tr.TLSClientConfig.MinVersion = tls.VersionTLS13
		if cert != nil {
			tr.TLSClientConfig.Certificates = []tls.Certificate{*cert}
		}
		t.Cleanup(tr.CloseIdleConnections)
		return r03Browser{address: srv.URL, client: &http.Client{Transport: tr, Timeout: 10 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	}
	enrollCert := func(tenant, local string, serial int64) (r03Browser, []byte) {
		t.Helper()
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		uri, err := url.Parse("spiffe://420integrated.org/grow/tenants/" + tenant + "/subjects/" + local)
		if err != nil {
			t.Fatal(err)
		}
		leaf := &x509.Certificate{SerialNumber: big.NewInt(serial), NotBefore: now.Add(-time.Minute), NotAfter: now.Add(30 * time.Minute),
			KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}, URIs: []*url.URL{uri}}
		der, err := x509.CreateCertificate(rand.Reader, leaf, ca, &key.PublicKey, caKey)
		if err != nil {
			t.Fatal(err)
		}
		fp := sha256.Sum256(der)
		if _, err = admin.Exec("INSERT INTO grow_private.dashboard_identities(tenant_id,subject_id,cert_fingerprint) VALUES($1,$2,$3)", tenant, local, fp[:]); err != nil {
			t.Fatal(err)
		}
		return browser(&tls.Certificate{Certificate: [][]byte{der, caDER}, PrivateKey: key}), fp[:]
	}
	for _, tenant := range []string{r03Tenant, r03OtherTenant} {
		if _, err := admin.Exec("INSERT INTO grow_private.tenants(tenant_id,name,jurisdiction) VALUES($1,'R03 identity fixture','CA-SK')", tenant); err != nil {
			t.Fatal(err)
		}
	}
	type member struct {
		tenant, local, subject, role string
		browser                      r03Browser
		app, grow                    *http.Cookie
		token                        string
		fp                           []byte
	}
	members := make([]member, 0, 6)
	for i, role := range []string{"OWNER", "MANAGER", "TECHNICIAN", "REVIEWER", "MAINTAINER", "OWNER"} {
		tenant := r03Tenant
		if i == 5 {
			tenant = r03OtherTenant
		}
		local := fmt.Sprintf("r03-member-%d", i)
		subject := fmt.Sprintf("eeeeeeee-0000-4000-8000-%012d", i+1)
		if _, err := admin.Exec("INSERT INTO grow_private.memberships(tenant_id,subject_id,role,state) VALUES($1,$2,$3,'ACTIVE')", tenant, local, role); err != nil {
			t.Fatal(err)
		}
		if _, err := admin.Exec("INSERT INTO grow_private.dashboard_account_bindings(tenant_id,subject_id,app_subject) VALUES($1,$2,$3)", tenant, local, subject); err != nil {
			t.Fatal(err)
		}
		b, fp := enrollCert(tenant, local, int64(i+2))
		app, token := r03AppLogin(t, b, provider, subject, i+1)
		grow := r03Unlock(t, b, app)
		members = append(members, member{tenant: tenant, local: local, subject: subject, role: role, browser: b, app: app, grow: grow, token: token, fp: fp})
	}
	for _, m := range members {
		t.Run("role-"+m.role+"-"+m.local, func(t *testing.T) {
			status, body, _, _ := m.browser.request(t, "GET", "/v1/private/session", "", "", m.app, m.grow)
			if status != 200 {
				t.Fatalf("session read: %d %s", status, body)
			}
			var session struct {
				TenantID  string
				SubjectID string
				Sections  []string
				Actions   []string
				CSRF      string
			}
			if json.Unmarshal([]byte(body), &session) != nil || session.TenantID != m.tenant || session.SubjectID != m.local || session.CSRF != csrfToken(m.grow.Value) {
				t.Fatal("tenant identity projection mismatch")
			}
			wantActionSet := map[string][]string{
				"OWNER":      {"administration.rename_tenant", "administration.invite", "administration.delegate", "administration.activate", "administration.suspend", "administration.revoke", "facilities.create", "facilities.rename", "plants.create", "plants.transition", "plants.clone", "plants.link", "genetics.register", "environment.register", "environment.revoke", "environment.record", "cultivation.record", "harvests.record", "harvests.plan", "harvests.export", "inventory.create", "inventory.adjust", "inventory.transfer", "inventory.export", "advice.review", "advice.consent", "advice.withdraw", "advice.submit", "notifications.opt_in", "notifications.opt_out", "notifications.queue"},
				"MANAGER":    {"facilities.create", "facilities.rename", "plants.create", "plants.transition", "plants.clone", "plants.link", "genetics.register", "environment.register", "environment.revoke", "environment.record", "cultivation.record", "harvests.record", "harvests.plan", "harvests.export", "inventory.create", "inventory.adjust", "inventory.transfer", "inventory.export", "advice.review", "advice.consent", "advice.withdraw", "advice.submit", "notifications.opt_in", "notifications.opt_out", "notifications.queue"},
				"TECHNICIAN": {"plants.create", "plants.transition", "plants.clone", "plants.link", "genetics.register", "environment.record", "cultivation.record", "harvests.record", "harvests.plan", "advice.review", "advice.consent", "advice.withdraw", "advice.submit", "notifications.opt_in", "notifications.opt_out", "notifications.queue"},
				"REVIEWER":   {"inventory.export", "harvests.export"},
				"MAINTAINER": {},
			}[m.role]
			wantActions := len(wantActionSet)
			for _, allowed := range wantActionSet {
				found := false
				for _, actual := range session.Actions {
					if actual == allowed {
						found = true
					}
				}
				if !found {
					t.Fatalf("role missing action %s", allowed)
				}
			}
			wantSections := map[string]int{"OWNER": 14, "MANAGER": 13, "TECHNICIAN": 13, "REVIEWER": 12, "MAINTAINER": 1}[m.role]
			if len(session.Actions) != wantActions || len(session.Sections) != wantSections {
				t.Fatalf("role matrix mismatch: %v %v", session.Actions, session.Sections)
			}
			for _, section := range []string{"overview", "equipment", "plants"} {
				want := 200
				if m.role == "REVIEWER" && section == "equipment" || m.role == "MAINTAINER" && section != "equipment" {
					want = 403
				}
				if status, _, _, _ := m.browser.request(t, "GET", "/v1/private/dashboard/"+section, "", "", m.app, m.grow); status != want {
					t.Fatalf("%s: %d want %d", section, status, want)
				}
			}
			if m.role == "MANAGER" || m.role == "TECHNICIAN" || m.role == "REVIEWER" || m.role == "MAINTAINER" {
				body := fmt.Sprintf(`{"operation":"create","kind":"FACILITY","label":"R03 role test","requestId":"aaaaaaaa-0000-4000-8000-%012d"}`, len(m.local)+int(m.local[len(m.local)-1]))
				want := 403
				if m.role == "MANAGER" {
					want = 204
				}
				if status, _, _, _ := m.browser.request(t, "POST", "/v1/private/action/facilities", body, session.CSRF, m.app, m.grow); status != want {
					t.Fatalf("role-specific facility action %d want %d", status, want)
				}
			}
			if status, _, _, _ := m.browser.request(t, "POST", "/v1/private/action/equipment", `{"operation":"execute"}`, session.CSRF, m.app, m.grow); status != 403 {
				t.Fatalf("authority operation accepted: %d", status)
			}
		})
	}
	owner := members[0]
	plain := browser(nil)
	assertRead := func(b r03Browser, want int, cookies ...*http.Cookie) {
		t.Helper()
		status, body, _, _ := b.request(t, "GET", "/v1/private/session", "", "", cookies...)
		if status != want {
			t.Fatalf("session decision %d want %d: %s", status, want, body)
		}
	}
	t.Run("credential-replay-and-account-scope", func(t *testing.T) {
		assertRead(plain, 401, owner.app, owner.grow)
		assertRead(owner.browser, 401, owner.grow)
		assertRead(owner.browser, 401, owner.app)
		assertRead(owner.browser, 401, owner.app, owner.app, owner.grow)
		assertRead(owner.browser, 401, owner.app, owner.grow, owner.grow)
		assertRead(members[1].browser, 401, owner.app, owner.grow)
		assertRead(members[5].browser, 401, owner.app, owner.grow)
		assertRead(owner.browser, 401, members[1].app, owner.grow)
		otherLeaf, _ := enrollCert(owner.tenant, owner.local, 30)
		assertRead(otherLeaf, 401, owner.app, owner.grow)
		if status, _, _, _ := owner.browser.request(t, "POST", "/v1/private/login", "", "", members[1].app); status != 401 {
			t.Fatalf("unmapped account login: %d", status)
		}
		if status, _, _, _ := plain.request(t, "POST", "/v1/private/login", "", "", owner.app); status != 401 {
			t.Fatalf("account-only login: %d", status)
		}
	})
	t.Run("provider-outage-and-cross-app-introspection", func(t *testing.T) {
		provider.mu.Lock()
		provider.outage = true
		provider.mu.Unlock()
		assertRead(owner.browser, 401, owner.app, owner.grow)
		provider.mu.Lock()
		provider.outage = false
		provider.mu.Unlock()
		assertRead(owner.browser, 200, owner.app, owner.grow)
		other := members[1]
		provider.mu.Lock()
		account := provider.tokens[other.token]
		account.app = "420mail"
		provider.tokens[other.token] = account
		provider.mu.Unlock()
		assertRead(other.browser, 401, other.app, other.grow)
	})
	t.Run("action-replay-rotation-and-local-revocation", func(t *testing.T) {
		request := `{"operation":"create","kind":"FACILITY","label":"R03 one-shot action","requestId":"aaaaaaaa-0000-4000-8000-000000000901"}`
		path := "/v1/private/action/facilities"
		if status, _, _, _ := owner.browser.request(t, "POST", path, request, "", owner.app, owner.grow); status != 403 {
			t.Fatalf("missing CSRF: %d", status)
		}
		if status, _, _, _ := owner.browser.request(t, "POST", path, request, csrfToken(owner.grow.Value), owner.app, owner.grow); status != 204 {
			t.Fatalf("first private mutation: %d", status)
		}
		if status, _, _, _ := owner.browser.request(t, "POST", path, request, csrfToken(owner.grow.Value), owner.app, owner.grow); status != 403 {
			t.Fatalf("action replay: %d", status)
		}
		old := owner.grow
		owner.grow = r03Unlock(t, owner.browser, owner.app)
		assertRead(owner.browser, 401, owner.app, old)
		if status, _, _, _ := owner.browser.request(t, "POST", path, request, csrfToken(owner.grow.Value), owner.app, owner.grow); status != 403 {
			t.Fatalf("cross-session replay: %d", status)
		}
		var count int
		if err := admin.QueryRow("SELECT count(*) FROM grow_private.facilities WHERE tenant_id=$1 AND name='R03 one-shot action'", owner.tenant).Scan(&count); err != nil || count != 1 {
			t.Fatalf("replay changed private data: %d %v", count, err)
		}
		if _, err := admin.Exec("UPDATE grow_private.memberships SET state='SUSPENDED' WHERE tenant_id=$1 AND subject_id=$2", owner.tenant, owner.local); err != nil {
			t.Fatal(err)
		}
		assertRead(owner.browser, 401, owner.app, owner.grow)
		if _, err := admin.Exec("UPDATE grow_private.memberships SET state='ACTIVE' WHERE tenant_id=$1 AND subject_id=$2", owner.tenant, owner.local); err != nil {
			t.Fatal(err)
		}
		assertRead(owner.browser, 401, owner.app, owner.grow)
		owner.grow = r03Unlock(t, owner.browser, owner.app)
		if status, _, _, _ := owner.browser.request(t, "POST", "/v1/private/logout", "", csrfToken(owner.grow.Value), owner.app, owner.grow); status != 204 {
			t.Fatalf("private logout: %d", status)
		}
		assertRead(owner.browser, 401, owner.app, owner.grow)
		owner.grow = r03Unlock(t, owner.browser, owner.app)
	})
	t.Run("central-suspension-new-login-and-mapping-revocation", func(t *testing.T) {
		provider.mu.Lock()
		account := provider.tokens[owner.token]
		account.active = false
		provider.tokens[owner.token] = account
		provider.mu.Unlock()
		assertRead(owner.browser, 401, owner.app, owner.grow)
		old := owner.grow
		owner.app, owner.token = r03AppLogin(t, owner.browser, provider, owner.subject, 20)
		assertRead(owner.browser, 401, owner.app, old)
		owner.grow = r03Unlock(t, owner.browser, owner.app)
		if _, err := admin.Exec("UPDATE grow_private.dashboard_account_bindings SET enabled=false WHERE tenant_id=$1 AND subject_id=$2", owner.tenant, owner.local); err != nil {
			t.Fatal(err)
		}
		assertRead(owner.browser, 401, owner.app, owner.grow)
		if _, err := admin.Exec("UPDATE grow_private.dashboard_account_bindings SET enabled=true WHERE tenant_id=$1 AND subject_id=$2", owner.tenant, owner.local); err != nil {
			t.Fatal(err)
		}
		assertRead(owner.browser, 401, owner.app, owner.grow)
		owner.grow = r03Unlock(t, owner.browser, owner.app)
		if _, err := admin.Exec("UPDATE grow_private.dashboard_identities SET enabled=false,revoked_at=now() WHERE tenant_id=$1 AND subject_id=$2 AND cert_fingerprint=$3", owner.tenant, owner.local, owner.fp); err != nil {
			t.Fatal(err)
		}
		assertRead(owner.browser, 401, owner.app, owner.grow)
		if status, _, _, _ := owner.browser.request(t, "POST", "/420id-api/auth/logout", "", "", owner.app); status != 200 {
			t.Fatalf("app logout: %d", status)
		}
		assertRead(owner.browser, 401, owner.app, owner.grow)
	})
}

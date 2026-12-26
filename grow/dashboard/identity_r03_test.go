package dashboard

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func TestR03CertificateIdentityMatrix(t *testing.T) {
	now := time.Now()
	uri, _ := url.Parse("spiffe://420integrated.org/grow/tenants/aaaaaaaa-1111-4111-8111-111111111111/subjects/member")
	other, _ := url.Parse("spiffe://420integrated.org/mail/tenants/aaaaaaaa-1111-4111-8111-111111111111/subjects/member")
	query, _ := url.Parse(uri.String() + "?app=grow")
	escaped, _ := url.Parse("spiffe://420integrated.org/grow/tenants/aaaaaaaa-1111-4111-8111-111111111111/subjects/%6dember")
	for _, tc := range []struct {
		name   string
		change func(*http.Request, *x509.Certificate)
		allow  bool
	}{
		{"verified leaf", func(*http.Request, *x509.Certificate) {}, true},
		{"no TLS", func(r *http.Request, _ *x509.Certificate) { r.TLS = nil }, false},
		{"TLS 1.2", func(r *http.Request, _ *x509.Certificate) { r.TLS.Version = tls.VersionTLS12 }, false},
		{"no certificate", func(r *http.Request, _ *x509.Certificate) { r.TLS.PeerCertificates = nil }, false},
		{"unverified certificate", func(r *http.Request, _ *x509.Certificate) { r.TLS.VerifiedChains = nil }, false},
		{"wrong verified leaf", func(r *http.Request, _ *x509.Certificate) {
			r.TLS.VerifiedChains = [][]*x509.Certificate{{{Raw: []byte("different")}}}
		}, false},
		{"expired", func(_ *http.Request, c *x509.Certificate) { c.NotAfter = now }, false},
		{"not yet valid", func(_ *http.Request, c *x509.Certificate) { c.NotBefore = now.Add(time.Minute) }, false},
		{"CA used as leaf", func(_ *http.Request, c *x509.Certificate) { c.IsCA = true }, false},
		{"another application", func(_ *http.Request, c *x509.Certificate) { c.URIs = []*url.URL{other} }, false},
		{"ambiguous SAN", func(_ *http.Request, c *x509.Certificate) { c.URIs = []*url.URL{uri, other} }, false},
		{"query SAN", func(_ *http.Request, c *x509.Certificate) { c.URIs = []*url.URL{query} }, false},
		{"encoded SAN", func(_ *http.Request, c *x509.Certificate) { c.URIs = []*url.URL{escaped} }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cert := &x509.Certificate{Raw: []byte("leaf"), URIs: []*url.URL{uri}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour)}
			r := httptest.NewRequest("GET", "https://grow.example/v1/private/session", nil)
			r.TLS = &tls.ConnectionState{Version: tls.VersionTLS13, PeerCertificates: []*x509.Certificate{cert}, VerifiedChains: [][]*x509.Certificate{{cert}}}
			r.Header.Set("X-Forwarded-Client-Cert", uri.String())
			tc.change(r, cert)
			tenant, subject, fingerprint, expiry, err := verifiedLeaf(r, now)
			if (err == nil) != tc.allow {
				t.Fatalf("certificate decision mismatch: %v", err)
			}
			if tc.allow && (tenant != "aaaaaaaa-1111-4111-8111-111111111111" || subject != "member" || len(fingerprint) != 32 || !expiry.Equal(cert.NotAfter)) {
				t.Fatal("identity projection mismatch")
			}
		})
	}
}

func TestR03DuplicateCredentialsAndCSRF(t *testing.T) {
	for _, change := range []func(*http.Request){
		func(r *http.Request) { r.AddCookie(&http.Cookie{Name: CookieName, Value: "another"}) },
		func(r *http.Request) { r.Header.Add("Origin", "https://grow.example") },
		func(r *http.Request) { r.Header.Add("X-CSRF-Token", csrfToken("opaque")) },
		func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "same-site") },
		func(r *http.Request) { r.Header.Add("Sec-Fetch-Site", "cross-site") },
	} {
		r := httptest.NewRequest("POST", "https://grow.example/v1/private/logout", nil)
		r.Header.Set("Origin", "https://grow.example")
		r.Header.Set("X-CSRF-Token", csrfToken("opaque"))
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		r.AddCookie(&http.Cookie{Name: CookieName, Value: "opaque"})
		if !verifyCSRF(r) {
			t.Fatal("valid same-origin proof denied")
		}
		change(r)
		if verifyCSRF(r) {
			t.Fatal("ambiguous or cross-origin credential accepted")
		}
	}
}

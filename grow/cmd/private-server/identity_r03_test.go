package main

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestR03NativeOriginDoesNotTrustProxyHeaders(t *testing.T) {
	called := 0
	handler := nativeGrowOrigin(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called++
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, tc := range []struct {
		name    string
		host    string
		version uint16
		want    int
	}{
		{"native Grow TLS", growHost, tls.VersionTLS13, 204},
		{"proxy spoof", growHost, 0, 403},
		{"TLS 1.2", growHost, tls.VersionTLS12, 403},
		{"other application", "town.420integrated.org", tls.VersionTLS13, 403},
		{"host injection", "grow.420integrated.org.evil.example", tls.VersionTLS13, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "https://"+tc.host+"/420id-api/auth/session", nil)
			if tc.version == 0 {
				req.TLS = nil
			} else {
				req.TLS.Version = tc.version
			}
			req.Header.Set("X-Forwarded-Proto", "https")
			req.Header.Set("X-Forwarded-Host", growHost)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Fatalf("got %d, want %d", w.Code, tc.want)
			}
		})
	}
	if called != 1 {
		t.Fatalf("unsafe request reached native mux: %d", called)
	}
}

func TestR03DatabaseURLRejectsTLSOverride(t *testing.T) {
	if _, err := databaseURL("postgresql://runtime@db.example/grow?sslmode=verify-full"); err != nil {
		t.Fatal(err)
	}
	for _, dsn := range []string{
		"postgresql://runtime@db.example/grow?sslmode=require",
		"postgresql://runtime@db.example/grow?sslmode=verify-full&sslmode=disable",
		"postgresql://runtime@db.example/grow?sslmode=verify-full&host=other.example",
		"postgresql://runtime@db.example/grow?sslmode=verify-full&options=-c%20sslmode=disable",
		"postgresql://runtime@db.example/?sslmode=verify-full",
	} {
		if _, err := databaseURL(dsn); err == nil {
			t.Fatal("unsafe DSN accepted")
		}
	}
}

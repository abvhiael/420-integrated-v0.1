package main

import (
	"context"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRRR13HostedConfiguration(t *testing.T) {
	c := runtimeConfig{mode: "news-only", hostingProfile: "render-preview", poll: true}
	t.Setenv("PORT", "10000")
	if err := c.configureHostedListen(); err != nil || c.addr != "0.0.0.0:10000" {
		t.Fatal(c.addr, err)
	}
	if err := c.validateHosting(); err != nil {
		t.Fatal(err)
	}
	c.poll = false
	if c.validateHosting() == nil {
		t.Fatal("unsupervised preview accepted")
	}
	c.poll = true
	c.newsAdmin = strings.Repeat("n", 32)
	if c.validateHosting() == nil {
		t.Fatal("preview admin key accepted")
	}
	c.newsAdmin = ""
	t.Setenv("PORT", "65536")
	if c.configureHostedListen() == nil {
		t.Fatal("invalid port accepted")
	}
	c.mode = "integrated"
	c.hostingProfile = "render-integrated"
	c.integrated.StorageTopology = "single-instance-local"
	c.edgeToken = strings.Repeat("e", 48)
	c.stateRoot = t.TempDir()
	if c.validateHosting() == nil {
		t.Fatal("ordinary ephemeral directory accepted as mount")
	}
	if mountedRoot(c.stateRoot) {
		t.Fatal("ordinary directory reported as mount")
	}
	if !mountedRoot("/") {
		t.Fatal("Linux mount inventory not available")
	}
	c.stateRoot = "/"
	if c.validateHosting() == nil {
		t.Fatal("root filesystem accepted")
	}
	t.Setenv("RENDER", "true")
	t.Setenv("REEFER_REVIEW_DEPLOYMENT_MODE", "integrated")
	t.Setenv("REEFER_REVIEW_HOSTING_PROFILE", "")
	if _, err := loadRuntimeConfig(); err == nil || !strings.Contains(err.Error(), "render-integrated hosting profile") {
		t.Fatal("implicit integrated Render startup accepted", err)
	}
}

func TestRRR13HostedIngress(t *testing.T) {
	c := runtimeConfig{hostingProfile: "render-integrated", edgeToken: strings.Repeat("e", 48)}
	called := 0
	handler := c.hostedIngress(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called++
		if r.Header.Get("X-Reefer-Edge-Token") != "" {
			t.Error("edge credential leaked to app")
		}
		w.WriteHeader(204)
	}), "https://reefer.example")
	for _, x := range []struct {
		method, token, origin, site string
		code                        int
	}{
		{"GET", "", "", "", 403}, {"GET", "fake", "", "", 403}, {"GET", c.edgeToken, "https://foreign.example", "", 403},
		{"POST", c.edgeToken, "", "", 403}, {"POST", c.edgeToken, "https://reefer.example", "cross-site", 403},
		{"GET", c.edgeToken, "", "", 204}, {"POST", c.edgeToken, "https://reefer.example", "same-origin", 204},
	} {
		req := httptest.NewRequest(x.method, "/v1/publications", nil)
		if x.token != "" {
			req.Header.Set("X-Reefer-Edge-Token", x.token)
		}
		if x.origin != "" {
			req.Header.Set("Origin", x.origin)
		}
		if x.site != "" {
			req.Header.Set("Sec-Fetch-Site", x.site)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != x.code {
			t.Fatalf("%+v: %d", x, rec.Code)
		}
	}
	if called != 2 {
		t.Fatal("denied request reached app")
	}
}

func TestRRR13ActualWorkerIntegratedRoutes(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cfg, transport, _ := rrRuntimeFixtureWithIdentity(t, rr12Identity("https://reefer.example"), rr12Author, rr12Wallet)
	app, err := composeRuntime(ctx, cfg, transport)
	if err != nil {
		t.Fatal(err)
	}
	// Run the exact hosted browser-ingress guard against the integrated handler.
	// This is local TLS qualification, not an assertion that Render has a disk.
	hosted := runtimeConfig{hostingProfile: "render-integrated", edgeToken: strings.Repeat("e", 48)}
	ingress := hosted.hostedIngress(app.handler, "https://reefer.example")
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/livez", "/readyz", "/healthz":
			app.handler.ServeHTTP(w, r)
		default:
			ingress.ServeHTTP(w, r)
		}
	}))
	defer server.Close()
	cert := filepath.Join(t.TempDir(), "local-ca.pem")
	if err := os.WriteFile(cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	script, err := filepath.Abs("../../reefer-review/web/rr13.integrated.cjs")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, "node", script)
	cmd.Env = append(os.Environ(), "RR13_URL="+server.URL, "RR13_EDGE_TOKEN="+hosted.edgeToken, "NODE_EXTRA_CA_CERTS="+cert)
	output, err := cmd.CombinedOutput()
	t.Log(string(output))
	if err != nil || !strings.Contains(string(output), "PASS RR13 actual Worker-to-integrated-runtime TLS routing") {
		t.Fatal("actual Worker routing failed", err)
	}
}

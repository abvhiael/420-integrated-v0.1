package main

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"

	reefer "github.com/420integrated/420-integrated/reefer-review"
)

// Exercise the built executable, real listener, production config loader and
// TLS transport. Only the six upstream providers are controlled local fixtures.
func TestRRR16ExecutableLifecycle(t *testing.T) {
	binary := os.Getenv("RR16_BINARY")
	evidence := os.Getenv("RR16_EVIDENCE")
	if binary == "" || evidence == "" {
		t.Skip("run the RR-R16 integrated qualification workflow to build the executable")
	}
	c, fixture, down := rrRuntimeFixture(t)
	directory := t.TempDir()
	config := filepath.Join(directory, "runtime.json")
	raw, err := json.MarshalIndent(c.integrated, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(config, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(evidence, "fixture-runtime.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(c.newsSources)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(evidence, "fixture-sources.json"), source, 0600); err != nil {
		t.Fatal(err)
	}
	// Trust only the local test certificate via normal Go certificate loading.
	response, err := fixture.Get(c.integrated.Identity.URL + "/identity/health")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	cert := filepath.Join(directory, "fixture-ca.pem")
	if err = os.WriteFile(cert, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: response.TLS.PeerCertificates[0].Raw}), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SSL_CERT_FILE", cert)
	for k, v := range map[string]string{
		"REEFER_REVIEW_DEPLOYMENT_MODE":  "integrated",
		"REEFER_REVIEW_RUNTIME_CONFIG":   config,
		"REEFER_REVIEW_LISTEN_ADDR":      "127.0.0.1:0",
		"REEFER_REVIEW_NEWS_DB":          c.newsDB,
		"REEFER_REVIEW_NEWS_SOURCES":     c.newsSources,
		"REEFER_REVIEW_FEED_CHECKPOINT":  c.checkpoint,
		"REEFER_REVIEW_FEED_MODE":        "",
		"REEFER_REVIEW_EMBEDDED_POLLING": "",
		"REEFER_REVIEW_HOSTING_PROFILE":  "",
		"REEFER_REVIEW_NEWS_ADMIN_KEY":   "",
		"RENDER":                         "",
	} {
		t.Setenv(k, v)
	}
	var cmd *exec.Cmd
	var done chan error
	var origin string
	client := &http.Client{Timeout: 3 * time.Second}
	stop := func(signal os.Signal) error {
		if cmd == nil {
			return nil
		}
		_ = cmd.Process.Signal(signal)
		select {
		case err := <-done:
			cmd = nil
			return err
		case <-time.After(20 * time.Second):
			_ = cmd.Process.Kill()
			<-done
			cmd = nil
			t.Fatal("executable did not stop within deadline")
			return nil
		}
	}
	t.Cleanup(func() {
		if cmd != nil {
			_ = stop(os.Kill)
		}
	})
	start := func(expectReady bool) {
		t.Helper()
		log, err := os.CreateTemp(directory, "process-*.log")
		if err != nil {
			t.Fatal(err)
		}
		defer log.Close()
		cmd = exec.Command(binary)
		cmd.Stdout, cmd.Stderr = log, log
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		done = make(chan error, 1)
		go func(p *exec.Cmd, ch chan error) { ch <- p.Wait() }(cmd, done)
		if !expectReady {
			select {
			case err := <-done:
				cmd = nil
				if err == nil {
					t.Fatal("unavailable required provider accepted")
				}
				return
			case <-time.After(15 * time.Second):
				t.Fatal("required provider failure did not stop startup")
			}
		}
		re := regexp.MustCompile(`listening on (127\.0\.0\.1:[0-9]+)`)
		deadline := time.Now().Add(15 * time.Second)
		for time.Now().Before(deadline) {
			select {
			case err := <-done:
				cmd = nil
				out, _ := os.ReadFile(log.Name())
				t.Fatalf("executable exited during startup: %v %s", err, out)
			default:
			}
			out, _ := os.ReadFile(log.Name())
			if match := re.FindSubmatch(out); len(match) == 2 {
				origin = "http://" + string(match[1])
				res, err := client.Get(origin + "/readyz")
				if err == nil {
					res.Body.Close()
					if res.StatusCode == 200 {
						return
					}
				}
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatal("executable readiness timed out")
	}
	request := func(method, path, token, body string, status int) []byte {
		t.Helper()
		req, err := http.NewRequestWithContext(context.Background(), method, origin+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		req.Header.Set("Content-Type", "application/json")
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
		if err != nil || res.StatusCode != status {
			t.Fatalf("%s %s: %d expected %d: %s (%v)", method, path, res.StatusCode, status, data, err)
		}
		return data
	}
	draft := func(body string) string {
		t.Helper()
		data := request("POST", "/v1/publications", "writer", body, 200)
		var v struct {
			Data reefer.Publication `json:"data"`
		}
		if json.Unmarshal(data, &v) != nil || v.Data.ID == "" {
			t.Fatal("draft missing")
		}
		return v.Data.ID
	}
	start(true)
	body := `{"idempotency_key":"rr16-public","title":"RR16 publication","body":"RR16 local body","visibility":"PUBLIC"}`
	request("POST", "/v1/publications", "", body, 401)
	id := draft(body)
	path := "/v1/publications/" + id
	request("POST", path+"/publish", "writer", "", 200)
	if !strings.Contains(string(request("GET", path, "", "", 200)), "RR16 local body") {
		t.Fatal("public storage readback missing")
	}
	private := draft(`{"idempotency_key":"rr16-private","title":"Private draft","body":"private body","visibility":"PRIVATE"}`)
	request("GET", "/v1/publications/"+private, "", "", 404)
	t.Log("RR16 PASS executable_publish_and_privacy")
	if err := stop(os.Kill); err == nil {
		t.Fatal("expected interrupted process exit")
	}
	down.Store(true)
	start(false)
	down.Store(false)
	start(true)
	if replay := draft(body); replay != id {
		t.Fatalf("idempotency mismatch: %s", replay)
	}
	if !strings.Contains(string(request("GET", path, "", "", 200)), "RR16 local body") {
		t.Fatal("public state lost")
	}
	request("GET", "/v1/publications/"+private, "", "", 404)
	t.Log("RR16 PASS executable_interruption_restart_and_recovery")
	if err := stop(syscall.SIGTERM); err != nil {
		t.Fatal(fmt.Errorf("graceful shutdown: %w", err))
	}
	t.Log("RR16 PASS executable_graceful_shutdown")
}

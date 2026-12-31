package main

import (
	"bufio"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func (c *runtimeConfig) configureHostedListen() error {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		if c.hostingProfile != "" {
			return errors.New("hosting requires PORT")
		}
		return nil
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return errors.New("invalid hosting PORT")
	}
	c.addr = net.JoinHostPort("0.0.0.0", strconv.Itoa(n))
	return nil
}
func validEdgeToken(token string) bool {
	if len(token) < 32 || len(token) > 256 {
		return false
	}
	for _, r := range token {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("._~-", r)) {
			return false
		}
	}
	return true
}

// Linux mountinfo distinguishes mounted persistent volumes from ordinary
// writable directories. Bind mounts are recognized even on the same device.
func mountedRoot(root string) bool {
	f, err := os.Open("/proc/self/mountinfo")
	if err != nil {
		return false
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		fields := strings.Fields(s.Text())
		if len(fields) > 5 {
			p := strings.NewReplacer("\\040", " ", "\\011", "\t", "\\012", "\n", "\\134", "\\").Replace(fields[4])
			if p == root {
				return true
			}
		}
	}
	return false
}
func (c runtimeConfig) validateHosting() error {
	switch c.hostingProfile {
	case "":
		// Existing local and RSS-preview deployments remain compatible.
		return nil
	case "render-preview":
		if c.mode != "news-only" || !c.poll || c.newsAdmin != "" || c.edgeToken != "" {
			return errors.New("Render preview must be news-only, embedded polling, no admin or edge credential")
		}
		return nil
	case "render-integrated":
	default:
		return errors.New("unknown hosting profile")
	}
	if c.mode != "integrated" || !c.poll || c.integrated.StorageTopology != "single-instance-local" || !validEdgeToken(c.edgeToken) {
		return errors.New("hosted integrated runtime requires single instance, embedded polling and edge credential")
	}
	root := c.stateRoot
	if root == "/" || !filepath.IsAbs(root) || filepath.Clean(root) != root || !mountedRoot(root) {
		return errors.New("hosted integrated runtime requires an actual dedicated mounted state root")
	}
	real, err := filepath.EvalSymlinks(root)
	if err != nil || real != root {
		return errors.New("hosted state root must not be a symlink")
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return errors.New("hosted state mount must be owner-only")
	}
	for _, p := range []string{c.newsDB, c.newsSources, c.checkpoint, c.integrated.PublicationDB, c.integrated.OutboxDB} {
		if filepath.Dir(p) != root {
			return errors.New("all mutable state files must be direct children of the mounted root")
		}
	}
	names := []string{c.integrated.StorageKeyEnv, c.integrated.SearchSourceTokenEnv, c.integrated.NotificationSourceTokenEnv, c.integrated.MailSourceTokenEnv}
	for _, spec := range providerSpecs(c.integrated) {
		names = append(names, spec.config.TokenEnv)
	}
	for _, name := range names {
		if c.edgeToken == os.Getenv(name) {
			return errors.New("edge credential must be distinct from provider credentials")
		}
	}
	return nil
}

// Only browser-facing routes enter this handler; the existing separately
// authenticated provider callback routes are mounted outside it. Render's
// health checks are handled by the outer runtime health wrapper.
func (c runtimeConfig) hostedIngress(next http.Handler, origin string) http.Handler {
	if c.hostingProfile != "render-integrated" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		deny := func() {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "HOSTING_INGRESS_DENIED"})
		}
		tokens, origins, sites := r.Header.Values("X-Reefer-Edge-Token"), r.Header.Values("Origin"), r.Header.Values("Sec-Fetch-Site")
		if len(tokens) != 1 || subtle.ConstantTimeCompare([]byte(tokens[0]), []byte(c.edgeToken)) != 1 || len(origins) > 1 || len(sites) > 1 || (len(origins) == 1 && origins[0] != origin) || (len(sites) == 1 && sites[0] != "same-origin" && sites[0] != "none") {
			deny()
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && (len(origins) != 1 || origins[0] != origin) {
			deny()
			return
		}
		// No edge credential reaches application logs, sessions or handlers.
		req := r.Clone(r.Context())
		req.Header.Del("X-Reefer-Edge-Token")
		next.ServeHTTP(w, req)
	})
}

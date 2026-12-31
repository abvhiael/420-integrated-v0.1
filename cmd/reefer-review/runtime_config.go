package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/420integrated/420-integrated/mail/reefermail"
	"github.com/420integrated/420-integrated/notifications/reefernotice"
	"github.com/420integrated/420-integrated/search/reeferprojection"
)

type providerConfig struct {
	URL      string            `json:"url"`
	TokenEnv string            `json:"token_env"`
	Paths    map[string]string `json:"paths"`
}

type integratedConfig struct {
	ChainID                    uint64         `json:"chain_id"`
	Network                    string         `json:"network"`
	PublicationDB              string         `json:"publication_db"`
	StorageTopology            string         `json:"storage_topology,omitempty"`
	StorageKeyEnv              string         `json:"storage_key_env"`
	OutboxDB                   string         `json:"outbox_db"`
	ArticleURL                 string         `json:"article_url"`
	MailSourceTokenEnv         string         `json:"mail_source_token_env"`
	MailSender                 string         `json:"mail_sender"`
	Identity                   providerConfig `json:"identity"`
	Rights                     providerConfig `json:"rights"`
	Storage                    providerConfig `json:"storage"`
	SearchSourceTokenEnv       string         `json:"search_source_token_env"`
	Search                     providerConfig `json:"search"`
	NotificationSourceTokenEnv string         `json:"notification_source_token_env"`
	Notifications              providerConfig `json:"notifications"`
	Mail                       providerConfig `json:"mail"`
}

type runtimeConfig struct {
	mode, addr, newsDB, newsSources, checkpoint, newsAdmin string
	poll                                                   bool
	interval                                               time.Duration
	integrated                                             integratedConfig
	hostingProfile, stateRoot, edgeToken                   string
}

func envDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func loadRuntimeConfig() (runtimeConfig, error) {
	c := runtimeConfig{
		mode:        envDefault("REEFER_REVIEW_DEPLOYMENT_MODE", "development"),
		addr:        envDefault("REEFER_REVIEW_LISTEN_ADDR", "127.0.0.1:8096"),
		newsDB:      envDefault("REEFER_REVIEW_NEWS_DB", ".reefer-review/news.json"),
		newsSources: envDefault("REEFER_REVIEW_NEWS_SOURCES", "config/reefer-review-news-sources.json"),
		checkpoint:  envDefault("REEFER_REVIEW_FEED_CHECKPOINT", ".reefer-review/feed-operations.json"),
		newsAdmin:   strings.TrimSpace(os.Getenv("REEFER_REVIEW_NEWS_ADMIN_KEY")),
		poll:        strings.EqualFold(strings.TrimSpace(os.Getenv("REEFER_REVIEW_FEED_MODE")), "poll") && strings.EqualFold(strings.TrimSpace(os.Getenv("REEFER_REVIEW_EMBEDDED_POLLING")), "true"),
		interval:    30 * time.Second,
	}
	mode := c.mode
	c.hostingProfile = envDefault("REEFER_REVIEW_HOSTING_PROFILE", "")
	c.stateRoot = strings.TrimSpace(os.Getenv("REEFER_REVIEW_STATE_ROOT"))
	c.edgeToken = os.Getenv("REEFER_REVIEW_EDGE_TOKEN")
	if strings.EqualFold(os.Getenv("RENDER"), "true") && mode == "integrated" && c.hostingProfile != "render-integrated" {
		return c, errors.New("Render integrated runtime requires render-integrated hosting profile")
	}
	if c.hostingProfile != "" || strings.EqualFold(os.Getenv("RENDER"), "true") {
		if err := c.configureHostedListen(); err != nil {
			return c, err
		}
	}
	if mode != "development" && mode != "news-only" && mode != "integrated" {
		return c, errors.New("unsupported deployment mode; testnet/staging/production remain blocked until canonical network binding")
	}
	if mode == "news-only" && c.newsAdmin != "" && len(c.newsAdmin) < 32 {
		return c, errors.New("news-only admin secret must be at least 32 characters")
	}
	if mode == "integrated" {
		if c.newsAdmin != "" {
			return c, errors.New("integrated runtime requires canonical session authorization, not news admin key")
		}
		f, err := os.Open(os.Getenv("REEFER_REVIEW_RUNTIME_CONFIG"))
		if err != nil {
			return c, errors.New("integrated runtime configuration required")
		}
		defer f.Close()
		raw, err := io.ReadAll(io.LimitReader(f, (1<<20)+1))
		if err != nil || len(raw) > 1<<20 {
			return c, errors.New("integrated runtime configuration unreadable or oversized")
		}
		d := json.NewDecoder(strings.NewReader(string(raw)))
		d.DisallowUnknownFields()
		if err := d.Decode(&c.integrated); err != nil {
			return c, errors.New("invalid integrated runtime configuration")
		}
		var extra any
		if d.Decode(&extra) != io.EOF {
			return c, errors.New("trailing integrated runtime configuration")
		}
		if err := c.validateIntegrated(); err != nil {
			return c, err
		}
	}
	if err := c.validateHosting(); err != nil {
		return c, err
	}
	return c, nil
}

func httpsURL(raw string, originOnly bool) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil &&
		u.RawQuery == "" && u.Fragment == "" && u.Opaque == "" &&
		(!originOnly || u.Path == "" || u.Path == "/")
}

func (c runtimeConfig) validateIntegrated() error {
	i := c.integrated
	if c.mode != "integrated" || i.Network != "local" || i.ChainID == 0 ||
		!reeferprojection.ValidArticleBase(i.ArticleURL) || !reefermail.ValidIdentity(i.MailSender) {
		return errors.New("local integrated mode, chain, HTTPS article URL and Mail sender required")
	}
	if i.StorageTopology != "" && i.StorageTopology != "single-instance-local" {
		return errors.New("publication state requires single-instance-local storage topology")
	}
	seen := map[string]bool{}
	for _, p := range []string{c.newsDB, c.newsSources, c.checkpoint, i.PublicationDB, i.OutboxDB} {
		if !filepath.IsAbs(p) || filepath.Clean(p) != p || seen[p] {
			return errors.New("integrated runtime requires distinct absolute state paths")
		}
		seen[p] = true
		if info, err := os.Lstat(p); err == nil {
			if !info.Mode().IsRegular() {
				return errors.New("integrated runtime state paths must be regular files")
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	for path := range seen {
		if seen[path+".lock"] || seen[path+".runtime-lock"] {
			return errors.New("integrated state path overlaps reserved lock path")
		}
	}
	key, err := hex.DecodeString(os.Getenv(i.StorageKeyEnv))
	if i.StorageKeyEnv == "" || err != nil || len(key) != 32 || bytes.Equal(key, make([]byte, 32)) {
		return errors.New("externally supplied 256-bit Storage encryption key required")
	}
	credentials := map[string]bool{os.Getenv(i.StorageKeyEnv): true}
	for _, spec := range providerSpecs(i) {
		p := spec.config
		if !httpsURL(p.URL, true) || p.TokenEnv == "" {
			return fmt.Errorf("%s: HTTPS origin and credential environment variable required", spec.name)
		}
		token := os.Getenv(p.TokenEnv)
		if len(token) < 32 || strings.ContainsAny(token, " \t\r\n,") || credentials[token] {
			return fmt.Errorf("%s: distinct service credential required", spec.name)
		}
		credentials[token] = true
		for _, operation := range spec.operations {
			raw := p.Paths[operation]
			u, err := url.Parse(raw)
			if err != nil || !strings.HasPrefix(raw, "/") || strings.HasPrefix(raw, "//") ||
				u.IsAbs() || u.Host != "" || u.RawQuery != "" || u.Fragment != "" || u.Path != raw || strings.Contains(raw, "\\") {
				return fmt.Errorf("%s: explicit absolute operation path required for %s", spec.name, operation)
			}
		}
	}
	sourceToken := os.Getenv(i.SearchSourceTokenEnv)
	if !reeferprojection.ValidToken(sourceToken) || credentials[sourceToken] {
		return errors.New("distinct Search source credential required")
	}
	n := os.Getenv(i.NotificationSourceTokenEnv)
	if !reefernotice.ValidSecret(n) || n == sourceToken || credentials[n] {
		return errors.New("distinct Notifications source credential required")
	}
	m := os.Getenv(i.MailSourceTokenEnv)
	if !reefernotice.ValidSecret(m) || m == n || m == sourceToken || credentials[m] {
		return errors.New("distinct Mail source credential required")
	}
	if !reefernotice.HTTPS(strings.TrimRight(i.Mail.URL, "/"), true) {
		return errors.New("canonical Mail HTTPS origin required")
	}
	if i.Mail.Paths["health"] != reefermail.ProviderPath+"health" || i.Mail.Paths["publish"] != reefermail.ProviderPath+"publish" {
		return errors.New("canonical Mail paths required")
	}
	return nil
}

type providerSpec struct {
	name, service string
	config        providerConfig
	operations    []string
}

func providerSpecs(c integratedConfig) []providerSpec {
	return []providerSpec{
		{"identity", "420/service/identity/v1", c.Identity, []string{"health", "verify", "begin", "complete", "logout"}},
		{"rights", "420/service/rights/v1", c.Rights, []string{"health", "assert", "revalidate"}},
		{"storage", "420/service/resource-protocol/v1", c.Storage, []string{"health", "put", "get"}},
		{"search", "420/service/search/v1", c.Search, []string{"health", "upsert", "delete", "list"}},
		{"notifications", "420/service/notifications/v1", c.Notifications, []string{"health", "publish"}},
		{"mail", "420/service/mail/v1", c.Mail, []string{"health", "publish"}},
	}
}

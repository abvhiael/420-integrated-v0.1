package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type providerConfig struct {
	URL      string            `json:"url"`
	TokenEnv string            `json:"token_env"`
	Paths    map[string]string `json:"paths"`
}

type integratedConfig struct {
	ChainID       uint64         `json:"chain_id"`
	Network       string         `json:"network"`
	PublicationDB string         `json:"publication_db"`
	OutboxDB      string         `json:"outbox_db"`
	ArticleURL    string         `json:"article_url"`
	MailSender    string         `json:"mail_sender"`
	Identity      providerConfig `json:"identity"`
	Rights        providerConfig `json:"rights"`
	Storage       providerConfig `json:"storage"`
	Search        providerConfig `json:"search"`
	Notifications providerConfig `json:"notifications"`
	Mail          providerConfig `json:"mail"`
}

type runtimeConfig struct {
	mode, addr, newsDB, newsSources, checkpoint, newsAdmin string
	poll                                                 bool
	interval                                             time.Duration
	integrated                                           integratedConfig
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
	if mode != "development" && mode != "news-only" && mode != "integrated" && mode != "testnet" {
		return c, errors.New("unsupported deployment mode; staging/production remain blocked")
	}
	if mode == "news-only" && c.newsAdmin != "" && len(c.newsAdmin) < 32 {
		return c, errors.New("news-only admin secret must be at least 32 characters")
	}
	if mode == "integrated" || mode == "testnet" {
		if c.newsAdmin != "" {
			return c, errors.New("integrated runtime requires canonical session authorization, not news admin key")
		}
		f, err := os.Open(os.Getenv("REEFER_REVIEW_RUNTIME_CONFIG"))
		if err != nil {
			return c, errors.New("integrated runtime configuration required")
		}
		defer f.Close()
		d := json.NewDecoder(io.LimitReader(f, 1<<20))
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
	if (c.mode == "testnet" && i.Network != "testnet") || i.ChainID == 0 || strings.TrimSpace(i.Network) == "" || i.Network != strings.TrimSpace(i.Network) ||
		!httpsURL(i.ArticleURL, false) || strings.TrimSpace(i.MailSender) == "" {
		return errors.New("chain, network, HTTPS article URL and Mail sender required")
	}
	seen := map[string]bool{}
	for _, p := range []string{c.newsDB, c.newsSources, c.checkpoint, i.PublicationDB, i.OutboxDB} {
		if !filepath.IsAbs(p) || filepath.Clean(p) != p || seen[p] {
			return errors.New("integrated runtime requires distinct absolute state paths")
		}
		seen[p] = true
	}
	credentials := map[string]bool{}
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
				u.IsAbs() || u.Host != "" || u.RawQuery != "" || u.Fragment != "" || u.Path != raw {
				return fmt.Errorf("%s: explicit absolute operation path required for %s", spec.name, operation)
			}
		}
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
		{"identity", "420/service/identity/v1", c.Identity, []string{"health", "verify"}},
		{"rights", "420/service/rights/v1", c.Rights, []string{"health", "assert"}},
		{"storage", "420/service/resource-protocol/v1", c.Storage, []string{"health", "put", "get"}},
		{"search", "420/service/search/v1", c.Search, []string{"health", "upsert", "delete", "list"}},
		{"notifications", "420/service/notifications/v1", c.Notifications, []string{"health", "publish"}},
		{"mail", "420/service/mail/v1", c.Mail, []string{"health", "recipients", "send"}},
	}
}

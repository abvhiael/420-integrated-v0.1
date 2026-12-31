package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRRR02ModeConfiguration(t *testing.T) {
	for _, name := range []string{"REEFER_REVIEW_DEPLOYMENT_MODE", "REEFER_REVIEW_RUNTIME_CONFIG", "REEFER_REVIEW_NEWS_ADMIN_KEY", "REEFER_REVIEW_FEED_MODE", "REEFER_REVIEW_EMBEDDED_POLLING"} {
		t.Setenv(name, "")
	}
	if c, err := loadRuntimeConfig(); err != nil || c.mode != "development" {
		t.Fatalf("default development mode: %v", err)
	}
	t.Setenv("REEFER_REVIEW_DEPLOYMENT_MODE", "news-only")
	t.Setenv("REEFER_REVIEW_FEED_MODE", " poll ")
	t.Setenv("REEFER_REVIEW_EMBEDDED_POLLING", " TRUE ")
	if c, err := loadRuntimeConfig(); err != nil || !c.poll {
		t.Fatalf("standalone polling configuration: %v", err)
	}
	t.Setenv("REEFER_REVIEW_NEWS_ADMIN_KEY", "short")
	if _, err := loadRuntimeConfig(); err == nil {
		t.Fatal("weak news admin key accepted")
	}
	t.Setenv("REEFER_REVIEW_NEWS_ADMIN_KEY", "")
	for _, mode := range []string{"testnet", "staging", "production", "typo", "integrated"} {
		t.Setenv("REEFER_REVIEW_DEPLOYMENT_MODE", mode)
		if _, err := loadRuntimeConfig(); err == nil {
			t.Fatalf("unsafe mode or missing configuration accepted: %s", mode)
		}
	}
}

func TestRRR02ExplicitProviderConfiguration(t *testing.T) {
	dir := t.TempDir()
	c := integratedConfig{ChainID: 420, Network: "local", PublicationDB: filepath.Join(dir, "pub.json"), OutboxDB: filepath.Join(dir, "outbox.json"), ArticleURL: "https://reefer.example", MailSender: "publisher.420"}
	bind := func(name string, ops ...string) providerConfig {
		key := "RR_CONFIG_" + strings.ToUpper(name)
		t.Setenv(key, strings.Repeat("a", 32)+name)
		paths := map[string]string{"health": "/health"}
		for _, op := range ops {
			paths[op] = "/" + op
		}
		return providerConfig{URL: "https://" + name + ".example", TokenEnv: key, Paths: paths}
	}
	c.StorageKeyEnv = "RR_CONFIG_STORAGE_KEY"
	t.Setenv(c.StorageKeyEnv, strings.Repeat("07", 32))
	c.Identity = bind("identity", "verify", "begin", "complete", "logout")
	c.Rights = bind("rights", "assert", "revalidate")
	c.Storage = bind("storage", "put", "get")
	c.Search = bind("search", "upsert", "delete", "list")
	c.SearchSourceTokenEnv = "RR_CONFIG_SEARCH_SOURCE"
	t.Setenv(c.SearchSourceTokenEnv, strings.Repeat("s", 48))
	c.Notifications = bind("notifications", "publish")
	c.NotificationSourceTokenEnv = "RR_CONFIG_NOTICE_SOURCE"
	t.Setenv(c.NotificationSourceTokenEnv, strings.Repeat("n", 48))
	c.Mail = bind("mail", "publish")
	c.Mail.Paths["health"] = "/v1/internal/reefer-review/mail/health"
	c.Mail.Paths["publish"] = "/v1/internal/reefer-review/mail/publish"
	c.MailSourceTokenEnv = "RR_CONFIG_MAIL_SOURCE"
	t.Setenv(c.MailSourceTokenEnv, strings.Repeat("m", 48))
	path := filepath.Join(dir, "config.json")
	t.Setenv("REEFER_REVIEW_DEPLOYMENT_MODE", "integrated")
	t.Setenv("REEFER_REVIEW_RUNTIME_CONFIG", path)
	t.Setenv("REEFER_REVIEW_NEWS_ADMIN_KEY", "")
	t.Setenv("REEFER_REVIEW_NEWS_DB", filepath.Join(dir, "news.json"))
	t.Setenv("REEFER_REVIEW_NEWS_SOURCES", filepath.Join(dir, "sources.json"))
	t.Setenv("REEFER_REVIEW_FEED_CHECKPOINT", filepath.Join(dir, "feed.json"))
	write := func() {
		t.Helper()
		raw, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write()
	if _, err := loadRuntimeConfig(); err != nil {
		t.Fatal(err)
	}
	t.Setenv(c.SearchSourceTokenEnv, os.Getenv(c.Search.TokenEnv))
	write()
	if _, err := loadRuntimeConfig(); err == nil {
		t.Fatal("shared Search source credential accepted")
	}
	t.Setenv(c.SearchSourceTokenEnv, strings.Repeat("s", 48))
	c.StorageTopology = "multi-instance"
	write()
	if _, err := loadRuntimeConfig(); err == nil {
		t.Fatal("unsupported multi-instance topology accepted")
	}
	c.StorageTopology = "single-instance-local"
	c.Storage.URL = "http://storage.example"
	write()
	if _, err := loadRuntimeConfig(); err == nil {
		t.Fatal("plaintext provider accepted")
	}
	c.Storage.URL = "https://storage.example"
	c.Storage.Paths["get"] = ""
	write()
	if _, err := loadRuntimeConfig(); err == nil {
		t.Fatal("missing provider operation accepted")
	}
	c.Storage.Paths["get"] = "/get"
	c.Network = "testnet"
	write()
	if _, err := loadRuntimeConfig(); err == nil {
		t.Fatal("unqualified testnet binding accepted")
	}
}

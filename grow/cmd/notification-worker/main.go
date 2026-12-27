// Command notification-worker is an independently provisioned private Grow worker.
package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"log"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/lib/pq"

	"github.com/420integrated/420-integrated/grow/integrations"
	"github.com/420integrated/420-integrated/notifications/grownotice"
)

func workerDSN(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u == nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Hostname() == "" ||
		u.User == nil || u.User.Username() == "" || u.Path == "" || u.Path == "/" || u.Fragment != "" || u.ForceQuery {
		return "", errors.New("worker database requires explicit verified TLS")
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil || len(q["sslmode"]) != 1 || q.Get("sslmode") != "verify-full" {
		return "", errors.New("worker database requires explicit verified TLS")
	}
	for k, v := range q {
		if len(v) != 1 || (k != "sslmode" && k != "sslrootcert" && k != "connect_timeout" && k != "application_name") {
			return "", errors.New("unsupported worker database option")
		}
	}
	return raw, nil
}

func main() {
	tenant := os.Getenv("GROW_NOTIFICATION_TENANT")
	dsn, err := workerDSN(os.Getenv("GROW_NOTIFICATION_DATABASE_URL"))
	if err != nil || !grownotice.ValidTenant(tenant) {
		log.Fatal("Grow notification worker requires a dedicated scoped database login")
	}
	key, err := base64.RawURLEncoding.Strict().DecodeString(os.Getenv("GROW_NOTIFICATION_OWNER_KEY"))
	if err != nil {
		log.Fatal("Grow notification worker requires a trusted owner receipt key")
	}
	client, err := grownotice.NewClient(os.Getenv("GROW_NOTIFICATION_ENDPOINT"), os.Getenv("GROW_NOTIFICATION_CREDENTIAL"), key, nil)
	if err != nil {
		log.Fatal("Grow notification owner transport is not configured")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Grow notification database unavailable")
	}
	defer db.Close()
	db.SetMaxOpenConns(2)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(10 * time.Minute)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	store := integrations.SQLStore{DB: db}
	ready, cancel := context.WithTimeout(ctx, 8*time.Second)
	err = store.VerifyWorker(ready, tenant, "grow-worker")
	cancel()
	if err != nil {
		log.Fatal("Grow notification worker authorization unavailable")
	}
	svc := integrations.Service{Store: store, Worker: store, Notifier: integrations.NotificationAdapter{Client: client}}
	log.Print("Grow notification worker started")
	err = svc.Run(ctx, tenant, "grow-worker", 2*time.Second, func(err error) {
		switch {
		case err == nil:
			log.Print("Grow notification verified delivered")
		case errors.Is(err, integrations.ErrIdle):
		case errors.Is(err, integrations.ErrDenied):
			log.Print("Grow notification denied or revoked")
		case errors.Is(err, integrations.ErrRetry):
			log.Print("Grow notification not delivered; retry or terminal state recorded")
		default:
			log.Print("Grow notification worker operation unavailable")
		}
	})
	if err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal("Grow notification worker stopped")
	}
}

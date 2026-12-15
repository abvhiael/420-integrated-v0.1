package bnbnotice

import (
	"context"
	"database/sql"
	_ "github.com/lib/pq"
	"net/url"
	"time"
)

func resolve(ctx context.Context, dsn, service, recipient string) (Route, error) {
	u, e := url.Parse(dsn)
	if e != nil || u.Scheme != "postgresql" || u.Hostname() == "" || len(u.Query()) != 1 || len(u.Query()["sslmode"]) != 1 || u.Query().Get("sslmode") != "verify-full" {
		return Route{}, invalid
	}
	db, e := sql.Open("postgres", dsn)
	if e != nil {
		return Route{}, invalid
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return lookup(ctx, db, service, recipient)
}

func lookup(ctx context.Context, db *sql.DB, service, recipient string) (Route, error) {
	q := "SELECT destination, consent,expires_at FROM bnb_directory.push WHERE subject_id=$1"
	if service == "420Mail" {
		q = "SELECT destination,consent,expires_at FROM bnb_directory.mail WHERE subject_id=$1"
	} else if service != "420Notifications" {
		return Route{}, invalid
	}
	rows, err := db.QueryContext(ctx, q, recipient)
	if err != nil {
		return Route{}, invalid
	}
	defer rows.Close()
	var route Route

	var expiry time.Time
	if !rows.Next() || rows.Scan(&route.Destination, &route.Consent, &expiry) != nil || rows.Next() || rows.Err() != nil {
		return Route{}, invalid
	}
	route.Verified = true
	route.Expires = expiry.Unix()
	return route, nil
}

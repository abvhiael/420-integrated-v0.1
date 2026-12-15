package bnbnotice

import (
	"context"
	"os"
	"testing"
)

func TestVerifiedRecipientViews(t *testing.T) {
	dsn := os.Getenv("R15_TEST_DIRECTORY_DSN")
	if dsn == "" {
		t.Skip("requires disposable Identity database and TLS")
	}
	for _, channel := range []string{"420Mail", "420Notifications"} {
		for _, role := range []string{"GUEST", "HOST"} {
			subject := os.Getenv("R15_" + role)
			expected := os.Getenv("R15_" + role + "_" + channel)
			route, err := resolve(context.Background(), dsn, channel, subject)
			if err != nil || !route.Verified || !route.Consent || expected == "" || route.Destination != expected {
				t.Fatalf("invalid %s %s directory result", role, channel)
			}
			if _, err = resolve(context.Background(), dsn, channel, os.Getenv("R15_REVOKED")); err == nil {
				t.Fatal("revoked account resolved")
			}
		}
	}
}

package mail

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"os"
	"strconv"
	"testing"
	"time"

	account "github.com/420integrated/420-integrated/services/420id"
	_ "github.com/lib/pq"
)

// The only disposable email transport. The challenge is consumed through
// Auth, never exported to the browser, logs or qualification artifacts.
type r15Mailbox struct{ secret string }

func (m *r15Mailbox) SendVerification(_ context.Context, _ string, token string) error {
	m.secret = token
	return nil
}

func TestR15IdentityOperator(t *testing.T) {
	if os.Getenv("R15_DISPOSABLE_DATABASE") != "yes" || os.Getenv("R15_OPERATOR") == "" {
		t.Skip("isolated operator only")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := sql.Open("postgres", os.Getenv("R15_TEST_DIRECTORY_DSN"))
	check(err)
	defer db.Close()
	store, err := account.NewStore(db, []string{"420id", "420bnb", "420mail"})
	check(err)
	if os.Getenv("R15_OPERATOR") == "suspend" {
		id, err := store.Resolve(ctx, account.Subject{App: "420bnb", ID: os.Getenv("R15_TARGET")})
		check(err)
		current, err := store.Get(ctx, id)
		check(err)
		next, err := store.Transition(ctx, id, current.Revision, account.Suspended)
		check(err)
		if next.Status != account.Suspended || next.Revision != current.Revision+1 {
			t.Fatal("suspension failed")
		}
		return
	}
	inbox := new(r15Mailbox)
	auth, err := account.NewAuth(store, inbox, "https://auth.example.org", "auth.example.org")
	check(err)
	start, err := auth.BeginEmail(ctx, os.Getenv("R15_OPERATOR")+"@example.org")
	check(err)
	result, err := auth.FinishEmail(ctx, start.ChallengeID, inbox.secret)
	check(err)
	sessions, err := account.NewSessionManager(auth, "420id")
	check(err)
	grant, err := sessions.Issue(ctx, result.Proof)
	check(err)
	mail, err := store.Enroll(ctx, result.Proof.AccountID(), "420mail")
	check(err)
	chain, err := strconv.ParseInt(os.Getenv("R15_CHAIN"), 10, 64)
	check(err)
	rpc, err := account.NewWallet1271RPC(os.Getenv("R15_RPC"), chain, nil)
	check(err)
	wallets, err := account.NewWalletLinkManager(sessions, chain, rpc)
	check(err)
	browser := make([]byte, 32)
	_, err = rand.Read(browser)
	check(err)
	challenge, err := wallets.Begin(ctx, grant.Token, os.Getenv("R15_ADDRESS"), "contract", true, browser)
	check(err)
	// Private pipes only. No token in the test runner's normal output.
	fd, err := strconv.Atoi(os.Getenv("R15_PIPE"))
	check(err)
	pipe := os.NewFile(uintptr(fd), "identity")
	defer pipe.Close()
	out := json.NewEncoder(pipe)
	check(out.Encode(challenge))
	var signature string
	check(json.NewDecoder(os.Stdin).Decode(&signature))
	linked, err := wallets.Complete(ctx, grant.Token, challenge.ChallengeID, signature, browser)
	check(err)
	if linked.Address != challenge.Address {
		t.Fatal("wallet mismatch")
	}
	check(out.Encode(map[string]string{"source": grant.Token, "session": grant.Session.ID, "mail": mail.ID}))
}

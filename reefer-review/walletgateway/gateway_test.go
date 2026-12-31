package walletgateway

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	worker "github.com/420integrated/420-integrated/compute/worker"
	reefer "github.com/420integrated/420-integrated/reefer-review"
	account "github.com/420integrated/420-integrated/services/420id"
)

type testIdentity struct {
	binding RoleBinding
	err     error
}

func (f *testIdentity) Verify(_ context.Context, chain int64, wallet, profile, _ string) (account.OnChainIdentityDisplay, error) {
	if f.err != nil {
		return account.OnChainIdentityDisplay{}, f.err
	}
	if wallet != f.binding.Wallet || profile != f.binding.Profile {
		return account.OnChainIdentityDisplay{}, account.ErrAuthentication
	}
	return account.OnChainIdentityDisplay{
		IdentityProfileID: profile, WalletAddress: wallet, ChainID: chain,
		IdentityActive: true, FinalizedBlockHash: "0x" + strings.Repeat("a", 64), VerifiedAt: time.Now(),
	}, nil
}

type noContractProof struct{}

func (noContractProof) VerifyContractSignature(context.Context, int64, string, string, string) (bool, error) {
	return false, nil
}

func TestRRR03WalletProofLifecycle(t *testing.T) {
	key, err := worker.NewSecp256k1ExecutionKey(bytes.Repeat([]byte{0x42}, 32))
	if err != nil {
		t.Fatal(err)
	}
	binding := RoleBinding{Profile: "0x" + strings.Repeat("3", 64), Wallet: key.Address()}
	identity := &testIdentity{binding: binding}
	g, err := newGateway(Config{Origin: "https://reefer.example", ChainID: 420, Network: "local", Probe: binding, Moderators: []RoleBinding{binding}, AudienceGrants: []AudienceGrant{{Binding: binding, PublicationID: "pub_" + strings.Repeat("a", 24), Visibility: reefer.VisibilityCommunityOnly}}}, identity, noContractProof{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	begin := reefer.WalletSessionBegin{Wallet: binding.Wallet, Profile: binding.Profile, Kind: "eoa", Capability: reefer.CapabilityAuthor, ChainID: 420}
	prove := func(q reefer.WalletSessionBegin) (reefer.WalletSessionGrant, reefer.WalletSessionComplete) {
		t.Helper()
		challenge, err := g.Begin(q)
		if err != nil {
			t.Fatal(err)
		}
		sig, err := key.SignDigest(account.ApplicationWalletProofDigest(challenge.Message))
		if err != nil {
			t.Fatal(err)
		}
		complete := reefer.WalletSessionComplete{ChallengeID: challenge.ID, Signature: "0x" + hex.EncodeToString(sig)}
		grant, err := g.Complete(ctx, complete)
		if err != nil {
			t.Fatal(err)
		}
		return grant, complete
	}
	grant, complete := prove(begin)
	if _, err := g.Complete(ctx, complete); err == nil {
		t.Fatal("consumed challenge accepted")
	}
	claims, err := g.Verify(ctx, grant.Token)
	if err != nil || claims.Subject != binding.Profile || claims.Wallet != binding.Wallet || !claims.Capabilities[reefer.CapabilityAuthor] || claims.Capabilities[reefer.CapabilityModerator] || len(claims.VisibilityGrants) != 0 || !claims.PublicationGrants["pub_"+strings.Repeat("a", 24)][reefer.VisibilityCommunityOnly] {
		t.Fatal("incorrect app session authority", err)
	}
	if _, err := g.Begin(reefer.WalletSessionBegin{Wallet: binding.Wallet, Profile: binding.Profile, Kind: "eoa", Capability: reefer.CapabilityPublisher, ChainID: 420}); !errors.Is(err, reefer.ErrSessionScope) {
		t.Fatal("unassigned publisher capability accepted")
	}
	identity.err = account.ErrAuthentication
	if _, err := g.Verify(ctx, grant.Token); !errors.Is(err, reefer.ErrSessionScope) {
		t.Fatal("inactive identity accepted", err)
	}
	identity.err = account.ErrUnavailable
	if _, err := g.Verify(ctx, grant.Token); !errors.Is(err, reefer.ErrSessionUnavailable) {
		t.Fatal("identity outage accepted", err)
	}
	identity.err = nil
	renewed, _ := prove(begin)
	if _, err := g.Verify(ctx, grant.Token); !errors.Is(err, reefer.ErrSessionRevoked) {
		t.Fatal("prior session remained after reconnect", err)
	}
	g.Revoke(renewed.Token)
	if _, err := g.Verify(ctx, renewed.Token); !errors.Is(err, reefer.ErrSessionRevoked) {
		t.Fatal("revoked session accepted", err)
	}
	begin.Capability = reefer.CapabilityModerator
	mod, _ := prove(begin)
	claims, err = g.Verify(ctx, mod.Token)
	if err != nil || !claims.Capabilities[reefer.CapabilityModerator] || claims.Capabilities[reefer.CapabilityAuthor] {
		t.Fatal("moderation scope drift", err)
	}
	now := time.Now()
	g.now = func() time.Time { return now.Add(16 * time.Minute) }
	if _, err := g.Verify(ctx, mod.Token); !errors.Is(err, reefer.ErrSessionExpired) {
		t.Fatal("expired session accepted", err)
	}
}

package reeferreview

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

const CanonicalRightsProtocol = "reefer-rights-canonical-v1"

var ErrRightsUnavailable = errors.New("reefer review: canonical Rights unavailable")
var ErrRightsInvalidated = errors.New("reefer review: canonical Rights no longer effective")

// RevisionRightsProvider is the strict integrated boundary. Legacy local
// development fixtures do not represent canonical Rights authority.
type RevisionRightsProvider interface {
	RightsProvenanceProvider
	VerifyRevision(context.Context, RightsProvenance) error
}

func rightsHex(s string, n int) bool {
	if !strings.HasPrefix(s, "0x") || len(s) != n*2+2 || strings.ToLower(s) != s {
		return false
	}
	_, err := hex.DecodeString(s[2:])
	return err == nil && strings.Trim(s[2:], "0") != ""
}

// RevisionRightsIDs are application-domain identifiers, not authority grants.
// The holder must separately register the subject and declare a canonical claim.
func RevisionRightsIDs(req RightsAssertionRequest) (string, string, error) {
	if req.ChainID == 0 || req.Network == "" || strings.TrimSpace(req.Network) != req.Network ||
		req.Actor == "" || strings.TrimSpace(req.Actor) != req.Actor || len(req.Actor) > 256 ||
		req.PublicationID == "" || len(req.PublicationID) > 128 || req.Revision < 1 ||
		!rightsHex(strings.ToLower(req.Wallet), 20) || !rightsHex("0x"+req.BodyDigest, 32) {
		return "", "", ErrRightsProvenance
	}
	hash := func(v any) string {
		raw, _ := json.Marshal(v)
		sum := sha256.Sum256(raw)
		return "0x" + hex.EncodeToString(sum[:])
	}
	subject := hash([]any{"420/reefer-review/revision-subject/v1", req.ChainID, req.Network, req.PublicationID, req.Revision, req.BodyDigest})
	right := hash([]string{"420/reefer-review/revision-right/v1", subject, req.Actor, strings.ToLower(req.Wallet)})
	return subject, right, nil
}

func ValidateRevisionRights(req RightsAssertionRequest, e RightsProvenance) error {
	subject, right, err := RevisionRightsIDs(req)
	if err != nil || e.ServiceID != RightsServiceID || e.SubjectID != subject || e.RightID != right || e.ClaimID != right ||
		e.Actor != req.Actor || e.PublicationID != req.PublicationID || e.Revision != req.Revision ||
		e.HolderWallet != strings.ToLower(req.Wallet) || e.BodyDigest != req.BodyDigest || e.ProvenanceHash != "0x"+req.BodyDigest ||
		e.ChainID != req.ChainID || e.Network != req.Network || !rightsHex(e.EvidenceHash, 32) ||
		!rightsHex(e.RegistryRef, 20) || !rightsHex(e.RouterRef, 20) || !rightsHex(e.BlockHash, 32) ||
		!rightsHex(e.GenesisHash, 32) || !rightsHex(e.ManifestHash, 32) || !rightsHex(e.DependencyRoot, 32) ||
		!rightsHex(e.InterfaceHash, 32) || !rightsHex(e.RouterCodeHash, 32) || e.RegistryVersion == 0 ||
		e.BlockNumber == 0 || e.VerifiedAt.IsZero() || e.VerifiedAt.After(time.Now().Add(time.Minute)) {
		return ErrRightsProvenance
	}
	return nil
}

func RightsRequestFromEvidence(e RightsProvenance) RightsAssertionRequest {
	return RightsAssertionRequest{Actor: e.Actor, Wallet: e.HolderWallet, PublicationID: e.PublicationID,
		Revision: e.Revision, BodyDigest: e.BodyDigest, ChainID: e.ChainID, Network: e.Network}
}

func (s Service) verifyPublishedRights(ctx context.Context, p Publication) error {
	provider, strict := s.Rights.(RevisionRightsProvider)
	if !strict {
		return nil
	}
	e := p.RightsProvenance
	if e == nil || e.PublicationID != p.ID || e.Revision != p.Revision || e.BodyDigest != p.BodyDigest ||
		e.RightID != p.RightsClaim || ValidateRevisionRights(RightsRequestFromEvidence(*e), *e) != nil {
		return ErrRightsInvalidated
	}
	return provider.VerifyRevision(ctx, *e)
}

func (s Service) VerifyPublicationRights(ctx context.Context, p Publication) error {
	return s.verifyPublishedRights(ctx, p)
}

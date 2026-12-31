package main

import (
	"context"
	"strings"
	"testing"

	reefer "github.com/420integrated/420-integrated/reefer-review"
)

func TestRRR06RevisionIdentifiersAndGatewayAdmission(t *testing.T) {
	req := reefer.RightsAssertionRequest{Actor: "writer.420", Wallet: "0x" + strings.Repeat("1", 40), PublicationID: "pub_example",
		Revision: 1, BodyDigest: strings.Repeat("2", 64), ChainID: 420, Network: "local"}
	a, b, err := reefer.RevisionRightsIDs(req)
	if err != nil || a == b {
		t.Fatal(a, b, err)
	}
	req.Revision++
	c, d, err := reefer.RevisionRightsIDs(req)
	if err != nil || a == c || b == d {
		t.Fatal("revision not domain separated", err)
	}
	req.Revision = 0
	if _, _, err := reefer.RevisionRightsIDs(req); err == nil {
		t.Fatal("invalid revision")
	}
	if _, err := newRRRightsGateway(rrRightsConfig{}, nil); err == nil {
		t.Fatal("unconfigured Registry accepted")
	}
	g := rrRightsGateway{}
	if _, err := g.assert(context.Background(), req); err == nil {
		t.Fatal("invalid request admitted")
	}
}

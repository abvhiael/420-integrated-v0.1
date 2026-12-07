package indexerclient

import (
	"context"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"
)

func ValidHash(hash string) bool {
	if len(hash) != 66 || !strings.HasPrefix(hash, "0x") || strings.Trim(hash[2:], "0") == "" {
		return false
	}
	_, err := hex.DecodeString(hash[2:])
	return err == nil
}

// Checkpoint interprets the finality policy applied to the indexed projection.
func (s Status) Checkpoint() (SnapshotProvenance, error) {
	chain, ce := strconv.ParseUint(s.ChainID, 10, 64)
	height, he := strconv.ParseUint(s.IndexedHead, 10, 64)
	stamp, te := strconv.ParseInt(s.IndexedHeadTimestamp, 10, 64)
	if s.Authoritative || ce != nil || chain == 0 || he != nil || height == 0 || te != nil || stamp <= 0 || !ValidHash(s.IndexedHeadHash) {
		return SnapshotProvenance{}, errors.New("invalid Indexer checkpoint identity")
	}
	p := SnapshotProvenance{ChainID: chain, IndexedHeight: height, IndexedHeadHash: strings.ToLower(s.IndexedHeadHash),
		IndexedAt: time.Unix(stamp, 0).UTC(), FinalityMode: s.Finality.Mode}
	if s.Finality.Mode != "head" {
		safe, err := strconv.ParseUint(s.Finality.SafeHead, 10, 64)
		if err != nil || safe == 0 || safe > height {
			return SnapshotProvenance{}, errors.New("invalid Indexer finality target")
		}
		p.SafeHeight = safe
	}
	switch s.Finality.Mode {
	case "head", "finalized":
		if s.Finality.Confirmations != "" {
			return SnapshotProvenance{}, errors.New("unexpected Indexer confirmation depth")
		}
		if s.Finality.Mode == "finalized" {
			p.FinalizedHeight = p.SafeHeight
		}
	case "confirmations":
		depth, err := strconv.ParseUint(s.Finality.Confirmations, 10, 64)
		if err != nil || depth == 0 {
			return SnapshotProvenance{}, errors.New("invalid Indexer confirmation depth")
		}
		p.Confirmations = depth
	default:
		return SnapshotProvenance{}, errors.New("unsupported Indexer finality policy")
	}
	return p, nil
}

func (c *Client) Genesis(ctx context.Context) (string, error) {
	var block struct {
		ChainID string `json:"chainId"`
		Number  string `json:"number"`
		Hash    string `json:"hash"`
	}
	path := "/v1/blocks/0?chainId=" + strconv.FormatUint(c.requiredChainID, 10)
	if err := c.getData(ctx, path, &block); err != nil {
		return "", err
	}
	if block.ChainID != strconv.FormatUint(c.requiredChainID, 10) || block.Number != "0" || !ValidHash(block.Hash) {
		return "", errors.New("invalid Indexer genesis identity")
	}
	return strings.ToLower(block.Hash), nil
}

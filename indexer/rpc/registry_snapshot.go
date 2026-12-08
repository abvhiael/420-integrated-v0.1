package rpc

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/420integrated/420-integrated/indexer/internal/ethhash"
	"github.com/420integrated/420-integrated/indexer/model"
)

func (c *Client) VerifyRegistryCheckpoint(ctx context.Context, checkpoint model.RegistryCheckpoint) error {
	if !checkpoint.Valid() {
		return fmt.Errorf("invalid Registry checkpoint")
	}
	var chain string
	if err := c.call(ctx, "eth_chainId", []any{}, &chain); err != nil {
		return err
	}
	id, err := parseHexUint64(chain)
	if err != nil || id != checkpoint.ChainID {
		return fmt.Errorf("Registry chain ID mismatch")
	}
	if err := c.VerifyRegistryBlock(ctx, checkpoint.ChainID, 0, checkpoint.GenesisHash); err != nil {
		return fmt.Errorf("Registry genesis: %w", err)
	}
	tip, err := c.FinalizedBlock(ctx, checkpoint.ChainID, "")
	if err != nil || tip.Number < checkpoint.FinalizedBlock {
		return fmt.Errorf("Registry checkpoint exceeds RPC finality")
	}
	if tip.Number == checkpoint.FinalizedBlock && !strings.EqualFold(tip.Hash, checkpoint.FinalizedHash) {
		return fmt.Errorf("Registry checkpoint disagrees with RPC finalized tag")
	}
	block := map[string]any{"blockHash": checkpoint.FinalizedHash, "requireCanonical": true}
	var code string
	if err := c.call(ctx, "eth_getCode", []any{checkpoint.RegistryAddress, block}, &code); err != nil {
		return err
	}
	raw, err := hex.DecodeString(strings.TrimPrefix(code, "0x"))
	if err != nil || !strings.HasPrefix(code, "0x") || len(raw) == 0 {
		return fmt.Errorf("Registry runtime unavailable")
	}
	hash := ethhash.Keccak256(raw)
	if !strings.EqualFold("0x"+hex.EncodeToString(hash[:]), checkpoint.RegistryRuntimeHash) {
		return fmt.Errorf("Registry runtime hash mismatch")
	}
	return c.VerifyRegistryBlock(ctx, checkpoint.ChainID, checkpoint.FinalizedBlock, checkpoint.FinalizedHash)
}

func (c *Client) VerifyRegistryBlock(ctx context.Context, chain, height uint64, hash string) error {
	block, err := c.BlockByTag(ctx, chain, fmt.Sprintf("0x%x", height), model.FinalityFinalized, "")
	if err != nil {
		return err
	}
	if block.Number != height || !strings.EqualFold(block.Hash, hash) {
		return fmt.Errorf("Registry block %d hash mismatch", height)
	}
	return nil
}

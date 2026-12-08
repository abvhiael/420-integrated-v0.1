package model

import (
	"encoding/hex"
	"strings"
)

// RegistryBinding identifies a release-approved ProtocolRegistry deployment.
type RegistryBinding struct {
	ChainID             uint64 `json:"chainId"`
	GenesisHash         string `json:"genesisHash"`
	RegistryAddress     string `json:"registryAddress"`
	RegistryRuntimeHash string `json:"registryRuntimeHash"`
	FinalityMode        string `json:"finalityMode"`
}

const RPCFinalized = "rpc-finalized"

func (b RegistryBinding) Valid() bool {
	return b.ChainID != 0 && validHex(b.GenesisHash, 32) &&
		validHex(b.RegistryAddress, 20) && validHex(b.RegistryRuntimeHash, 32) &&
		b.FinalityMode == RPCFinalized
}

func validHex(s string, size int) bool {
	if len(s) != 2+size*2 || !strings.HasPrefix(s, "0x") || s[2:] == strings.Repeat("0", size*2) {
		return false
	}
	_, err := hex.DecodeString(s[2:])
	return err == nil
}

type RegistryCheckpoint struct {
	RegistryBinding
	FinalizedBlock uint64 `json:"finalizedBlock"`
	FinalizedHash  string `json:"finalizedHash"`
}

func (c RegistryCheckpoint) Valid() bool {
	return c.RegistryBinding.Valid() && c.FinalizedBlock != 0 && validHex(c.FinalizedHash, 32)
}

type RegistrySnapshot struct {
	RegistryCheckpoint
	Logs []LogRecord `json:"logs"`
}

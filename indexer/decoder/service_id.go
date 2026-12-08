package decoder

import (
	"encoding/hex"

	"github.com/420integrated/420-integrated/indexer/internal/ethhash"
)

// ProtocolRegistryServiceID converts the canonical text descriptor from
// ServiceIds420.sol to the bytes32 identifier emitted by ProtocolRegistry.
func ProtocolRegistryServiceID(descriptor string) string {
	hash := ethhash.Keccak256([]byte(descriptor))
	return "0x" + hex.EncodeToString(hash[:])
}

package treasuryread

import "github.com/420integrated/420-integrated/indexer/internal/ethhash"

func keccak256(data []byte) [32]byte { return ethhash.Keccak256(data) }

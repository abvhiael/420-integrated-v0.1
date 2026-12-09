package qualification

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

const (
	ReleaseHeader = "X-420Search-Release"
	IndexerHeader = "X-420Search-Indexer"
)

// IndexerIdentity identifies Search's configured Indexer endpoint without publishing its URL.
func IndexerIdentity(endpoint string) string {
	digest := sha256.Sum256([]byte(strings.TrimRight(strings.TrimSpace(endpoint), "/")))
	return hex.EncodeToString(digest[:])
}

func IsDigest(value string, bytes int) bool {
	if len(value) != bytes*2 || value != strings.ToLower(value) || strings.Trim(value, "0") == "" {
		return false
	}
	_, err := hex.DecodeString(value)
	return err == nil
}

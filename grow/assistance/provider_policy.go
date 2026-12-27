package assistance

import (
	"errors"
)

// ExternalFeaturePolicy describes deployment capabilities, not tenant consent.
// Until canonical AI/Compute approval, encrypted provider transport and
// Media/Storage authority are independently qualified, no enable mode exists.
type ExternalFeaturePolicy struct {
	AI           string `json:"ai"`
	Compute      string `json:"compute"`
	PrivateMedia string `json:"privateMedia"`
	Storage      string `json:"storage"`
}

const Deferred = "DEFERRED_FAIL_CLOSED"

func ExternalFeatures() ExternalFeaturePolicy {
	return ExternalFeaturePolicy{AI: Deferred, Compute: Deferred, PrivateMedia: Deferred, Storage: Deferred}
}

// ValidateExternalModes rejects attempted deployment activation. The private
// server has no approved provider route, media uploader, storage credential,
// executor or autonomous mutation capability. Empty mode is safely deferred.
func ValidateExternalModes(getenv func(string) string) error {
	for _, key := range []string{"GROW_AI_MODE", "GROW_COMPUTE_MODE", "GROW_PRIVATE_MEDIA_MODE", "GROW_STORAGE_MODE"} {
		if value := getenv(key); value != "" && value != "deferred" {
			return errors.New("external Grow provider activation is not qualified: " + key)
		}
	}
	return nil
}

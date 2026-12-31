package reeferreview

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

const CanonicalStorageProtocol = "reefer-storage-canonical-v1"
const encryptedStoragePrefix = "storage420-encrypted:v1:"
const encryptedBodyLimit = 1 << 20

// The app holds an externally supplied key; the Storage provider receives
// only authenticated ciphertext. The canonical ObjectRef describes those
// ciphertext bytes, while publication metadata retains the plaintext digest.
type EncryptedStorage420BlobAdapter struct {
	inner Storage420BlobAdapter
	key   [32]byte
	scope string
}

type encryptedStorageReference struct {
	Digest string `json:"digest"`
	Ref    string `json:"ref"`
	MAC    string `json:"mac"`
}

func NewEncryptedStorage420BlobAdapter(provider Storage420PrivateProvider, key []byte, chain uint64, network string) (*EncryptedStorage420BlobAdapter, error) {
	if len(key) != 32 || bytes.Equal(key, make([]byte, 32)) || chain == 0 || network == "" || strings.TrimSpace(network) != network || strings.ContainsRune(network, 0) {
		return nil, ErrStorageSecurity
	}
	a := &EncryptedStorage420BlobAdapter{inner: Storage420BlobAdapter{Provider: provider}, scope: fmt.Sprintf("%d/%s", chain, network)}
	copy(a.key[:], key)
	return a, nil
}

func (a *EncryptedStorage420BlobAdapter) BlobSecurity() BlobSecurityProfile {
	if a == nil || a.scope == "" {
		return BlobSecurityProfile{}
	}
	return a.inner.BlobSecurity()
}

func (a *EncryptedStorage420BlobAdapter) Put(context.Context, string, []byte) (string, error) {
	return "", ErrStorageSecurity
}

func (a *EncryptedStorage420BlobAdapter) Get(context.Context, string) ([]byte, error) {
	return nil, ErrStorageSecurity
}

func validEncryptedScope(owner, digest string) bool {
	if owner == "" || len(owner) > 256 || strings.TrimSpace(owner) != owner || strings.ContainsRune(owner, 0) || len(digest) != 64 || strings.ToLower(digest) != digest {
		return false
	}
	_, err := hex.DecodeString(digest)
	return err == nil
}

func (a *EncryptedStorage420BlobAdapter) domain(purpose string, fields ...string) []byte {
	raw, _ := json.Marshal(append([]string{"420/reefer-review/storage/v1", a.scope, purpose}, fields...))
	return raw
}

func (a *EncryptedStorage420BlobAdapter) mac(purpose string, fields ...string) []byte {
	h := hmac.New(sha256.New, a.key[:])
	_, _ = h.Write(a.domain(purpose, fields...))
	return h.Sum(nil)
}

func (a *EncryptedStorage420BlobAdapter) bodyCipher(owner, digest string) (cipher.AEAD, []byte, error) {
	if a == nil || a.scope == "" || !validEncryptedScope(owner, digest) {
		return nil, nil, ErrStorageSecurity
	}
	// A distinct HMAC-derived AES-256 key per owner, chain, network and
	// plaintext SHA-256 permits deterministic replay of identical content.
	// GCM's all-zero nonce is used only with that content-specific key.
	// Different plaintexts require distinct keys (SHA-256 collision resistance).
	block, err := aes.NewCipher(a.mac("body-key", owner, digest))
	if err != nil {
		return nil, nil, err
	}
	gcm, err := cipher.NewGCM(block)
	return gcm, a.domain("body-aad", owner, digest), err
}

func (a *EncryptedStorage420BlobAdapter) seal(owner, digest string, body []byte) ([]byte, error) {
	if len(body) == 0 || len(body) > encryptedBodyLimit || sha256Hex(body) != digest {
		return nil, ErrStorageIntegrity
	}
	gcm, aad, err := a.bodyCipher(owner, digest)
	if err != nil {
		return nil, err
	}
	return gcm.Seal(nil, make([]byte, gcm.NonceSize()), body, aad), nil
}

// PlacementDigest is a read-only pre-admission calculation for the trusted
// owner. It neither creates a Storage agreement nor exposes key material.
func (a *EncryptedStorage420BlobAdapter) PlacementDigest(owner string, body []byte) (string, uint64, error) {
	data, err := a.seal(owner, sha256Hex(body), body)
	if err != nil {
		return "", 0, err
	}
	return sha256Hex(data), uint64(len(data)), nil
}

func (a *EncryptedStorage420BlobAdapter) PutForOwner(ctx context.Context, owner, digest string, body []byte) (string, error) {
	if err := validateBlobSecurity(a); err != nil {
		return "", err
	}
	data, err := a.seal(owner, digest, body)
	if err != nil {
		return "", err
	}
	ref, err := a.inner.PutForOwner(ctx, owner, sha256Hex(data), data)
	if err != nil {
		return "", err
	}
	wrapped := encryptedStorageReference{Digest: digest, Ref: ref, MAC: hex.EncodeToString(a.mac("reference", owner, digest, ref))}
	raw, err := json.Marshal(wrapped)
	if err != nil {
		return "", err
	}
	return encryptedStoragePrefix + base64.RawURLEncoding.EncodeToString(raw), nil
}

func (a *EncryptedStorage420BlobAdapter) GetForOwner(ctx context.Context, owner, ref string) ([]byte, error) {
	if err := validateBlobSecurity(a); err != nil {
		return nil, err
	}
	if len(ref) > 8192 || !strings.HasPrefix(ref, encryptedStoragePrefix) {
		return nil, ErrStorageIntegrity
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(ref, encryptedStoragePrefix))
	if err != nil {
		return nil, ErrStorageIntegrity
	}
	var wrapped encryptedStorageReference
	if json.Unmarshal(raw, &wrapped) != nil || !validEncryptedScope(owner, wrapped.Digest) {
		return nil, ErrStorageIntegrity
	}
	tag, err := hex.DecodeString(wrapped.MAC)
	if err != nil || !hmac.Equal(tag, a.mac("reference", owner, wrapped.Digest, wrapped.Ref)) {
		return nil, ErrStorageIntegrity
	}
	// Reject owner/key/reference substitution before retrieving any bytes.
	data, err := a.inner.GetForOwner(ctx, owner, wrapped.Ref)
	if err != nil {
		return nil, err
	}
	gcm, aad, err := a.bodyCipher(owner, wrapped.Digest)
	if err != nil || len(data) > encryptedBodyLimit+16 {
		return nil, ErrStorageIntegrity
	}
	body, err := gcm.Open(nil, make([]byte, gcm.NonceSize()), data, aad)
	if err != nil || len(body) == 0 || sha256Hex(body) != wrapped.Digest {
		return nil, ErrStorageIntegrity
	}
	return body, nil
}

var _ OwnerScopedBlobStore = (*EncryptedStorage420BlobAdapter)(nil)

package reeferreview

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestRRR05EncryptedCanonicalBodyRoundTrip(t *testing.T) {
	ctx := context.Background()
	provider := newRR5StorageProvider()
	key := bytes.Repeat([]byte{7}, 32)
	a, err := NewEncryptedStorage420BlobAdapter(provider, key, 420, "local")
	if err != nil {
		t.Fatal(err)
	}
	body := []byte("article plaintext must never reach storage")
	digest := sha256Hex(body)
	ref, err := a.PutForOwner(ctx, "writer.420", digest, body)
	if err != nil {
		t.Fatal(err)
	}
	root, size, err := a.PlacementDigest("writer.420", body)
	if err != nil || size != uint64(len(body)+16) {
		t.Fatalf("placement calculation: %s %d %v", root, size, err)
	}
	for _, stored := range provider.blobs {
		if bytes.Contains(stored.body, body) || stored.object.ShardRoot != root || stored.object.SizeBytes != size {
			t.Fatal("provider did not receive committed ciphertext")
		}
	}
	reopened, _ := NewEncryptedStorage420BlobAdapter(provider, key, 420, "local")
	replay, err := reopened.PutForOwner(ctx, "writer.420", digest, body)
	if err != nil || replay != ref || len(provider.blobs) != 1 {
		t.Fatalf("same content did not replay same encrypted placement: %v", err)
	}
	got, err := reopened.GetForOwner(ctx, "writer.420", ref)
	if err != nil || !bytes.Equal(got, body) {
		t.Fatalf("restart round trip: %v", err)
	}
	before := provider.getCalls
	wrong, _ := NewEncryptedStorage420BlobAdapter(provider, bytes.Repeat([]byte{8}, 32), 420, "local")
	if _, err := wrong.GetForOwner(ctx, "writer.420", ref); !errors.Is(err, ErrStorageIntegrity) {
		t.Fatalf("wrong key accepted: %v", err)
	}
	if _, err := reopened.GetForOwner(ctx, "another.420", ref); !errors.Is(err, ErrStorageIntegrity) {
		t.Fatalf("wrong owner accepted: %v", err)
	}
	if provider.getCalls != before {
		t.Fatal("unauthorized encrypted reference reached storage")
	}
	other, _, err := reopened.PlacementDigest("another.420", body)
	if err != nil || other == root {
		t.Fatal("cross-owner ciphertext equality")
	}
	provider.tamper = true
	if _, err := reopened.GetForOwner(ctx, "writer.420", ref); !errors.Is(err, ErrStorageIntegrity) {
		t.Fatalf("corrupt ciphertext accepted: %v", err)
	}
}

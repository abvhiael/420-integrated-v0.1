package reeferreview

import (
	"context"
	"errors"
	"testing"

	storage420 "github.com/420integrated/420-integrated/sdk/storage420"
)

type readbackStorageFixture struct {
	owner   string
	object  storage420.ObjectRef
	body    []byte
	readErr error
	corrupt bool
	reads   int
}

func (f *readbackStorageFixture) SecurityProfile() BlobSecurityProfile {
	return BlobSecurityProfile{Qualified420Storage: true, EncryptedAtRest: true, ExternalKeyCustody: true, OwnerScopedAccess: true, SHA256Integrity: true}
}

func (f *readbackStorageFixture) PutPrivate(_ context.Context, owner, digest string, body []byte) (storage420.ObjectRef, error) {
	f.owner = owner
	f.body = append([]byte(nil), body...)
	f.object = storage420.ObjectRef{ObjectID: "object", ManifestID: "manifest", CommitmentID: "commitment", ShardRoot: digest, SizeBytes: uint64(len(body))}
	return f.object, nil
}

func (f *readbackStorageFixture) GetPrivate(_ context.Context, owner string, object storage420.ObjectRef) ([]byte, error) {
	f.reads++
	if owner != f.owner || object != f.object {
		return nil, errors.New("unexpected readback scope")
	}
	if f.readErr != nil {
		return nil, f.readErr
	}
	out := append([]byte(nil), f.body...)
	if f.corrupt {
		out[0] ^= 1
	}
	return out, nil
}

func TestRRR05StorageWriteRequiresVerifiedReadback(t *testing.T) {
	ctx := context.Background()
	body := []byte("article body")
	unavailable := errors.New("storage unavailable")
	for _, tc := range []struct {
		name    string
		readErr error
		corrupt bool
		want    error
	}{
		{name: "verified"},
		{name: "unavailable", readErr: unavailable, want: unavailable},
		{name: "corrupt", corrupt: true, want: ErrStorageIntegrity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &readbackStorageFixture{readErr: tc.readErr, corrupt: tc.corrupt}
			a := Storage420BlobAdapter{Provider: f}
			ref, err := a.PutForOwner(ctx, "writer.420", sha256Hex(body), body)
			if !errors.Is(err, tc.want) || (ref != "") != (tc.want == nil) || f.reads != 1 {
				t.Fatalf("ref=%q err=%v reads=%d", ref, err, f.reads)
			}
			if tc.want != nil {
				return
			}
			got, err := decodeStorageRef(ref)
			if err != nil || got != f.object {
				t.Fatalf("incorrect object reference: %v, %v", got, err)
			}
		})
	}
}

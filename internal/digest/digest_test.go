// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package digest_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"

	"github.com/BlindspotSoftware/dutctl/internal/digest"

	pb "github.com/BlindspotSoftware/dutctl/protobuf/gen/dutctl/v1"
)

// knownSum is the SHA-256 of "abc", the canonical NIST test vector, so a change
// of algorithm cannot pass unnoticed.
const knownSum = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"

// A file sent in chunks carries its size on the first chunk and the digest of
// the whole file on the final one.
func TestHashAndDescribe(t *testing.T) {
	sum := sha256.New()
	first := &pb.FileChunk{ChunkNumber: 0, ChunkData: []byte("a")}
	final := &pb.FileChunk{ChunkNumber: 1, ChunkData: []byte("bc"), IsFinal: true}

	digest.HashAndDescribe(first, 3, sum)
	digest.HashAndDescribe(final, 3, sum)

	if first.GetFileSize() != 3 || first.GetSha256() != nil {
		t.Errorf("first chunk: size %d, digest %x, want size 3 and no digest", first.GetFileSize(), first.GetSha256())
	}

	if got := hex.EncodeToString(final.GetSha256()); final.GetFileSize() != 0 || got != knownSum {
		t.Errorf("final chunk: size %d, digest %s, want size 0 and digest %s", final.GetFileSize(), got, knownSum)
	}
}

// A digest that is missing or has the wrong length breaks the protocol; one of
// the right length that does not match means damaged content.
func TestCheck(t *testing.T) {
	got := sha256.Sum256([]byte("firmware"))

	// A single flipped byte, the shape the transport corruption took.
	damaged := got
	damaged[0] ^= 0x01

	for _, tc := range []struct {
		name string
		want []byte
		err  error
	}{
		{"match", got[:], nil},
		{"missing", nil, digest.ErrNoDigest},
		{"wrong length", got[:31], digest.ErrNoDigest},
		{"damaged", damaged[:], digest.ErrMismatch},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := digest.Check(got[:], tc.want)
			if !errors.Is(err, tc.err) {
				t.Errorf("Check = %v, want %v", err, tc.err)
			}
		})
	}
}

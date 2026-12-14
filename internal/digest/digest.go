// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package digest holds what the dutctl client and the dutagent share to check
// a file transfer: the sender puts the SHA-256 of the file on the final chunk,
// and the receiver checks it before the file counts.
//
// Connect and TCP validate framing, not content. A path that damages bytes and
// recomputes checksums (a NIC offload engine re-splitting packets for a
// userspace VPN, for one) delivers a full-length, well-formed, wrong file that
// nothing else in dutctl would notice.
package digest

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"

	pb "github.com/BlindspotSoftware/dutctl/protobuf/gen/dutctl/v1"
)

var (
	// ErrNoDigest marks a final chunk without a SHA-256, or with one of the wrong
	// length: the sender broke the protocol.
	ErrNoDigest = errors.New("final chunk carries no valid SHA-256")

	// ErrMismatch marks a file that does not hash to the SHA-256 sent with it:
	// the transport damaged it.
	ErrMismatch = errors.New("file corrupted in transit")
)

// HashAndDescribe feeds the data of chunk into sum, the SHA-256 of the file so
// far, and puts what the sender knows of its file on chunk: the size on chunk
// 0, and on the final chunk the digest of the whole file.
func HashAndDescribe(chunk *pb.FileChunk, size int64, sum hash.Hash) {
	sum.Write(chunk.GetChunkData())

	if chunk.GetChunkNumber() == 0 {
		chunk.FileSize = size
	}

	if chunk.GetIsFinal() {
		chunk.Sha256 = sum.Sum(nil)
	}
}

// Check compares got, the SHA-256 of the received file, with want, the one sent
// on the final chunk. It returns ErrNoDigest if want is no SHA-256, and
// ErrMismatch with both digests if the two differ.
func Check(got, want []byte) error {
	switch {
	case len(want) != sha256.Size:
		return fmt.Errorf("%w: got %d bytes", ErrNoDigest, len(want))
	case !bytes.Equal(got, want):
		return fmt.Errorf("%w: want %s, got %s", ErrMismatch, hex.EncodeToString(want), hex.EncodeToString(got))
	}

	return nil
}

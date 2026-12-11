// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package rpc

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BlindspotSoftware/dutctl/internal/statedir"
)

// keyFile is the name of the key file in the state directory. dutagent and
// dutserver use the same file, so a client meets one key at a host and port,
// whichever of them serves it.
const keyFile = "key.pem"

// keyFileMode lets the owner read a key file LoadKey creates, and nobody write
// it, so a file a client sends to an agent cannot replace the key, unless the
// agent runs as root.
const keyFileMode = 0o400

// pinPrefix starts every pin and names the hash it is made with.
const pinPrefix = "sha256:"

// ErrNoKeyPlace is wrapped in the error of LoadKey when there is no state
// directory, or the key cannot be created in it. Match it with errors.Is.
var ErrNoKeyPlace = errors.New("no place to keep a key")

// Key is the key a dutagent or dutserver shows over TLS, with the certificate
// it presents for it.
type Key struct {
	cert tls.Certificate
	pin  string
}

// LoadKey returns the key in key.pem in the state directory (see
// statedir.Path), a PEM-encoded PKCS #8 ECDSA P-256 private key, as openssl
// genpkey writes it. Without a file, it creates a key there that only its
// owner may read. It refuses a file it cannot parse, and one that others than
// its owner may read or write, rather than replace it.
//
// The certificate for the key is self-signed and made at every load. A client
// checks the key and nothing else of it, not its name, its issuer or its
// dates, so an agent without a clock serves it as well.
func LoadKey() (*Key, error) {
	path := statedir.Path(keyFile)
	if path == "" {
		return nil, fmt.Errorf("%w: set XDG_STATE_HOME or HOME", ErrNoKeyPlace)
	}

	return loadKey(path)
}

// loadKey is LoadKey for the key file at path.
func loadKey(path string) (*Key, error) {
	data, err := readKeyFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		err = createKey(path)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrNoKeyPlace, err)
		}

		data, err = readKeyFile(path)
	}

	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode(data)
	if block == nil || block.Type != "PRIVATE KEY" {
		return nil, fmt.Errorf("%s holds no PEM-encoded PKCS #8 private key", path)
	}

	priv, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	ecKey, ok := priv.(*ecdsa.PrivateKey)
	if !ok || ecKey.Curve != elliptic.P256() {
		return nil, fmt.Errorf("%s holds no ECDSA P-256 key", path)
	}

	return newKey(ecKey)
}

// Pin returns the pin of k: "sha256:" and the SHA-256 hash of its public key,
// as the SubjectPublicKeyInfo of its certificate, in base64url without padding.
func (k *Key) Pin() string {
	return k.pin
}

// serverConfig returns the TLS configuration a server presents k with.
func (k *Key) serverConfig() *tls.Config {
	return &tls.Config{
		Certificates: []tls.Certificate{k.cert},
		MinVersion:   tls.VersionTLS13,
		NextProtos:   []string{"h2", "http/1.1"},
	}
}

// pinOf returns the pin of the public key spki, a DER-encoded
// SubjectPublicKeyInfo.
func pinOf(spki []byte) string {
	sum := sha256.Sum256(spki)

	return pinPrefix + base64.RawURLEncoding.EncodeToString(sum[:])
}

// validPin reports whether pin is one pinOf could return. Its hash has the
// length of an encoded SHA-256 sum and decodes strictly, so no other spelling
// of a hash, not even one with a line break in it, passes for its pin.
func validPin(pin string) bool {
	hash, ok := strings.CutPrefix(pin, pinPrefix)
	if !ok {
		return false
	}

	if len(hash) != base64.RawURLEncoding.EncodedLen(sha256.Size) {
		return false
	}

	sum, err := base64.RawURLEncoding.Strict().DecodeString(hash)

	return err == nil && len(sum) == sha256.Size
}

// newKey makes the certificate for signer, with a random serial number.
func newKey(signer crypto.Signer) (*Key, error) {
	tmpl := &x509.Certificate{
		Subject:   pkix.Name{CommonName: "dutctl"},
		NotBefore: time.Unix(0, 0),
		NotAfter:  time.Date(9999, time.December, 31, 23, 59, 59, 0, time.UTC),
	}

	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, signer.Public(), signer)
	if err != nil {
		return nil, fmt.Errorf("making the certificate: %w", err)
	}

	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, fmt.Errorf("parsing the certificate: %w", err)
	}

	return &Key{
		cert: tls.Certificate{Certificate: [][]byte{der}, PrivateKey: signer, Leaf: leaf},
		pin:  pinOf(leaf.RawSubjectPublicKeyInfo),
	}, nil
}

// readKeyFile reads the key file at path, which only its owner may read or
// write.
func readKeyFile(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, err
	}

	if info.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("%s may be read or written by others than its owner: chmod 400 it", path)
	}

	return io.ReadAll(file)
}

// createKey writes a new key to path. It writes the key to a file of its own
// first and links that to path, so path never shows half a key, and a key that
// another start created in the meantime stays.
func createKey(path string) error {
	const dirMode = 0o700

	dir := filepath.Dir(path)

	err := os.MkdirAll(dir, dirMode)
	if err != nil {
		return err
	}

	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}

	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, ".key-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	err = writeKey(tmp, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
	if err != nil {
		return err
	}

	err = os.Link(tmp.Name(), path)
	if errors.Is(err, fs.ErrExist) {
		// Another start was first; its key is the one to keep.
		return nil
	}

	if err != nil {
		return err
	}

	// Sync the directory too, so the key a start logged is the one after a
	// power cut.
	parent, err := os.Open(dir)
	if err != nil {
		return err
	}

	return errors.Join(parent.Sync(), parent.Close())
}

// writeKey writes data to file, syncs and closes it.
func writeKey(file *os.File, data []byte) error {
	err := file.Chmod(keyFileMode)
	if err != nil {
		return errors.Join(err, file.Close())
	}

	_, err = file.Write(data)
	if err != nil {
		return errors.Join(err, file.Close())
	}

	return errors.Join(file.Sync(), file.Close())
}

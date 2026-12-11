// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package rpc

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// The first load creates a key only its owner may read, in a directory only
// its owner may enter; later loads return the same key.
func TestLoadKeyCreatesAKeyAndKeepsIt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dutctl", keyFile)

	first, err := loadKey(path)
	if err != nil {
		t.Fatalf("loadKey() = %v, want nil", err)
	}

	for file, want := range map[string]os.FileMode{path: 0o400, filepath.Dir(path): 0o700 | os.ModeDir} {
		info, err := os.Stat(file)
		if err != nil {
			t.Fatalf("stat %s: %v", file, err)
		}

		if got := info.Mode(); got != want {
			t.Errorf("mode of %s = %v, want %v", file, got, want)
		}
	}

	again, err := loadKey(path)
	if err != nil {
		t.Fatalf("loadKey() again = %v, want nil", err)
	}

	if again.Pin() != first.Pin() {
		t.Errorf("pin after a second load = %s, want %s", again.Pin(), first.Pin())
	}
}

// testKey is a P-256 key from openssl genpkey, and testPin its pin from
// openssl: the SHA-256 hash of its public key in base64url without padding.
const (
	testKey = `-----BEGIN PRIVATE KEY-----
MIGHAgEAMBMGByqGSM49AgEGCCqGSM49AwEHBG0wawIBAQQg51CAy2pIdOM/xuI6
OYqn5kvb1wxpuu0DnXYNZIW06mihRANCAATu0Mz4RlX/IwBmk3CZnw3GMOQZBd1i
ssyL4adgkptCAE0TLELuYdn1GNPrnI8mWasVZ+VhMDWyD8uf1gHqTGeI
-----END PRIVATE KEY-----
`
	testPin = "sha256:xe1anay9sRYEK-MxGoSLgqSqsJ4pGzQYdO7xlq1wA_g"
)

// A key from openssl loads, and its pin is the one openssl computes for it.
func TestLoadKeyLoadsAKeyOfOpenSSL(t *testing.T) {
	path := filepath.Join(t.TempDir(), keyFile)
	writeFile(t, path, []byte(testKey), 0o600)

	key, err := loadKey(path)
	if err != nil {
		t.Fatalf("loadKey() = %v, want nil", err)
	}

	if key.Pin() != testPin {
		t.Errorf("Pin() = %s, want %s", key.Pin(), testPin)
	}
}

// Without a state directory, or with one the key cannot be created in, there
// is no place for a key.
func TestLoadKeyFindsNoPlaceForAKey(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("HOME", "")

	if _, err := LoadKey(); !errors.Is(err, ErrNoKeyPlace) {
		t.Errorf("LoadKey() without a state directory = %v, want ErrNoKeyPlace", err)
	}

	if os.Geteuid() == 0 {
		t.Skip("root creates a key in a read-only directory")
	}

	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatalf("chmod %s: %v", dir, err)
	}

	if _, err := loadKey(filepath.Join(dir, "dutctl", keyFile)); !errors.Is(err, ErrNoKeyPlace) {
		t.Errorf("loadKey() in a read-only directory = %v, want ErrNoKeyPlace", err)
	}
}

// A key file that is broken, or that others may read, fails the load and
// stays as it is: a new key would fail every client that knows the old one.
func TestLoadKeyRefusesAFileItDoesNotTrust(t *testing.T) {
	p384, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatalf("generating a key: %v", err)
	}

	der, err := x509.MarshalPKCS8PrivateKey(p384)
	if err != nil {
		t.Fatalf("marshalling the key: %v", err)
	}

	tests := []struct {
		name string
		data []byte
		mode os.FileMode
	}{
		{"not PEM", []byte("garbage"), 0o600},
		{"empty", nil, 0o600},
		{"a P-384 key", pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600},
		{"readable by the group", []byte(testKey), 0o640},
		{"writable by others", []byte(testKey), 0o602},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), keyFile)
			writeFile(t, path, tt.data, tt.mode)

			_, err := loadKey(path)
			if err == nil || errors.Is(err, ErrNoKeyPlace) {
				t.Fatalf("loadKey() = %v, want an error that ends the start", err)
			}

			if got, err := os.ReadFile(path); err != nil || string(got) != string(tt.data) {
				t.Errorf("the file changed: %q, %v", got, err)
			}
		})
	}
}

// Two starts that create the key at once end up with the same key.
func TestLoadKeyCreatesOneKeyForStartsAtOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), keyFile)

	const starts = 8

	pins := make([]string, starts)

	var wg sync.WaitGroup

	for i := range starts {
		wg.Go(func() {
			key, err := loadKey(path)
			if err != nil {
				t.Errorf("loadKey() = %v, want nil", err)

				return
			}

			pins[i] = key.Pin()
		})
	}

	wg.Wait()

	for _, pin := range pins[1:] {
		if pin != pins[0] {
			t.Fatalf("pins %v, want one", pins)
		}
	}
}

// writeFile writes data to path with mode, whatever the umask.
func writeFile(t *testing.T, path string, data []byte, mode os.FileMode) {
	t.Helper()

	if err := os.WriteFile(path, data, mode); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}

	if err := os.Chmod(path, mode); err != nil {
		t.Fatalf("chmod %s: %v", path, err)
	}
}

// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package rpc_test

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/BlindspotSoftware/dutctl/internal/log"
	"github.com/BlindspotSoftware/dutctl/internal/rpc"
)

// TestListenAndServeBindFailure verifies that a server which cannot bind returns
// the error rather than reporting a (graceful) nil — the ctx is never cancelled,
// so the caller can tell a serve failure apart from a signal via ctx.Err().
func TestListenAndServeBindFailure(t *testing.T) {
	// Occupy a port so the server's own bind fails with "address already in use".
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to occupy a port: %v", err)
	}
	defer ln.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err = rpc.ListenAndServe(ctx, ln.Addr().String(), nil, http.NewServeMux())
	if err == nil {
		t.Fatal("expected a bind error, got nil")
	}

	if ctx.Err() != nil {
		t.Errorf("context should not be cancelled on a serve failure, got %v", ctx.Err())
	}
}

// listening is what an "rpc service listening" record names.
type listening struct {
	addr string
	pin  string
}

// listeningHandler passes what every "rpc service listening" record names on.
type listeningHandler struct {
	records chan listening
}

func (h listeningHandler) Enabled(context.Context, slog.Level) bool { return true }

func (h listeningHandler) Handle(_ context.Context, r slog.Record) error {
	if r.Message != "rpc service listening" {
		return nil
	}

	var rec listening

	r.Attrs(func(a slog.Attr) bool {
		switch a.Key {
		case "addr":
			rec.addr = a.Value.String()
		case "pin":
			rec.pin = a.Value.String()
		}

		return true
	})

	h.records <- rec

	return nil
}

func (h listeningHandler) WithAttrs([]slog.Attr) slog.Handler { return h }

func (h listeningHandler) WithGroup(string) slog.Handler { return h }

// TestListenAndServeLogsBoundAddress verifies that the server logs the address
// it bound, so a port 0 shows as the port the system picked, and that a client
// can connect once the line is logged.
func TestListenAndServeLogsBoundAddress(t *testing.T) {
	records := make(chan listening, 1)
	ctx, cancel := context.WithCancel(log.Into(context.Background(), slog.New(listeningHandler{records: records})))

	served := make(chan error, 1)

	go func() { served <- rpc.ListenAndServe(ctx, "127.0.0.1:0", nil, http.NewServeMux()) }()

	var addr string

	select {
	case rec := <-records:
		addr = rec.addr
	case err := <-served:
		t.Fatalf("the server stopped before it logged its address: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("the server logged no address")
	}

	if _, port, err := net.SplitHostPort(addr); err != nil || port == "0" {
		t.Fatalf("logged address %q, want the bound host:port", addr)
	}

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("connecting to the logged address: %v", err)
	}

	_ = conn.Close()

	cancel()

	if err := <-served; err != nil {
		t.Errorf("graceful stop returned %v", err)
	}
}

// loadKey loads a key of its own for the test, from a state directory of its
// own.
func loadKey(t *testing.T) *rpc.Key {
	t.Helper()

	t.Setenv("XDG_STATE_HOME", t.TempDir())

	key, err := rpc.LoadKey()
	if err != nil {
		t.Fatalf("LoadKey() = %v", err)
	}

	return key
}

// protoHandler answers with the protocol of each request.
var protoHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	_, _ = io.WriteString(w, r.Proto)
})

// startServer runs ListenAndServe with key and handler, and returns what its
// listening record names.
func startServer(t *testing.T, key *rpc.Key, handler http.Handler) listening {
	t.Helper()

	records := make(chan listening, 1)
	ctx, cancel := context.WithCancel(log.Into(context.Background(), slog.New(listeningHandler{records: records})))
	t.Cleanup(cancel)

	served := make(chan error, 1)

	go func() { served <- rpc.ListenAndServe(ctx, "127.0.0.1:0", key, handler) }()

	select {
	case rec := <-records:
		return rec
	case err := <-served:
		t.Fatalf("the server stopped before it listened: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("the server did not listen")
	}

	return listening{}
}

// get requests url over transport and returns the protocol the handler saw,
// and the TLS state of the connection, nil for cleartext.
func get(t *testing.T, transport *http.Transport, url string) (string, *tls.ConnectionState) {
	t.Helper()

	client := &http.Client{Transport: transport, Timeout: 5 * time.Second}

	resp, err := client.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}

	return string(body), resp.TLS
}

// tlsTransport speaks TLS with the given protocols. It does not check the
// server's certificate; the tests compare its key to the pin themselves.
func tlsTransport(protocols func(*http.Protocols)) *http.Transport {
	transport := &http.Transport{
		//nolint:gosec // the tests check the server's key against its pin
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS13},
	}
	transport.Protocols = new(http.Protocols)
	protocols(transport.Protocols)

	return transport
}

// cleartextTransport speaks HTTP/2 without TLS, as every client did before
// servers spoke TLS.
func cleartextTransport() *http.Transport {
	transport := &http.Transport{}
	transport.Protocols = new(http.Protocols)
	transport.Protocols.SetUnencryptedHTTP2(true)

	return transport
}

// pinOf returns the pin of the certificate the server showed in state:
// "sha256:" and the SHA-256 hash of its public key, in base64url without
// padding.
func pinOf(state *tls.ConnectionState) string {
	sum := sha256.Sum256(state.PeerCertificates[0].RawSubjectPublicKeyInfo)

	return "sha256:" + base64.RawURLEncoding.EncodeToString(sum[:])
}

// A server with a key serves TLS with it, over HTTP/2 and HTTP/1.1, and
// cleartext HTTP/2 and HTTP/1.1 on the same port, and logs the pin of the key.
func TestListenAndServeServesTLSAndCleartext(t *testing.T) {
	key := loadKey(t)

	rec := startServer(t, key, protoHandler)
	if rec.pin != key.Pin() {
		t.Errorf("logged pin %q, want %q", rec.pin, key.Pin())
	}

	proto, state := get(t, tlsTransport(func(p *http.Protocols) { p.SetHTTP2(true) }), "https://"+rec.addr)
	if proto != "HTTP/2.0" || state == nil || state.NegotiatedProtocol != "h2" {
		t.Errorf("TLS with HTTP/2: served %s, TLS %v", proto, state != nil)
	} else if got := pinOf(state); got != key.Pin() {
		t.Errorf("TLS with HTTP/2: the server showed the key %s, want %s", got, key.Pin())
	}

	proto, state = get(t, tlsTransport(func(p *http.Protocols) { p.SetHTTP1(true) }), "https://"+rec.addr)
	if proto != "HTTP/1.1" || state == nil {
		t.Errorf("TLS with HTTP/1.1: served %s, TLS %v", proto, state != nil)
	}

	proto, state = get(t, cleartextTransport(), "http://"+rec.addr)
	if proto != "HTTP/2.0" || state != nil {
		t.Errorf("cleartext HTTP/2: served %s, TLS %v", proto, state != nil)
	}

	proto, state = get(t, &http.Transport{}, "http://"+rec.addr)
	if proto != "HTTP/1.1" || state != nil {
		t.Errorf("cleartext HTTP/1.1: served %s, TLS %v", proto, state != nil)
	}
}

// A client that offers TLS 1.2 at most is refused.
func TestListenAndServeRefusesTLS12(t *testing.T) {
	rec := startServer(t, loadKey(t), protoHandler)

	transport := &http.Transport{
		//nolint:gosec // the handshake fails on the version, before the certificate matters
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true, MaxVersion: tls.VersionTLS12},
	}

	client := &http.Client{Transport: transport, Timeout: 5 * time.Second}

	resp, err := client.Get("https://" + rec.addr)
	if err == nil {
		resp.Body.Close()
		t.Fatal("a TLS 1.2 request succeeded, want it refused")
	}

	if !strings.Contains(err.Error(), "protocol version") {
		t.Errorf("a TLS 1.2 request failed with %v, want a protocol version alert", err)
	}
}

// A client that connects and sends nothing does not hold up the others, with
// or without TLS.
func TestListenAndServeServesBesideASilentClient(t *testing.T) {
	rec := startServer(t, loadKey(t), protoHandler)

	silent, err := net.Dial("tcp", rec.addr)
	if err != nil {
		t.Fatalf("connecting: %v", err)
	}
	defer silent.Close()

	if proto, _ := get(t, tlsTransport(func(p *http.Protocols) { p.SetHTTP2(true) }), "https://"+rec.addr); proto != "HTTP/2.0" {
		t.Errorf("TLS beside a silent client: served %q", proto)
	}

	if proto, _ := get(t, cleartextTransport(), "http://"+rec.addr); proto != "HTTP/2.0" {
		t.Errorf("cleartext beside a silent client: served %q", proto)
	}
}

// A server without a key serves cleartext only, and logs no pin.
func TestListenAndServeWithoutKeyServesCleartextOnly(t *testing.T) {
	rec := startServer(t, nil, protoHandler)
	if rec.pin != "" {
		t.Errorf("logged pin %q, want none", rec.pin)
	}

	if proto, _ := get(t, cleartextTransport(), "http://"+rec.addr); proto != "HTTP/2.0" {
		t.Errorf("cleartext: served %q", proto)
	}

	client := &http.Client{Transport: tlsTransport(func(p *http.Protocols) { p.SetHTTP2(true) }), Timeout: 5 * time.Second}
	if resp, err := client.Get("https://" + rec.addr); err == nil {
		resp.Body.Close()
		t.Error("a TLS request succeeded, want it refused")
	}
}

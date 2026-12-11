// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package rpc

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"connectrpc.com/connect"
	"github.com/BlindspotSoftware/dutctl/protobuf/gen/dutctl/relay/v1alpha1/relayv1alpha1connect"
	"github.com/BlindspotSoftware/dutctl/protobuf/gen/dutctl/v1/dutctlv1connect"
)

// ErrWrongKey is wrapped in the error of a connection to an agent that shows
// another key than its address pins, or than trust knows for it. Match it with
// errors.Is.
var ErrWrongKey = errors.New("wrong key")

// NewDeviceClient returns a DeviceService client for the agent (or server) at
// addr, an address DialAddr returned, speaking gRPC over HTTP/2. An address
// with http:// is dialed over cleartext (h2c), any other over TLS, where the
// agent's key must be the one addr pins. Without a pin, trust decides: once the
// agent proved it holds its key, trust gets the agent's host:port and the pin
// of the key, and an error it returns fails the connection as it is. Its error
// for a host it knows another key of wraps ErrWrongKey. A nil trust fails every
// connection without a pin.
//
// A connection over TLS to an agent that serves none fails with an error that
// matches http.ErrSchemeMismatch. Extra options, typically
// connect.WithInterceptors(NewVersionAdvisor(...)), are appended after the
// mandatory WithGRPC.
func NewDeviceClient(
	addr string,
	trust func(hostPort, pin string) error,
	opts ...connect.ClientOption,
) dutctlv1connect.DeviceServiceClient {
	httpClient, base := newHTTPClient(addr, trust)

	return dutctlv1connect.NewDeviceServiceClient(httpClient, base, clientOptions(opts)...)
}

// NewRelayClient returns a RelayService client for the server at addr, which it
// dials as NewDeviceClient does without trust: addr pins the server's key, or
// names http://.
func NewRelayClient(addr string, opts ...connect.ClientOption) relayv1alpha1connect.RelayServiceClient {
	httpClient, base := newHTTPClient(addr, nil)

	return relayv1alpha1connect.NewRelayServiceClient(httpClient, base, clientOptions(opts)...)
}

// baseURL returns the URL of the agent or server at hostPort. It builds the
// URL rather than prefixing hostPort, so the zone of an IPv6 address, as in
// [fe80::1%eth0]:2024, is escaped and the URL parses.
func baseURL(scheme, hostPort string) string {
	return (&url.URL{Scheme: scheme, Host: hostPort}).String()
}

func clientOptions(opts []connect.ClientOption) []connect.ClientOption {
	return append([]connect.ClientOption{connect.WithGRPC()}, opts...)
}

// dialTimeout bounds establishing a new connection, the TLS handshake
// included. It is stream-safe — it caps connection setup only, never the
// lifetime of a streaming RPC — and it is the one transport-level bound that
// matters to the one-shot dutctl CLI: a per-RPC context deadline (see
// cmds/dutctl) already bounds a unary dial, but the deadline-less streaming Run
// relies on this to fail fast on an unreachable agent.
const dialTimeout = 10 * time.Second

// idleConnTimeout reaps a pooled connection after it has been idle this long. It
// is pool hygiene, not a per-RPC bound: it never touches an active stream. Inert
// for the one-shot dutctl CLI (which exits long before it fires), it matters for
// the long-lived dutserver relay, whose cached per-agent upstreams would otherwise
// keep a dead keep-alive across an agent restart instead of re-dialing fresh.
const idleConnTimeout = 90 * time.Second

// newHTTPClient builds the HTTP client of one RPC client and returns it with
// the URL it dials addr at. The client speaks the one protocol addr names: a
// transport for both would reuse a cleartext connection to the host and port
// for a request over TLS. It is unexported: callers obtain a typed client via
// NewDeviceClient or NewRelayClient rather than the raw transport.
func newHTTPClient(addr string, trust func(hostPort, pin string) error) (*http.Client, string) {
	transport := &http.Transport{
		// Bound connection establishment only; safe for the streaming Run.
		DialContext: (&net.Dialer{Timeout: dialTimeout}).DialContext,
		// Reap idle pooled connections; never affects an active stream.
		IdleConnTimeout: idleConnTimeout,
	}
	transport.Protocols = new(http.Protocols)

	client := &http.Client{
		Transport: transport,
		// No http.Client.Timeout: it bounds the whole exchange including the
		// response body, which would abort the long-lived streaming Run. The same
		// reasoning rules out transport.ResponseHeaderTimeout here — this client is
		// shared with Run, whose server writes response headers lazily (on its
		// first Send), so a slow-to-first-output stream would be killed. The real
		// per-call bound is a context deadline on the unary RPCs (see cmds/dutctl),
		// which connect propagates to the agent as a grpc-timeout header.
		//
		// Follow no redirect: it could lead to another host, or to cleartext.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	rest, pin, pinned := strings.Cut(addr, "#")

	hostPort, cleartext := strings.CutPrefix(rest, cleartextScheme)
	if cleartext {
		// Use the HTTP/2 protocol without TLS (h2c).
		transport.Protocols.SetUnencryptedHTTP2(true)

		return client, baseURL("http", hostPort)
	}

	transport.Protocols.SetHTTP2(true)
	transport.DialTLSContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		return dialTLS(ctx, network, address, func(key string) error {
			switch {
			case pinned && key != pin:
				return fmt.Errorf("%w: %s shows the key %s, not %s that its address pins", ErrWrongKey, hostPort, key, pin)
			case pinned:
				return nil
			case trust == nil:
				return fmt.Errorf("%s shows the key %s, and its address pins none", hostPort, key)
			default:
				return trust(hostPort, key)
			}
		})
	}

	return client, baseURL("https", hostPort)
}

// dialTLS connects to address over TLS 1.3 with HTTP/2, and returns the
// connection once check accepts the pin of the agent's key. dialTimeout bounds
// the dial and the handshake together.
func dialTLS(ctx context.Context, network, address string, check func(pin string) error) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(ctx, dialTimeout)
	defer cancel()

	var dialer net.Dialer

	raw, err := dialer.DialContext(ctx, network, address)
	if err != nil {
		return nil, err
	}

	conn := tls.Client(raw, &tls.Config{
		MinVersion: tls.VersionTLS13,
		NextProtos: []string{"h2"},
		// The agent's certificate is self-signed, and only its key counts.
		InsecureSkipVerify: true, //nolint:gosec // check decides on the agent's key
	})

	err = conn.HandshakeContext(ctx)
	if err == nil {
		// The handshake proved the agent holds the key of its first
		// certificate; any other it sends proves nothing.
		err = check(pinOf(conn.ConnectionState().PeerCertificates[0].RawSubjectPublicKeyInfo))
	}

	if err != nil {
		_ = raw.Close()

		return nil, err
	}

	return conn, nil
}

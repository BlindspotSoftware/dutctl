// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package rpc

import (
	"bufio"
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/BlindspotSoftware/dutctl/internal/log"
)

// readHeaderTimeout bounds how long the server waits to read request headers.
const readHeaderTimeout = 10 * time.Second

// shutdownGracePeriod bounds how long a graceful shutdown waits for in-flight
// requests to drain before ListenAndServe returns. A long-lived streaming Run may
// outlast it; the caller's process exit then closes what remains.
const shutdownGracePeriod = 15 * time.Second

// ListenAndServe serves handler on addr over HTTP/2 cleartext with prior knowledge
// (h2c) and HTTP/1.1, applying the standard dutctl server settings. With a key, it
// serves TLS on the same port: a connection that opens with a TLS handshake gets
// TLS with key, with HTTP/2 or HTTP/1.1, and any other connection cleartext. It
// returns immediately if the address cannot be bound; otherwise it serves until ctx
// is cancelled (draining in-flight requests) or the server stops on its own, see
// serve. Callers build the handler (mux + connect handlers + interceptors) and pass
// it in, and classify the return via ctx.Err(): a cancelled ctx means a graceful
// stop, otherwise the server failed to serve.
//
// Once bound, it logs the address it listens on through the logger on ctx, and
// the pin of key: the bound address, so a port 0 in addr shows as the port the
// system picked, and a client may connect from the moment the line is written.
func ListenAndServe(ctx context.Context, addr string, key *Key, handler http.Handler) error {
	var lc net.ListenConfig

	listener, err := lc.Listen(ctx, "tcp", addr)
	if err != nil {
		return err
	}

	attrs := []any{"addr", listener.Addr().String()}

	if key != nil {
		attrs = append(attrs, "pin", key.Pin())
		listener = sniffingListener{Listener: listener, config: key.serverConfig()}
	}

	log.FromContext(ctx).Info("rpc service listening", attrs...)

	return serve(ctx, listener, handler)
}

// serve runs handler on the listener ln. It blocks until ctx is cancelled — then it stops
// accepting and drains in-flight requests (bounded by shutdownGracePeriod) before
// returning — or until the server stops on its own, in which case it returns that
// error. It is unexported: ListenAndServe is the entry point; serve is factored out
// so a test can drive a real in-flight request against a listener whose address it
// controls.
func serve(ctx context.Context, ln net.Listener, handler http.Handler) error {
	srv := newH2CServer(ln.Addr().String(), handler)

	errCh := make(chan error, 1)

	go func() { errCh <- srv.Serve(ln) }()

	select {
	case err := <-errCh:
		// The server stopped on its own.
		return err
	case <-ctx.Done():
		// The caller cancelled ctx: stop accepting and drain in-flight requests,
		// bounded by shutdownGracePeriod. The shutdown context is derived from ctx
		// with WithoutCancel, so it keeps ctx's values but not its (already-fired)
		// cancellation — inheriting the cancellation would make it done immediately
		// and skip the drain.
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownGracePeriod)
		defer cancel()

		err := srv.Shutdown(shutdownCtx)

		<-errCh // reap the http.ErrServerClosed the serve goroutine now sends

		return err
	}
}

// newH2CServer builds the h2c *http.Server. It is unexported: ListenAndServe is
// the only intended entry point and drives the server's graceful Shutdown itself.
func newH2CServer(addr string, handler http.Handler) *http.Server {
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		// Go 1.26 and 1.25.13 arm ReadHeaderTimeout as a socket read deadline
		// before the h2c preface check and only clear it when ReadTimeout is
		// set (golang/go#80876), so the deadline outlives the handoff and cuts
		// every stream on the connection. Clear it once the connection carries
		// a request: the timeout still bounds the header phase, streams run
		// unbounded.
		ConnState: func(c net.Conn, state http.ConnState) {
			if state == http.StateActive {
				_ = c.SetReadDeadline(time.Time{})
			}
		},
	}

	// Serve HTTP/2 without TLS (h2c), and HTTP/1.1 for the clients that speak it.
	srv.Protocols = new(http.Protocols)
	srv.Protocols.SetHTTP1(true)
	srv.Protocols.SetUnencryptedHTTP2(true)

	return srv
}

// tlsHandshake is the first byte a TLS client sends, the record type of its
// ClientHello. No HTTP/1 method and not the HTTP/2 preface start with it.
const tlsHandshake = 0x16

// sniffingListener serves TLS to a connection that opens with a TLS handshake,
// and cleartext to any other.
type sniffingListener struct {
	net.Listener

	config *tls.Config
}

// Accept returns the next connection without reading from it, so a client that
// connects and sends nothing does not hold up the others.
func (l sniffingListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}

	return &sniffingConn{Conn: conn, config: l.config}, nil
}

// sniffingConn decides on its first read or write whether it speaks TLS. It
// does so in the goroutine the server serves the connection in, under the
// server's ReadHeaderTimeout, so a client that sends nothing is closed as one
// without TLS is.
//
// The server takes every connection for cleartext and serves the decrypted
// stream of a TLS one, so a request's TLS field stays nil. Nothing reads it
// while callers are not authenticated.
type sniffingConn struct {
	net.Conn

	config *tls.Config
	once   sync.Once
	rw     io.ReadWriter // the TLS connection, or the cleartext one
	err    error         // why the first byte could not be read
}

func (c *sniffingConn) Read(data []byte) (int, error) {
	c.once.Do(c.sniff)

	if c.err != nil {
		return 0, c.err
	}

	return c.rw.Read(data)
}

func (c *sniffingConn) Write(data []byte) (int, error) {
	c.once.Do(c.sniff)

	if c.err != nil {
		return 0, c.err
	}

	return c.rw.Write(data)
}

// sniff reads the first byte and keeps it for the first read of rw.
func (c *sniffingConn) sniff() {
	buffered := bufio.NewReader(c.Conn)

	first, err := buffered.Peek(1)
	if err != nil {
		c.err = err

		return
	}

	conn := &bufferedConn{Conn: c.Conn, r: buffered}
	if first[0] != tlsHandshake {
		c.rw = conn

		return
	}

	c.rw = tls.Server(conn, c.config)
}

// bufferedConn reads Conn through r, which holds what was read ahead of it.
type bufferedConn struct {
	net.Conn

	r *bufio.Reader
}

func (c *bufferedConn) Read(data []byte) (int, error) {
	return c.r.Read(data)
}

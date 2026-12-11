// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package rpc_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"

	"github.com/BlindspotSoftware/dutctl/internal/rpc"
	pb "github.com/BlindspotSoftware/dutctl/protobuf/gen/dutctl/v1"
	"github.com/BlindspotSoftware/dutctl/protobuf/gen/dutctl/v1/dutctlv1connect"
)

// countingAgent is a DeviceService that counts the calls of List.
type countingAgent struct {
	dutctlv1connect.UnimplementedDeviceServiceHandler

	calls atomic.Int32
}

func (a *countingAgent) List(
	context.Context, *connect.Request[pb.ListRequest],
) (*connect.Response[pb.ListResponse], error) {
	a.calls.Add(1)

	return connect.NewResponse(&pb.ListResponse{}), nil
}

func (a *countingAgent) handler() http.Handler {
	mux := http.NewServeMux()
	path, handler := dutctlv1connect.NewDeviceServiceHandler(a)
	mux.Handle(path, handler)

	return mux
}

// list calls List with client.
func list(client dutctlv1connect.DeviceServiceClient) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := client.List(ctx, connect.NewRequest(&pb.ListRequest{}))

	return err
}

// trustAll trusts every key.
func trustAll(string, string) error { return nil }

// selfSigned returns a self-signed certificate for a new key.
func selfSigned(t *testing.T) tls.Certificate {
	t.Helper()

	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), NotAfter: time.Now().Add(time.Hour)}

	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatal(err)
	}

	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: priv}
}

// An address with a pin is dialed over TLS, and only an agent with that key
// gets the call.
func TestClientChecksThePin(t *testing.T) {
	key := loadKey(t)
	agent := &countingAgent{}
	rec := startServer(t, key, agent.handler())

	err := list(rpc.NewDeviceClient(rec.addr+"#"+loadKey(t).Pin(), trustAll))
	if !errors.Is(err, rpc.ErrWrongKey) || connect.CodeOf(err) != connect.CodeUnavailable {
		t.Errorf("with the pin of another key: %v, want ErrWrongKey and unavailable", err)
	}

	if n := agent.calls.Load(); n != 0 {
		t.Fatalf("the agent got %d calls from a client that pins another key", n)
	}

	// A pinned address never asks trust.
	untrusting := func(string, string) error {
		t.Error("trust was asked for a pinned address")

		return nil
	}

	err = list(rpc.NewDeviceClient(rec.addr+"#"+key.Pin(), untrusting))
	if err != nil || agent.calls.Load() != 1 {
		t.Errorf("with the pin of its key: %v, %d calls, want the call", err, agent.calls.Load())
	}
}

// An agent that sends another agent's certificate after its own is not that
// agent: the handshake proves it holds the key of its first certificate only.
func TestClientChecksOnlyTheLeaf(t *testing.T) {
	victim := loadKey(t)
	_, state := get(t, tlsTransport(func(p *http.Protocols) { p.SetHTTP2(true) }),
		"https://"+startServer(t, victim, protoHandler).addr)

	own := selfSigned(t)
	own.Certificate = append(own.Certificate, state.PeerCertificates[0].Raw)

	agent := &countingAgent{}
	srv := httptest.NewUnstartedServer(agent.handler())
	srv.EnableHTTP2 = true
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{own}, MinVersion: tls.VersionTLS13}
	srv.StartTLS()
	t.Cleanup(srv.Close)

	err := list(rpc.NewDeviceClient(srv.Listener.Addr().String()+"#"+victim.Pin(), nil))
	if !errors.Is(err, rpc.ErrWrongKey) || agent.calls.Load() != 0 {
		t.Errorf("an agent with the victim's certificate second: %v, %d calls, want ErrWrongKey", err, agent.calls.Load())
	}
}


// Without a pin, trust gets the agent's address and the pin of its key, and
// what it returns decides on the call; without trust, no call goes through.
func TestClientAsksTrustWithoutAPin(t *testing.T) {
	key := loadKey(t)
	agent := &countingAgent{}
	rec := startServer(t, key, agent.handler())

	var asked atomic.Value

	errRefused := errors.New("refused")
	refuse := func(hostPort, pin string) error {
		asked.Store(hostPort + "#" + pin)

		return errRefused
	}

	err := list(rpc.NewDeviceClient(rec.addr, refuse))
	if !errors.Is(err, errRefused) || agent.calls.Load() != 0 {
		t.Errorf("trust refused: %v, %d calls, want its error", err, agent.calls.Load())
	}

	if got := asked.Load(); got != rec.addr+"#"+key.Pin() {
		t.Errorf("trust was asked for %v, want %s", got, rec.addr+"#"+key.Pin())
	}

	err = list(rpc.NewDeviceClient(rec.addr, nil))
	if err == nil || agent.calls.Load() != 0 {
		t.Errorf("without trust: %v, %d calls, want an error", err, agent.calls.Load())
	}

	err = list(rpc.NewDeviceClient(rec.addr, trustAll))
	if err != nil || agent.calls.Load() != 1 {
		t.Errorf("trusted: %v, %d calls, want the call", err, agent.calls.Load())
	}
}

// A client without http:// speaks TLS to an agent that another client speaks
// cleartext to.
func TestClientKeepsTLSAndCleartextApart(t *testing.T) {
	agent := &countingAgent{}
	rec := startServer(t, loadKey(t), agent.handler())

	err := list(rpc.NewDeviceClient("http://"+rec.addr, nil))
	if err != nil {
		t.Fatalf("over cleartext: %v", err)
	}

	var checked atomic.Int32

	err = list(rpc.NewDeviceClient(rec.addr, func(string, string) error {
		checked.Add(1)

		return nil
	}))
	if err != nil || checked.Load() != 1 {
		t.Errorf("over TLS: %v, %d keys checked, want the call over TLS", err, checked.Load())
	}
}

// A client fails to speak TLS to an agent that serves none with
// http.ErrSchemeMismatch, and reaches it over http://.
func TestClientReportsAnAgentWithoutTLS(t *testing.T) {
	agent := &countingAgent{}
	rec := startServer(t, nil, agent.handler())

	err := list(rpc.NewDeviceClient(rec.addr, trustAll))
	if !errors.Is(err, http.ErrSchemeMismatch) || connect.CodeOf(err) != connect.CodeUnavailable {
		t.Errorf("over TLS: %v, want http.ErrSchemeMismatch and unavailable", err)
	}

	err = list(rpc.NewDeviceClient("http://"+rec.addr, nil))
	if err != nil || agent.calls.Load() != 1 {
		t.Errorf("over cleartext: %v, %d calls, want the call", err, agent.calls.Load())
	}
}

// An agent that shows a certificate but cannot prove it holds its key fails
// the handshake, before trust is asked about the key.
func TestClientAsksTrustOnlyAfterTheProof(t *testing.T) {
	cert := selfSigned(t)
	cert.PrivateKey = selfSigned(t).PrivateKey // signs for another key

	agent := &countingAgent{}
	srv := httptest.NewUnstartedServer(agent.handler())
	srv.EnableHTTP2 = true
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13}
	srv.StartTLS()
	t.Cleanup(srv.Close)

	var asked atomic.Int32

	err := list(rpc.NewDeviceClient(srv.Listener.Addr().String(), func(string, string) error {
		asked.Add(1)

		return nil
	}))
	if err == nil || asked.Load() != 0 || agent.calls.Load() != 0 {
		t.Errorf("an agent without the key: %v, trust asked %d times, %d calls, want neither", err, asked.Load(), agent.calls.Load())
	}
}

// A client follows no redirect: one could lead to another host, or to
// cleartext.
func TestClientFollowsNoRedirect(t *testing.T) {
	agent := &countingAgent{}
	target := startServer(t, loadKey(t), agent.handler())

	redirect := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://"+target.addr+r.URL.Path, http.StatusTemporaryRedirect)
	})
	rec := startServer(t, loadKey(t), redirect)

	if err := list(rpc.NewDeviceClient(rec.addr, trustAll)); err == nil || agent.calls.Load() != 0 {
		t.Errorf("a redirect to another agent: %v, %d calls, want an error and no call", err, agent.calls.Load())
	}
}

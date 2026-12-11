// Copyright 2025 Blindspot Software
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package rpc

import (
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strings"
)

// DefaultPort is the port of a dutagent or dutserver address that names none.
const DefaultPort = "2024"

// cleartextScheme starts the address of an agent that serves no TLS.
const cleartextScheme = "http://"

// DialAddr returns addr, the address of a dutagent or dutserver to connect to,
// as [http://]host:port[#pin], with DefaultPort if addr names no port. It fails
// if addr names no host, a scheme other than http://, or a malformed pin (see
// Key.Pin), and if it names both http:// and a pin: without TLS there is no key
// to check.
//
// NewDeviceClient and NewRelayClient dial an address with http:// over
// cleartext HTTP/2 and any other over TLS. A user-given address goes through
// DialAddr before them: they dial host:port as a URL, where a missing port
// would not fail but become 80 or 443, the HTTP defaults.
func DialAddr(addr string) (string, error) {
	rest, pin, pinned := strings.Cut(addr, "#")

	scheme, hostPort, err := cutScheme(rest)
	if err != nil {
		return "", err
	}

	switch {
	case pinned && scheme != "":
		return "", fmt.Errorf("%q names http:// and a pin, but without TLS there is no key to check", addr)
	case pinned && !validPin(pin):
		return "", fmt.Errorf("%q has no valid pin after its #: a pin is sha256: and 43 characters, as the agent logs it", addr)
	}

	host, port, err := splitAddr(hostPort)
	if err != nil {
		return "", fmt.Errorf("%q is not in the format [http://]address[:port][#pin]", addr)
	}

	if host == "" {
		return "", fmt.Errorf("%q has no host to connect to", addr)
	}

	hostPort = net.JoinHostPort(host, port)
	if !urlHost(hostPort) {
		return "", fmt.Errorf("%q is not in the format [http://]address[:port][#pin]", addr)
	}

	dial := scheme + hostPort
	if pinned {
		dial += "#" + pin
	}

	return dial, nil
}

// cutScheme returns the http:// of addr, in any case, as http://, or "" for an
// address without a scheme, and addr without it. It fails for any other
// scheme, https:// included: an address without a scheme is dialed over TLS.
func cutScheme(addr string) (string, string, error) {
	scheme, hostPort, found := strings.Cut(addr, "://")

	switch {
	case !found:
		return "", addr, nil
	case strings.EqualFold(scheme, "http"):
		return cleartextScheme, hostPort, nil
	case strings.EqualFold(scheme, "https"):
		return "", "", fmt.Errorf("%q: write the address without https://, an address without a scheme is dialed over TLS", addr)
	default:
		return "", "", fmt.Errorf("%q names a scheme other than http://", addr)
	}
}

// urlHost reports whether hostPort is the host of the URL the clients dial it
// at: no path, query or user info in it, and a port of digits.
func urlHost(hostPort string) bool {
	u, err := url.Parse(baseURL("https", hostPort))

	return err == nil && u.Host == hostPort
}

// ListenAddr returns addr, the address to listen on, as host:port, with
// DefaultPort if addr names no port; net.Listen would pick a random one. An
// empty host listens on all interfaces only where addr has its colon, as in
// ":2024"; an empty addr, or "[]", fails rather than doing so, and so does an
// address with a scheme or a pin, which only an address to dial has.
func ListenAddr(addr string) (string, error) {
	if strings.ContainsAny(addr, "/#") {
		return "", fmt.Errorf("%q is not in the format address[:port]", addr)
	}

	host, port, err := splitAddr(addr)
	if err != nil {
		return "", err
	}

	return net.JoinHostPort(host, port), nil
}

// splitAddr splits addr into its host and port, which is DefaultPort if addr
// names none. Without a port, an IPv6 address may come with or without its
// brackets.
func splitAddr(addr string) (string, string, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		// addr names no port, or it is malformed.
		host = addr
		if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
			host = host[1 : len(host)-1]
		}

		if !validHost(host) {
			return "", "", fmt.Errorf("%q is not in the format address[:port]", addr)
		}

		port = ""
	}

	if port == "" {
		port = DefaultPort
	}

	return host, port, nil
}

// validHost reports whether host, taken from an address without a port, is a
// host name or an IP address. Such an address must name a host, a colon in it
// can only be part of an IPv6 address, and a bracket is left over from a
// malformed address.
func validHost(host string) bool {
	if host == "" || strings.ContainsAny(host, "[]") {
		return false
	}

	if !strings.Contains(host, ":") {
		return true
	}

	_, err := netip.ParseAddr(host)

	return err == nil
}

// Package netguard keeps the server's outbound requests on the public
// internet. Plugins choose the hosts they reach, and a host's address can be
// changed to point inside the network at any time, so every connection is
// checked at the moment it is made, after the name has been looked up.
package netguard

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"
)

// blocked are every range that is not the public internet: private,
// shared (carrier-grade NAT), loopback, link-local, benchmarking,
// documentation, multicast and reserved space, and the IPv6 forms that
// carry an IPv4 address inside (NAT64, 6to4, Teredo).
var blocked = func() []netip.Prefix {
	var list []netip.Prefix
	for _, p := range []string{
		"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "169.254.0.0/16", "172.16.0.0/12",
		"192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24", "192.168.0.0/16", "198.18.0.0/15", "198.51.100.0/24",
		"203.0.113.0/24", "224.0.0.0/4", "240.0.0.0/4",
		"::/128", "::1/128", "64:ff9b::/96", "64:ff9b:1::/48", "100::/64", "2001::/23", "2001:db8::/32",
		"2002::/16", "3fff::/20", "5f00::/16", "fc00::/7", "fe80::/10", "ff00::/8",
	} {
		list = append(list, netip.MustParsePrefix(p))
	}
	return list
}()

// Public is true for an address on the public internet.
func Public(ip netip.Addr) bool {
	ip = ip.Unmap() // an IPv4 address written as IPv6 is checked as IPv4
	if !ip.IsValid() {
		return false
	}
	for _, p := range blocked {
		if p.Contains(ip) {
			return false
		}
	}
	return true
}

// ErrNotPublic is a connection refused for its address.
var ErrNotPublic = errors.New("only public internet addresses may be reached")

// Control refuses a connection to an address that is not public. It runs
// after the name is looked up, on the address actually dialled.
func Control(_, address string, _ syscall.RawConn) error {
	addrPort, err := netip.ParseAddrPort(address)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrNotPublic, address)
	}
	if !Public(addrPort.Addr()) {
		return fmt.Errorf("%w: %s is not one", ErrNotPublic, addrPort.Addr())
	}
	return nil
}

// Transport makes connections only to public addresses, with no proxy, so
// the check sees where each request really goes.
func Transport() *http.Transport {
	return &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 5 * time.Second, Control: Control}).DialContext,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
		MaxIdleConns:          10,
	}
}

// ErrTooLarge is a response body past its limit.
var ErrTooLarge = errors.New("the response is too large")

// Capped wraps a transport so that no response body is read past limit
// bytes: reading on fails with ErrTooLarge.
func Capped(next http.RoundTripper, limit int64) http.RoundTripper {
	return roundTripper(func(req *http.Request) (*http.Response, error) {
		resp, err := next.RoundTrip(req)
		if err != nil {
			return nil, err
		}
		if resp.ContentLength > limit {
			resp.Body.Close()
			return nil, fmt.Errorf("%w: %d bytes, past the %d allowed", ErrTooLarge, resp.ContentLength, limit)
		}
		resp.Body = &cappedBody{ReadCloser: resp.Body, left: limit}
		return resp, nil
	})
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

type cappedBody struct {
	io.ReadCloser
	left int64
}

func (b *cappedBody) Read(p []byte) (int, error) {
	if b.left <= 0 {
		// One byte more tells a body that ends exactly at the limit from one
		// that goes on.
		var probe [1]byte
		if n, _ := b.ReadCloser.Read(probe[:]); n > 0 {
			return 0, ErrTooLarge
		}
		return 0, io.EOF
	}
	if int64(len(p)) > b.left {
		p = p[:b.left]
	}
	n, err := b.ReadCloser.Read(p)
	b.left -= int64(n)
	return n, err
}

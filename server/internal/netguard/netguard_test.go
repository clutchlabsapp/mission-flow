package netguard

import (
	"errors"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"testing"
)

func TestOnlyPublicAddressesPass(t *testing.T) {
	for _, address := range []string{
		"0.0.0.0", "10.1.2.3", "100.64.0.1", "100.127.255.254", "127.0.0.1", "169.254.169.254", "172.16.5.5",
		"192.0.0.8", "192.0.2.1", "192.168.1.1", "198.18.0.1", "198.19.255.255", "198.51.100.7", "203.0.113.9",
		"224.0.0.1", "240.0.0.1", "255.255.255.255",
		"::", "::1", "::ffff:10.0.0.1", "::ffff:127.0.0.1", "64:ff9b::a00:1", "64:ff9b:1::1", "2001::1",
		"2001:db8::1", "2002:a00:1::", "fc00::1", "fd12::1", "fe80::1", "ff02::1",
	} {
		if Public(netip.MustParseAddr(address)) {
			t.Errorf("%s passed", address)
		}
	}
	for _, address := range []string{"93.184.216.34", "1.1.1.1", "100.128.0.1", "198.20.0.1", "2606:4700::1111", "::ffff:8.8.8.8"} {
		if !Public(netip.MustParseAddr(address)) {
			t.Errorf("%s was refused", address)
		}
	}
	if err := Control("tcp", "[::ffff:192.168.0.1]:443", nil); !errors.Is(err, ErrNotPublic) {
		t.Errorf("a mapped private address = %v", err)
	}
	if err := Control("tcp", "localhost:443", nil); !errors.Is(err, ErrNotPublic) {
		t.Errorf("a name that was not looked up = %v", err)
	}
}

func TestBodiesAreCapped(t *testing.T) {
	serve := func(body string, length int64) http.RoundTripper {
		return roundTripper(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), ContentLength: length}, nil
		})
	}
	req, _ := http.NewRequest("GET", "https://example.com/", nil)
	read := func(rt http.RoundTripper) (string, error) {
		resp, err := rt.RoundTrip(req)
		if err != nil {
			return "", err
		}
		data, err := io.ReadAll(resp.Body)
		return string(data), err
	}
	if got, err := read(Capped(serve("12345", -1), 5)); err != nil || got != "12345" {
		t.Errorf("at the limit = %q, %v", got, err)
	}
	if _, err := read(Capped(serve("123456", -1), 5)); !errors.Is(err, ErrTooLarge) {
		t.Errorf("past the limit = %v", err)
	}
	if _, err := read(Capped(serve("123456", 6), 5)); !errors.Is(err, ErrTooLarge) {
		t.Errorf("a declared length past the limit = %v", err)
	}
}

package common

import (
	"net"
	"testing"
	"time"
)

// TestResolveAddrHostCases covers the three shapes ResolveAddr distinguishes: a bare IP
// (bypasses the cache), a hostname (goes through it), and a missing port (rejected).
// None of these had direct coverage, which is why the cache path could change shape
// without a test noticing.
func TestResolveAddrHostCases(t *testing.T) {
	c := &Common{}
	c.DNSCacheTTL = time.Minute

	if _, err := c.ResolveAddr("tcp", "127.0.0.1"); err == nil {
		t.Fatal("address without a port must be rejected")
	}

	got, err := c.ResolveAddr("tcp", "127.0.0.1:9")
	if err != nil {
		t.Fatalf("bare ip: %v", err)
	}
	if addr, ok := got.(*net.TCPAddr); !ok || addr.Port != 9 {
		t.Fatalf("bare ip returned %#v", got)
	}

	got, err = c.ResolveAddr("udp", "localhost:9")
	if err != nil {
		t.Fatalf("hostname: %v", err)
	}
	if _, ok := got.(*net.UDPAddr); !ok {
		t.Fatalf("hostname udp returned %T", got)
	}

	// the hostname path must leave a cache entry; the bare-IP path must not
	if _, ok := c.DNSCacheEntries.Load("localhost:9"); !ok {
		t.Fatal("hostname resolution was not cached")
	}
	if _, ok := c.DNSCacheEntries.Load("127.0.0.1:9"); ok {
		t.Fatal("bare IP should bypass the cache")
	}
}

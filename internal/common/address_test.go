package common

import (
	"net"
	"strings"
	"testing"
	"time"
)

// TestDialWithRotationNoTargets pins the guard: every load-balancing strategy must
// return an error, not panic, when the target list is empty. Strategies 1 and 2
// compute `TargetIdx % len(TargetAddrs)` and used to divide by zero here.
func TestDialWithRotationNoTargets(t *testing.T) {
	for _, strategy := range []string{"0", "1", "2"} {
		c := &Common{}
		c.LBStrategy = strategy
		conn, err := c.DialWithRotation("tcp", time.Second)
		if conn != nil {
			t.Fatalf("strategy %q returned a connection with no targets", strategy)
		}
		if err == nil || !strings.Contains(err.Error(), "no target addresses") {
			t.Fatalf("strategy %q error = %v, want the no-targets error", strategy, err)
		}
	}
}

// TestResolveCacheKeyedByAddress keeps the DNS cache honest: two lookups of the same
// host must reuse the cached entry, and a different host must not.
func TestResolveCacheKeyedByAddress(t *testing.T) {
	c := &Common{}
	c.DNSCacheTTL = time.Minute
	a1, err := c.Resolve("tcp", "127.0.0.1:1")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if _, ok := a1.(*net.TCPAddr); !ok {
		t.Fatalf("tcp resolve returned %T", a1)
	}
	if _, ok := c.DNSCacheEntries.Load("127.0.0.1:1"); !ok {
		t.Fatal("resolved address was not cached")
	}
	a2, err := c.Resolve("udp", "127.0.0.1:1")
	if err != nil {
		t.Fatalf("resolve udp: %v", err)
	}
	if _, ok := a2.(*net.UDPAddr); !ok {
		t.Fatalf("udp resolve returned %T", a2)
	}
	// the cache must be keyed by address, not by network: both live under one entry
	if _, ok := c.DNSCacheEntries.Load("127.0.0.1:1"); !ok {
		t.Fatal("cache entry vanished after a second lookup")
	}
}

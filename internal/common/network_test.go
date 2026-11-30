package common

import "testing"

// TestUnsupportedNetworkIsRejected: any string other than "tcp" or "udp" used to resolve
// as UDP, so a typo silently produced the wrong address family.
func TestUnsupportedNetworkIsRejected(t *testing.T) {
	c := &Common{}
	if _, err := c.Resolve("sctp", "127.0.0.1:1"); err == nil {
		t.Fatal("Resolve accepted an unsupported network")
	}
	if _, err := c.ResolveAddr("sctp", "127.0.0.1:1"); err == nil {
		t.Fatal("ResolveAddr accepted an unsupported network")
	}
	if _, err := c.ResolveAddr("tcp", "127.0.0.1:1"); err != nil {
		t.Fatalf("tcp must still resolve: %v", err)
	}
}

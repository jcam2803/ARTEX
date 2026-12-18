package sandbox

import (
	"net/netip"
	"slices"
	"sync/atomic"
	"testing"
)

// loopbackTargetsForTest counts the tests that currently serve stand-in targets
// on loopback (AllowLoopbackTargetsForTest). While it is above zero,
// defaultNeverPrefixes leaves out the prefixes covering 127.0.0.1. It can only
// be raised under `go test`.
var loopbackTargetsForTest atomic.Int32

// AllowLoopbackTargetsForTest lets a test in another package (WebFetch, custom
// HTTP tools) reach a stand-in target served on 127.0.0.1 through an egress
// policy, until the test ends. Every other hard deny (link-local, cloud
// metadata, unspecified, management overlays, NAT64 forms) stays in force. It
// panics outside `go test`, so a production binary can never lift the deny.
func AllowLoopbackTargetsForTest(t interface {
	Helper()
	Cleanup(func())
}) {
	t.Helper()
	if !testing.Testing() {
		panic("sandbox.AllowLoopbackTargetsForTest called outside go test")
	}
	loopbackTargetsForTest.Add(1)
	t.Cleanup(func() { loopbackTargetsForTest.Add(-1) })
}

// withoutLoopbackForTest drops the prefixes covering 127.0.0.1 from never while
// a test has called AllowLoopbackTargetsForTest; otherwise it returns never.
func withoutLoopbackForTest(never []netip.Prefix) []netip.Prefix {
	if loopbackTargetsForTest.Load() <= 0 {
		return never
	}
	lo := netip.MustParseAddr("127.0.0.1")
	return slices.DeleteFunc(never, func(p netip.Prefix) bool { return p.Contains(lo) })
}

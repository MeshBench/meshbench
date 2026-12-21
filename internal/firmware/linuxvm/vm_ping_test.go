package linuxvm

import (
	"context"
	"testing"
	"time"
)

// Measures a control round trip through a real VM; skipped unless the parts
// are named, since it needs QEMU and an image.
func TestRoundTrip(t *testing.T) {
	if _, _, err := Parts(); err != nil {
		t.Skip(err)
	}
	vm, err := Shared(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = vm.cmd.Process.Kill() }()
	const n = 200
	t0 := time.Now()
	for range n {
		if _, err := vm.call(Request{Op: "ping"}, 5*time.Second); err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("%v a round trip", time.Since(t0)/n)
}

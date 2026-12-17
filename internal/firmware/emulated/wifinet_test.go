package emulated

import (
	"net/netip"
	"testing"
)

// The station network comes from the test range, never overlaps one of this
// computer's, and is drawn afresh rather than fixed.
func TestTheStationNetworkAvoidsThisComputers(t *testing.T) {
	mine := []netip.Prefix{netip.MustParsePrefix("198.18.0.0/16")}
	got, err := pickStationNet(mine, func(int) int { return 0 })
	if err != nil {
		t.Fatal(err)
	}
	if got != netip.MustParsePrefix("198.19.0.0/24") {
		t.Errorf("drew %s, which is on this computer's network or outside the test range", got)
	}
	a, _ := pickStationNet(nil, func(int) int { return 7 })
	b, _ := pickStationNet(nil, func(int) int { return 300 })
	if a == b || !wifiStationRange.Contains(a.Addr()) || !wifiStationRange.Contains(b.Addr()) {
		t.Errorf("two draws gave %s and %s", a, b)
	}
	if _, err := pickStationNet([]netip.Prefix{wifiStationRange}, func(int) int { return 0 }); err == nil {
		t.Error("drew a network from a range this computer is entirely on")
	}
}

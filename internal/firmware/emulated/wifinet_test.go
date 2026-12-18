package emulated

import (
	"net/netip"
	"testing"
)

// The station network comes from the test range, never overlaps one of this
// computer's, and is drawn afresh rather than fixed.
func TestTheStationNetworkAvoidsThisComputers(t *testing.T) {
	mine := []netip.Prefix{netip.MustParsePrefix("198.18.0.0/16")}
	got, err := pickStationNet(netip.Prefix{}, mine, func(int) int { return 0 })
	if err != nil {
		t.Fatal(err)
	}
	if got != netip.MustParsePrefix("198.19.0.0/24") {
		t.Errorf("drew %s, which is on this computer's network or outside the test range", got)
	}
	a, _ := pickStationNet(netip.Prefix{}, nil, func(int) int { return 7 })
	b, _ := pickStationNet(netip.Prefix{}, nil, func(int) int { return 300 })
	if a == b || !wifiStationRange.Contains(a.Addr()) || !wifiStationRange.Contains(b.Addr()) {
		t.Errorf("two draws gave %s and %s", a, b)
	}
	if _, err := pickStationNet(netip.Prefix{}, []netip.Prefix{wifiStationRange}, func(int) int { return 0 }); err == nil {
		t.Error("drew a network from a range this computer is entirely on")
	}
}

// A board keeps its network from one start to the next, so an address set in
// its settings still means the same; it is drawn again only when this
// computer has since joined an overlapping network, or what was kept is not
// one of the bench's.
func TestTheStationNetworkIsKeptBetweenStarts(t *testing.T) {
	dir := t.TempDir()
	first, err := stationNet(dir)
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := stationNet(dir); again != first {
		t.Errorf("drew %s, then %s: a restart moved the board's network", first, again)
	}
	kept := netip.MustParsePrefix("198.18.9.0/24")
	draw := func(int) int { return 0 }
	if got, _ := pickStationNet(kept, nil, draw); got != kept {
		t.Errorf("kept %s, used %s", kept, got)
	}
	if got, _ := pickStationNet(kept, []netip.Prefix{kept}, draw); got == kept {
		t.Error("kept a network this computer is now on")
	}
	if got, _ := pickStationNet(netip.MustParsePrefix("10.0.0.0/24"), nil, draw); !wifiStationRange.Contains(got.Addr()) {
		t.Errorf("used %s, which is not the bench's", got)
	}
}

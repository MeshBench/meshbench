package emulated

import (
	"fmt"
	"math/rand/v2"
	"net"
	"net/netip"
)

// The two networks a board's Wi-Fi is on, each inside its own emulator and
// joined to nothing else, so a second board has its own pair.
//
// Its own access point's is the one MeshCore's firmware chooses, as on the
// bench: the board answers only on it, and nothing on it goes out.
//
// The one it joins as a station is a /24 drawn at random from 198.18.0.0/15,
// which RFC 2544 sets aside for testing network equipment, so no home or
// office network is numbered from it and an address the board is told to
// reach - a broker on this computer's network, say - is never hidden behind
// one of the bench's own.
const (
	wifiAPNet   = "192.168.4.0/24"
	wifiAPHost  = "192.168.4.2" // the bench, joined to the board's access point
	wifiBoardAP = "192.168.4.1" // the board, running its access point
)

var wifiStationRange = netip.MustParsePrefix("198.18.0.0/15")

// stationNet draws the station network, skipping any /24 a network of this
// computer's own overlaps: one numbered from the test range is rare, and two
// overlapping is the one case that would hide an address.
func stationNet() (netip.Prefix, error) {
	var mine []netip.Prefix
	if addrs, err := net.InterfaceAddrs(); err == nil {
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok {
				if p, err := netip.ParsePrefix(n.String()); err == nil {
					mine = append(mine, p.Masked())
				}
			}
		}
	}
	return pickStationNet(mine, rand.IntN)
}

func pickStationNet(mine []netip.Prefix, intn func(int) int) (netip.Prefix, error) {
	const subnets = 512 // the /24s in a /15
	start := intn(subnets)
	for i := 0; i < subnets; i++ {
		n := (start + i) % subnets
		p := netip.PrefixFrom(netip.AddrFrom4([4]byte{198, 18 + byte(n/256), byte(n % 256), 0}), 24)
		if !overlapsAny(p, mine) {
			return p, nil
		}
	}
	return netip.Prefix{}, fmt.Errorf("emulated: every network in %s is one this computer is on", wifiStationRange)
}

func overlapsAny(p netip.Prefix, mine []netip.Prefix) bool {
	for _, m := range mine {
		if m.Overlaps(p) {
			return true
		}
	}
	return false
}

// host is the address of the n'th host on a /24.
func host(p netip.Prefix, n byte) string {
	a := p.Addr().As4()
	a[3] = n
	return netip.AddrFrom4(a).String()
}

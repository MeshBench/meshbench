package scenario

import (
	"fmt"
	"math"
	"strings"
)

// PinnedLink replaces the model's path loss between two named nodes with a
// figure somebody measured.
//
// The terrain model prices a path from the ground and the antennas. A real
// path also pays for clutter, a mast's own shadow, a feeder that has taken
// water - things no DEM holds and that a flat excess loss smears across every
// link at once. When a repeater reports the SNR it heard its neighbour at,
// that one link is known, and a study about that link should run on it rather
// than on a guess the measurement has already overruled.
//
// LossDB is the whole path loss between the two antenna ports' radiated power
// and received power, both directions: the engine still adds each end's own
// transmit power and antenna gain, so asymmetric power stays asymmetric. It
// replaces the excess loss on this pair too, because a measurement already
// contains everything the excess term stands in for.
type PinnedLink struct {
	A      string  `json:"a"`
	B      string  `json:"b"`
	LossDB float64 `json:"loss_db"`
	// Note says where the figure came from - "status last_snr, 20 samples,
	// 2026-12-09" - because a number in a fixture with no provenance is the
	// silent fudge factor the excess loss exists to prevent.
	Note string `json:"note,omitempty"`
}

// CheckPinnedLinks refuses pins a network cannot honour: a node it does not
// have, a node pinned to itself, a loss that is not a loss, or one pair pinned
// twice with nothing to say which figure wins.
func CheckPinnedLinks(nodes []Node, pins []PinnedLink) error {
	have := make(map[string]bool, len(nodes))
	for _, n := range nodes {
		have[n.Name] = true
	}
	seen := map[[2]string]bool{}
	for _, p := range pins {
		for _, name := range []string{p.A, p.B} {
			if !have[name] {
				return fmt.Errorf("a pinned link names %q, which is not a node in this network", name)
			}
		}
		if p.A == p.B {
			return fmt.Errorf("a pinned link joins %q to itself", p.A)
		}
		if math.IsNaN(p.LossDB) || math.IsInf(p.LossDB, 0) || p.LossDB <= 0 {
			return fmt.Errorf("the link %s - %s is pinned at %v dB, which is not a path loss", p.A, p.B, p.LossDB)
		}
		k := PairKey(p.A, p.B)
		if seen[k] {
			return fmt.Errorf("the link %s - %s is pinned twice", p.A, p.B)
		}
		seen[k] = true
	}
	return nil
}

// PairKey is a pair of names in an order that does not depend on which end
// was written first.
func PairKey(a, b string) [2]string {
	if strings.Compare(a, b) > 0 {
		a, b = b, a
	}
	return [2]string{a, b}
}

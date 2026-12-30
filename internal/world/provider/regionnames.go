package provider

import (
	"strings"

	"github.com/MeshBench/meshbench/internal/mesh/packet"
)

// SplitRegionNames reads the region names somebody typed, with commas or
// spaces between them. A name with no # is given one, as the firmware does.
func SplitRegionNames(typed string) []string {
	var out []string
	for _, n := range strings.FieldsFunc(typed, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\t' }) {
		if !strings.HasPrefix(n, "#") && !strings.HasPrefix(n, "$") {
			n = "#" + n
		}
		if !containsString(out, n) {
			out = append(out, n)
		}
	}
	return out
}

// UnnamedRegions counts the messages that carry a region none of the names
// known to m explains. Copies of one message heard in several places are one.
func UnnamedRegions(packets []PacketRecord, m RegionMatcher) int {
	seen := map[string]bool{}
	n := 0
	for _, p := range packets {
		d := packet.Dissect(p.Raw)
		if d.Truncated || !d.HasTransport || (p.PacketID != "" && seen[p.PacketID]) {
			continue
		}
		seen[p.PacketID] = true
		if m == nil || len(m.Match(p.Raw, d.TransportCodes)) == 0 {
			n++
		}
	}
	return n
}

package main

import (
	"math"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// A receiver that heard nothing has an RSSI of minus infinity, and the packet
// carrying it used to vanish from the view instead of being shown.
func TestAPacketWithAnInfiniteReadingStillReachesTheView(t *testing.T) {
	pk := &state.Packet{Origin: "A", Heard: 1,
		Ledger: []state.PacketReception{{Node: "B", RSSIdBm: math.Inf(-1), SNRdB: -20}}}
	var out map[string]any
	recode(pk, &out)
	if out == nil || out["Origin"] != "A" {
		t.Fatalf("packet lost: %v", out)
	}
	rx := out["Ledger"].([]any)[0].(map[string]any)
	if rx["RSSIdBm"] != nil || rx["SNRdB"] != -20.0 {
		t.Fatalf("reception wrong: %v", rx)
	}
}

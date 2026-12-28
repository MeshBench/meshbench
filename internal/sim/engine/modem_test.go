package engine

import (
	"math"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

func twoOnDefault(t *testing.T) *Engine {
	t.Helper()
	e := New(flatEarth{}, Config{StepMs: 10, Seed: 1, FreqMHz: 869.618, SF: 8, BandwidthHz: 62_500, CodingRate: 4})
	for _, name := range []string{"a", "b"} {
		e.Add(scenario.Node{Name: name, Kind: scenario.SimpleRepeater, TxPowerDBm: 22,
			Radio: scenario.DefaultRadio()}, nil)
	}
	return e
}

func chip(freqHz, bw uint32, sf, cr uint8, preamble uint16) firmware.RadioStats {
	return firmware.RadioStats{Configured: true, TxPowerDBm: 22, FreqHz: freqHz,
		BandwidthHz: bw, SF: sf, CR: cr, PreambleSyms: preamble}
}

// A frame lasts as long as the chip's own modulation makes it, whatever the
// network says. The figures are issue 830's: 130 bytes held the air for
// 1262 ms on a node set to 500 kHz SF7 4/5, where it lasts 59 ms.
func TestAirtimeFollowsTheChip(t *testing.T) {
	e := twoOnDefault(t)
	if got := e.phyAt(e.nodes[0]).airtimeMs(130); got != 1262 {
		t.Fatalf("on the network's settings: %v ms, want 1262", got)
	}
	e.ApplyRadioState(0, chip(869_617_980, 500_000, 7, 5, 32))
	if got := e.phyAt(e.nodes[0]).airtimeMs(130); math.Abs(got-59) > 1 {
		t.Fatalf("at 500 kHz SF7 4/5: %v ms, want 59", got)
	}
	// Meshtastic's 16-symbol preamble, not MeshCore's 32.
	e.ApplyRadioState(0, chip(869_617_980, 62_500, 7, 6, 16))
	if got := e.phyAt(e.nodes[0]).airtimeMs(130); math.Abs(got-525) > 1 {
		t.Fatalf("SF7 4/6 with 16 symbols: %v ms, want 525", got)
	}
}

func TestChannelFollowsTheChip(t *testing.T) {
	e := twoOnDefault(t)
	same := func() bool { return e.phyAt(e.nodes[0]).sameChannel(e.phyAt(e.nodes[1])) }
	e.ApplyRadioState(0, chip(869_617_980, 62_500, 7, 8, 32))
	if same() {
		t.Fatal("SF7 and SF8 heard each other")
	}
	e.ApplyRadioState(1, chip(869_617_980, 62_500, 7, 5, 32))
	if !same() {
		t.Fatal("two radios on SF7 did not hear each other")
	}
	if sf := e.nodes[0].specRef().Radio.SpreadFactor; sf != 8 {
		t.Fatalf("the network's own setting became SF%d", sf)
	}
}

// Rounding in the chip is not a retune: 20.8 kHz is 20.833 on the part.
func TestAChipsRoundingKeepsTheNetworksFigures(t *testing.T) {
	plan := phy{freqMHz: 869.618, bandwidthHz: 20_800, sf: 8, codingRate: 4}
	got, ok := reportedModem(plan, chip(869_617_980, 20_833, 8, 8, 32))
	plan.preamble = 32
	if !ok || got != plan {
		t.Fatalf("got %+v, want %+v", got, plan)
	}
}

func TestAnUnsetChipLeavesTheNetworksSettings(t *testing.T) {
	e := twoOnDefault(t)
	want := e.phyAt(e.nodes[0])
	e.ApplyRadioState(0, firmware.RadioStats{Configured: true, TxPowerDBm: 22})
	e.ApplyRadioState(0, firmware.RadioStats{SF: 7, BandwidthHz: 62_500, FreqHz: 869_618_000})
	if got := e.phyAt(e.nodes[0]); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestChipRadioIsWhatTheChipReported(t *testing.T) {
	e := twoOnDefault(t)
	if _, ok := e.ChipRadio(e.nodes[0]); ok {
		t.Fatal("a chip that has not reported answered")
	}
	e.ApplyRadioState(0, chip(869_617_980, 250_000, 10, 5, 16))
	got, ok := e.ChipRadio(e.nodes[0])
	want := scenario.RadioConfig{CentreHz: 869.618e6, BandwidthHz: 250_000, SpreadFactor: 10, CodingRate: 1}
	if !ok || got != want {
		t.Fatalf("got %+v %v, want %+v", got, ok, want)
	}
}

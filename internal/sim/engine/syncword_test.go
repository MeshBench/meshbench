package engine

import (
	"context"
	"testing"

	"github.com/MeshBench/meshbench/internal/rf/dsp"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

const meshtasticSync = 0x24b4 // 0x2B, as the two registers hold it

// threeOnOneChannel is a sender, a receiver and a second sender beside them.
func threeOnOneChannel(mode RFMode) *Engine {
	e := New(flatEarth{}, Config{StepMs: 10, Seed: 7, FreqMHz: 869.618, SF: 8,
		BandwidthHz: 62_500, CodingRate: 4, RFMode: mode})
	for i, name := range []string{"a", "b", "c"} {
		e.Add(scenario.Node{Name: name, Kind: scenario.SimpleRepeater, TxPowerDBm: 22,
			HeightAGLm: 10,
			Position:   scenario.LatLon{Lat: 56.7, Lon: -3.9 + 0.02*float64(i)}, Radio: scenario.DefaultRadio()}, nil)
	}
	return e
}

func setNetwork(e *Engine, i int, sync, preamble uint16, invert bool) {
	st := chip(869_618_000, 62_500, 8, 8, preamble)
	st.SyncWord, st.InvertIQ = sync, invert
	e.ApplyRadioState(i, st)
}

// outcome is what b recorded of a frame a sent, or "nothing".
func outcome(t *testing.T, e *Engine, from string) string {
	t.Helper()
	for _, ev := range e.Events() {
		if ev.From == from && ev.To == "b" {
			return ev.Kind
		}
	}
	return "nothing"
}

func sendAndRun(t *testing.T, e *Engine, from int, ms uint32) {
	t.Helper()
	frame := make([]byte, 40)
	for i := range frame {
		frame[i] = byte(37 + i*11 + from)
	}
	e.InjectFrame(from, frame)
	if err := e.Run(context.Background(), ms); err != nil {
		t.Fatal(err)
	}
}

func bothModes(t *testing.T, f func(*testing.T, RFMode)) {
	for _, m := range []RFMode{RFCalculated, RFWaveform} {
		t.Run(string(m), func(t *testing.T) { f(t, m) })
	}
}

// A frame is taken by its own network and by nobody else's.
func TestASyncWordKeepsNetworksApart(t *testing.T) {
	bothModes(t, func(t *testing.T, m RFMode) {
		for _, c := range []struct {
			name         string
			aSync, bSync uint16
			want         string
		}{
			{"neither says", 0, 0, "rx"},
			{"the private word, said and not", dsp.PrivateSyncWord, 0, "rx"},
			{"both on another word", meshtasticSync, meshtasticSync, "rx"},
			{"different words", dsp.PrivateSyncWord, meshtasticSync, "nothing"},
			{"different, the other way", meshtasticSync, dsp.PrivateSyncWord, "nothing"},
			{"the nibbles that are not sent differ", 0x1424, 0x1525, "rx"},
		} {
			e := threeOnOneChannel(m)
			setNetwork(e, 0, c.aSync, 32, false)
			setNetwork(e, 1, c.bSync, 32, false)
			sendAndRun(t, e, 0, 2000)
			if got := outcome(t, e, "a"); got != c.want {
				t.Errorf("%s: %s, want %s", c.name, got, c.want)
			}
		}
	})
}

// Another network's frame still fills the channel, and a frame it lands on is
// still lost.
func TestAnotherNetworkIsStillOnTheAir(t *testing.T) {
	bothModes(t, func(t *testing.T, m RFMode) {
		e := threeOnOneChannel(m)
		setNetwork(e, 2, meshtasticSync, 32, false)
		e.InjectFrame(2, make([]byte, 40))
		sendAndRun(t, e, 0, 2000)
		if got := outcome(t, e, "a"); got != "miss" {
			t.Errorf("a frame under another network's at equal power: %s, want miss", got)
		}
	})
}

// A receiver lets go of another network's frame at its sync word, so a stronger
// frame of its own that starts later is received.
func TestAnotherNetworkDoesNotHoldTheReceiver(t *testing.T) {
	bothModes(t, func(t *testing.T, m RFMode) {
		for _, c := range []struct {
			sync uint16
			want string
		}{{dsp.PrivateSyncWord, "miss"}, {meshtasticSync, "rx"}} {
			e := threeOnOneChannel(m)
			weak := e.nodes[2]
			weak.changeSpec(func(s *scenario.Node) { s.TxPowerDBm = 2 })
			st := chip(869_618_000, 62_500, 8, 8, 32)
			st.SyncWord, st.TxPowerDBm = c.sync, 2
			e.ApplyRadioState(2, st)
			e.InjectFrame(2, make([]byte, 200))
			if err := e.Run(context.Background(), 400); err != nil {
				t.Fatal(err)
			}
			sendAndRun(t, e, 0, 4000)
			if m == RFWaveform && c.sync == dsp.PrivateSyncWord {
				continue // the front end can win this one; the model of the lock is the other mode's
			}
			if got := outcome(t, e, "a"); got != c.want {
				t.Errorf("sync word %#x: %s, want %s", c.sync, got, c.want)
			}
		}
	})
}

// Radios set to different preambles hear each other: a receiver whose wait runs
// out looks again. Far shorter than the sender's is left out, because then it
// can be looking again just as the sync word arrives.
func TestAReceiversPreambleMayDiffer(t *testing.T) {
	bothModes(t, func(t *testing.T, m RFMode) {
		for _, c := range [][2]uint16{{32, 16}, {16, 32}, {8, 32}} {
			e := threeOnOneChannel(m)
			setNetwork(e, 0, 0, c[0], false)
			setNetwork(e, 1, 0, c[1], false)
			sendAndRun(t, e, 0, 2000)
			if got := outcome(t, e, "a"); got != "rx" {
				t.Errorf("sent with %d symbols to a radio set to %d: %s", c[0], c[1], got)
			}
		}
	})
}

func TestInvertedIQ(t *testing.T) {
	bothModes(t, func(t *testing.T, m RFMode) {
		for _, c := range []struct {
			a, b bool
			want string
		}{{true, false, "nothing"}, {false, true, "nothing"}, {true, true, "rx"}} {
			e := threeOnOneChannel(m)
			setNetwork(e, 0, 0, 32, c.a)
			setNetwork(e, 1, 0, 32, c.b)
			sendAndRun(t, e, 0, 2000)
			if got := outcome(t, e, "a"); got != c.want {
				t.Errorf("sender inverted %v, receiver %v: %s, want %s", c.a, c.b, got, c.want)
			}
		}
	})
}

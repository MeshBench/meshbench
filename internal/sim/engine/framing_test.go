package engine

import (
	"bytes"
	"math"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
)

func setFraming(e *Engine, i int, cr uint8, f firmware.Framing) {
	st := chip(869_618_000, 62_500, 8, cr, 32)
	f.Reported = true
	st.Framing = f
	e.ApplyRadioState(i, st)
}

// The figures are Semtech's formula, worked by hand for SF8 at 62.5 kHz, where
// a symbol is 4.096 ms, with 40 bytes at coding rate 4/8.
func TestAirtimeFollowsTheFraming(t *testing.T) {
	const symbolMs = 4.096
	for _, c := range []struct {
		name   string
		f      firmware.Framing
		blocks float64
	}{
		{"as RadioLib leaves it", firmware.Framing{}, 11},          // (320+16-32+8+20)/32
		{"no header", firmware.Framing{Implicit: true}, 10},        // (320+16-32+8)/32
		{"no CRC", firmware.Framing{NoCRC: true}, 10},              // (320-32+8+20)/32
		{"low data rate", firmware.Framing{LowDataRate: true}, 14}, // 332/24
	} {
		e := threeOnOneChannel(RFCalculated)
		setFraming(e, 0, 8, c.f)
		want := (32 + 4.25 + 8 + 8*c.blocks) * symbolMs
		if got := e.phyAt(e.nodes[0]).airtimeMs(40); math.Abs(got-want) > 1 {
			t.Errorf("%s: %v ms, want %.1f", c.name, got, want)
		}
	}
}

// Two radios read each other when they frame alike, in both modes, and a
// mismatch loses the frame however strong it is.
func TestFramingMustMatch(t *testing.T) {
	implicit, noCRC := firmware.Framing{Implicit: true}, firmware.Framing{NoCRC: true}
	slow := firmware.Framing{LowDataRate: true}
	bothModes(t, func(t *testing.T, m RFMode) {
		for _, c := range []struct {
			name     string
			a, b     firmware.Framing
			aCR, bCR uint8
			want     string
		}{
			{"alike", firmware.Framing{}, firmware.Framing{}, 8, 8, "rx"},
			{"neither has a header", implicit, implicit, 8, 8, "rx"},
			{"both at the low data rate", slow, slow, 8, 8, "rx"},
			{"the header says there is no CRC", noCRC, firmware.Framing{}, 8, 8, "rx"},
			{"the header says the coding rate", firmware.Framing{}, firmware.Framing{}, 5, 8, "rx"},
			{"a header expected", implicit, firmware.Framing{}, 8, 8, "miss"},
			{"no header expected", firmware.Framing{}, implicit, 8, 8, "miss"},
			{"low data rate at the sender", slow, firmware.Framing{}, 8, 8, "miss"},
			{"low data rate at the receiver", firmware.Framing{}, slow, 8, 8, "miss"},
			{"no header, another coding rate", implicit, implicit, 5, 8, "miss"},
			{"no header, a CRC at one end", firmware.Framing{Implicit: true, NoCRC: true}, implicit, 8, 8, "miss"},
		} {
			e := threeOnOneChannel(m)
			setFraming(e, 0, c.aCR, c.a)
			setFraming(e, 1, c.bCR, c.b)
			sendAndRun(t, e, 0, 3000)
			if got := outcome(t, e, "a"); got != c.want {
				t.Errorf("%s: %s, want %s", c.name, got, c.want)
			}
		}
	})
}

// A chip that checks no CRC calls a damaged frame good, so it must be given
// damaged bytes, and a chip with no header to read has no header error.
func TestWhatAFailureLooksLikeWithoutACRC(t *testing.T) {
	plain, bare := phy{}, phy{framing: framing{implicit: true, noCRC: true}}
	if got := plain.failureOf(true); got != firmware.FailedCRC {
		t.Errorf("with a CRC: %v", got)
	}
	if got := bare.failureOf(false); got != firmware.FailedNoCRC {
		t.Errorf("no header and no CRC: %v", got)
	}
	tr := transmission{packetID: 9, frame: bytes.Repeat([]byte{7}, 40)}
	if got := asReceived(tr, firmware.FailedNoCRC); bytes.Equal(got, tr.frame) {
		t.Error("a frame that failed with no CRC arrived as it was sent")
	}
	if got := asReceived(tr, firmware.FailedCRC); !bytes.Equal(got, tr.frame) {
		t.Error("the frame behind a CRC error changed")
	}
}

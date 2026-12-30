package engine

import (
	"fmt"

	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/rf/dsp"
	"github.com/MeshBench/meshbench/internal/rf/lora"
	"github.com/MeshBench/meshbench/internal/sim/capture"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// framing is where a radio lays out its frames differently from what RadioLib
// does by itself: a header, a CRC, and low data rate optimisation once a symbol
// lasts 16 ms. The zero value is a radio that leaves all three alone.
type framing struct {
	implicit bool // sends no header, and expects none
	noCRC    bool
	// oddRate is low data rate optimisation set against the 16 ms rule.
	oddRate bool
}

func reportedFraming(f firmware.Framing, sf int, bandwidthHz float64) framing {
	if !f.Reported {
		return framing{}
	}
	return framing{implicit: f.Implicit, noCRC: f.NoCRC,
		oddRate: f.LowDataRate != dsp.LowDataRate(sf, bandwidthHz)}
}

func (a phy) lowDataRate() bool {
	return dsp.LowDataRate(a.sf, a.bandwidthHz) != a.framing.oddRate
}

// loraParams is how this radio codes a frame, and how it reads one it expects
// to be n bytes long. A header, where there is one, overrides its length,
// coding rate and CRC.
func (a phy) loraParams(n int) lora.Params {
	return lora.Params{SF: a.sf, CR: a.codingRate, LDRO: a.lowDataRate(),
		CRC: !a.framing.noCRC, Implicit: a.framing.implicit, Length: n}
}

// misread is why a receiver locks onto a sender's frames and cannot read them,
// and what its chip then raises. It is empty when their settings agree.
func (e *Engine) misread(dst *Node, tx phy) (string, firmware.FrameFailure) {
	if dst.specRef().Kind == scenario.SDRObserver {
		return "", 0
	}
	rx := e.phyAt(dst)
	switch {
	case tx.framing.implicit && !rx.framing.implicit:
		return "it was sent without a header, and this radio expects one", firmware.FailedHeader
	case rx.framing.implicit && !tx.framing.implicit:
		return "it was sent with a header, and this radio expects none", rx.payloadFailure()
	case tx.lowDataRate() != rx.lowDataRate():
		return "low data rate optimisation is on at one end only", tx.payloadFailure()
	case tx.framing.implicit && tx.codingRate != rx.codingRate:
		return fmt.Sprintf("it was sent without a header at coding rate 4/%d, and this radio expects 4/%d",
			tx.codingRate+4, rx.codingRate+4), rx.payloadFailure()
	case tx.framing.implicit && tx.framing.noCRC != rx.framing.noCRC:
		return "it was sent without a header, and only one end uses a CRC", rx.payloadFailure()
	}
	return "", 0
}

// missMisread records a frame that arrived well enough and could not be read,
// and tells the chip.
func (e *Engine) missMisread(t transmission, src, dst *Node, rec capture.Reception,
	why string, how firmware.FrameFailure) error {
	e.record(Event{AtMs: t.endMs, Kind: "miss", From: src.specRef().Name, To: dst.specRef().Name,
		PacketID: t.packetID, MessageID: t.payload, Outcome: rec.Outcome,
		SNRdB: rec.SNRdB, Frame: t.frame, Class: ClassUnclassified, Detail: why})
	if dst.Firmware == nil {
		return nil
	}
	if err := dst.Firmware.Bridge.DeliverFailed(asReceived(t, how), how); err != nil {
		return fmt.Errorf("engine: deliver failed frame to %s: %w", dst.specRef().Name, err)
	}
	return nil
}

// payloadFailure is what a chip raises for a payload it could not read: nothing
// but RxDone when there is no CRC to say so.
func (a phy) payloadFailure() firmware.FrameFailure {
	if a.framing.noCRC {
		return firmware.FailedNoCRC
	}
	return firmware.FailedCRC
}

// asReceived is what a failed frame leaves in the chip's buffer. A radio with no
// CRC takes the bytes as good, so it must not be handed the ones that were sent.
func asReceived(t transmission, why firmware.FrameFailure) []byte {
	if why != firmware.FailedNoCRC {
		return t.frame
	}
	out := make([]byte, len(t.frame))
	x := t.packetID*0x9E3779B97F4A7C15 | 1
	for i, b := range t.frame {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		out[i] = b
		if i >= len(out)/2 {
			out[i] ^= byte(x) | 1
		}
	}
	return out
}

// What both RF modes record the same way once a reception is decided.
package engine

import (
	"github.com/MeshBench/meshbench/internal/sim/capture"
)

// recordDeaf is the half-duplex outcome, identical in both modes: something
// measurable arrived and this node's own transmitter was keyed.
func (e *Engine) recordDeaf(t transmission, src, dst *Node,
	rec capture.Reception, txPHY phy) {
	e.record(Event{AtMs: t.endMs, Kind: "miss", From: src.specRef().Name, To: dst.specRef().Name,
		PacketID: t.packetID, MessageID: t.payload, Outcome: rec.Outcome,
		SNRdB: rec.SNRdB, Frame: t.frame, Class: ClassHalfDuplex,
		Detail: "its own transmitter was keyed; LoRa is half duplex"})
	e.Ledger.Record(rec)
	e.captureWrite(t, src, dst, txPHY, rec)
}

// captureWrite mirrors the calculated path's pcap tap for one reception.
func (e *Engine) captureWrite(t transmission, src, dst *Node, txPHY phy, rec capture.Reception) {
	e.mu.Lock()
	c := e.capture
	e.mu.Unlock()
	if c != nil && rec.Offered {
		c.write(t.endMs, src.specRef().Name, dst.specRef().Name, txPHY,
			rec.RSSIdBm, rec.SNRdB, rec.Outcome, rec.CRCOK, t.frame)
	}
}

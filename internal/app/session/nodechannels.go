package session

import (
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/sim/engine"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// receptionChannels is what reached a node and what did not, by cause: the
// engine's own classification of every frame that crossed its antenna.
func (s *Sim) receptionChannels(w *state.World, n scenario.Node) []Reading {
	e := s.liveEngine()
	if e == nil {
		return nil
	}
	c, snr, heard := e.NodeEventCounts(n.Name)
	thing := n.Name + " reception"
	r := func(key, label, note string, cl engine.Class) Reading {
		return Reading{ID: n.Name + "|" + key, Thing: thing, Label: label, Unit: "packets", Note: note, Value: float64(c[cl]), Has: true}
	}
	missed := c[engine.ClassHalfDuplex] + c[engine.ClassInterference] + c[engine.ClassCollision] +
		c[engine.ClassReceiverBusy] + c[engine.ClassFloor] + c[engine.ClassUnclassified]
	got := c[engine.ClassReceived]
	loss := Reading{ID: n.Name + "|rx_loss_pct", Thing: thing, Label: "Lost", Unit: "%", Note: "Share of the frames that reached its antenna it did not decode"}
	if got+missed > 0 {
		loss.Value, loss.Has = 100*float64(missed)/float64(got+missed), true
	}
	last := Reading{ID: n.Name + "|rx_snr", Thing: thing, Label: "Last SNR", Unit: "dB", Note: "Signal to noise of the last frame it decoded", Value: snr, Has: heard}
	return []Reading{
		r("rx_ok", "Decoded", "", engine.ClassReceived), loss, last,
		r("rx_collision", "Collision", "Lost under another frame on the air at the same time", engine.ClassCollision),
		r("rx_interference", "Interference", "Lost to a signal too strong to decode under", engine.ClassInterference),
		r("rx_halfduplex", "Was sending", "Arrived while it was transmitting, so it could not hear", engine.ClassHalfDuplex),
		r("rx_busy", "Was receiving", "Arrived while it was already following another frame", engine.ClassReceiverBusy),
		r("rx_floor", "Too weak", "Below what the receiver can decode", engine.ClassFloor),
		r("rx_other", "Other", "Missed with no cause established", engine.ClassUnclassified),
	}
}

// firmwareChannels is the firmware's own state and how it drives its radio:
// the settings it programmed, and the reads of the chip a driver change
// makes more or fewer of.
func (s *Sim) firmwareChannels(w *state.World, n scenario.Node) []Reading {
	var st state.NodeStat
	found := false
	for _, x := range s.nodeStats(nil) {
		if x.Name == n.Name {
			st, found = x, true
		}
	}
	if !found {
		return nil
	}
	fw, radio := n.Name+" firmware", n.Name+" radio"
	mk := func(thing, key, label, unit, note string, v float64, has bool) Reading {
		return Reading{ID: n.Name + "|" + key, Thing: thing, Label: label, Unit: unit, Note: note, Value: v, Has: has}
	}
	now := mk(fw, "fw_state", "State", "", "", 0, true)
	now.Text = st.State
	if now.Text == "" {
		now.Text = map[bool]string{true: "running", false: "stopped"}[st.Running]
	}
	perMin := func(key, label, note string, v uint32) Reading {
		r, ok := s.RateOf(n.Name+"|"+key, float64(w.NowMs), float64(v), 60000)
		return mk(fw, key, label, "/min", note, r*60000, ok)
	}
	out := []Reading{now,
		perMin("drv_irq", "IRQ reads", "Times the firmware read the radio's interrupt flags, over the last minute", st.IRQReads),
		perMin("drv_busy", "BUSY polls", "Times it polled the radio's BUSY line", st.BusyReads),
		perMin("drv_spurious", "Spurious IRQs", "Interrupts raised with nothing for the firmware to do", st.Spurious),
		mk(fw, "drv_busy_ms", "BUSY held", "ms", "Total time the radio held BUSY, keeping the firmware waiting", float64(st.BusyMs), true),
	}
	if r := st.Radio; r.Reported {
		gain := mk(radio, "radio_gain", "Receive gain", "", "Boosted gain hears weaker signals for about 0.7 mA more", 0, true)
		gain.Text = map[bool]string{true: "Boosted", false: "Power saving"}[r.Boosted]
		out = append(out,
			mk(radio, "radio_dbm", "TX power", "dBm", "", float64(r.TxPowerDBm), true),
			mk(radio, "radio_mhz", "Frequency", "MHz", "", float64(r.FreqHz)/1e6, true),
			mk(radio, "radio_sf", "Spreading factor", "SF", "", float64(r.SF), true),
			mk(radio, "radio_bw", "Bandwidth", "kHz", "", float64(r.BandwidthHz)/1000, true),
			mk(radio, "radio_cr", "Coding rate", "4/x", "", float64(r.CR), true),
			gain)
		if ratio, ok := st.Radio.ClockRatio, st.Radio.ClockKnown; ok {
			out = append(out, mk(fw, "clock_ratio", "Clock rate", "×", "How fast the emulated board's clock runs against the run's: 1 is in step", ratio, true))
		}
	}
	return out
}

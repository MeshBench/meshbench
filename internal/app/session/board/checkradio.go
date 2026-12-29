package board

import (
	"fmt"
	"math"
	"strings"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// SX1262 interrupt bits, as SetDioIrqParams takes them.
const (
	irqRxDone    = 0x0002
	irqPreamble  = 0x0004
	irqSyncWord  = 0x0008
	irqHeaderOK  = 0x0010
	chipModeRecv = 1
)

// The sizes of difference that are the chip's own rounding rather than a
// setting: its frequency step is under a hertz and its bandwidths are exact,
// but the network's figures are typed by people.
const (
	sameHz          = 1000
	sameBandwidthHz = 100
	sameDBm         = 0.5
	// A datasheet's maximum is quoted to the decibel or so. Every Heltec V3
	// build asks its chip for 22 dBm against a board rated 21, and a caution
	// on every one of them would be a caution nobody reads.
	ratingSlackDB = 1.5
)

// radioRows is the radio the node was given beside the one its firmware left
// in the chip.
func radioRows(s subject) []row {
	out := []row{
		frequencyRow(s), modulationRow(s), powerRow(s), gainRow(s),
		interruptRow(s), packetLineRow(s),
	}
	if s.stat.Spurious > 0 {
		out = append(out, row{Group: "Radio", Name: "Spurious interrupts",
			Expected: "none", Found: fmt.Sprintf("%d", s.stat.Spurious), Verdict: needsLook,
			Why: "The radio said the channel was busy when nothing was on it. This is the " +
				"faulty chip variant doing what it was asked to, and the firmware waits " +
				"for a channel that is clear."})
	}
	if s.board != nil && s.board.FEM != nil {
		out = append(out, amplifierRow(s))
	}
	if s.stat.Radio.ClockKnown {
		out = append(out, clockRow(s))
	}
	return out
}

func frequencyRow(s subject) row {
	r := row{Group: "Radio", Name: "Frequency", Expected: mhz(s.want.CentreHz),
		Why: "A node tuned anywhere else hears none of the network and reports nothing wrong."}
	if !s.up() {
		r.Found, r.Verdict = s.idle(), isWaiting
		return r
	}
	got := float64(s.stat.Radio.FreqHz)
	r.Found, r.Verdict = mhz(got), isFine
	if math.Abs(got-s.want.CentreHz) > sameHz {
		r.Verdict, r.See = isFault, "node.radio"
	}
	return r
}

func modulationRow(s subject) row {
	w := s.want
	r := row{Group: "Radio", Name: "Modulation",
		Expected: modulation(w.SpreadFactor, w.CodingRate+4, w.BandwidthHz),
		Why: "Spreading factor and bandwidth have to match the network's exactly, or neither " +
			"end can decode the other. The coding rate may differ: it travels in each " +
			"packet's header, and only changes how long the node's own packets take."}
	if !s.up() {
		r.Found, r.Verdict = s.idle(), isWaiting
		return r
	}
	c := s.stat.Radio
	r.Found, r.Verdict = modulation(int(c.SF), int(c.CR), float64(c.BandwidthHz)), isFine
	switch {
	case int(c.SF) != w.SpreadFactor || math.Abs(float64(c.BandwidthHz)-w.BandwidthHz) > sameBandwidthHz:
		r.Verdict, r.See = isFault, "node.radio"
	case int(c.CR) != w.CodingRate+4:
		r.Verdict, r.See = needsLook, "node.radio"
	}
	return r
}

// powerRow judges what leaves the board against what the network gives the
// node, and what the chip was asked for against what the board is rated to do.
func powerRow(s subject) row {
	r := row{Group: "Radio", Name: "Transmit power", Expected: dbm(s.wantDBm),
		Why: "What the firmware asked the radio for. The feedline and antenna come after it."}
	if s.board != nil {
		r.Expected += fmt.Sprintf(" (board rated %s)", dbm(s.board.MaxTxDBm))
	}
	switch {
	case !s.up():
		r.Found, r.Verdict = s.idle(), isWaiting
		return r
	case !s.stat.Radio.TxPowerSet():
		r.Found, r.Verdict = "never set", needsLook
		r.Why = "The firmware has set the radio's channel and not its power. A radio in this " +
			"state answers everything else perfectly and sends nothing."
		return r
	}
	chip := float64(s.stat.Radio.TxPowerDBm)
	sent := chip
	r.Found, r.Verdict = dbm(chip), isFine
	// The network's figure is at the antenna socket, so a board with an
	// amplifier of its own is asked for less and is not short of anything.
	if s.board != nil && s.board.FEM != nil && s.board.FEM.TxGainDB > 0 {
		sent += s.board.FEM.TxGainDB
		r.Found = fmt.Sprintf("%s, %s once amplified", dbm(chip), dbm(sent))
	}
	switch {
	case s.board != nil && sent > s.board.MaxTxDBm+ratingSlackDB:
		r.Verdict = needsLook
		r.Why = "More than the board is rated for. The run believes the firmware, so its reach " +
			"here is likely to be better than a real board's."
	case math.Abs(sent-s.wantDBm) > sameDBm:
		r.Verdict, r.See = needsLook, "node.radio"
		r.Why = "Not the power the network gives this node. The run uses what its radio is set to."
	}
	return r
}

func gainRow(s subject) row {
	r := row{Group: "Radio", Name: "Receive gain", Expected: "boosted",
		Why: "Boosted gain hears weaker signals for about 0.7 mA more."}
	if !s.up() {
		r.Found, r.Verdict = s.idle(), isWaiting
		return r
	}
	r.Found, r.Verdict = "boosted", isFine
	if !s.stat.Radio.Boosted {
		r.Found, r.Verdict = "power saving", needsLook
		r.Why = "A few decibels less sensitive than it could be. The firmware puts its own " +
			"built-in choice back whenever it resets the radio's gain, whatever was set at " +
			"the console, so check the build as well as the setting."
	}
	return r
}

// interruptRow: whether the chip is allowed to tell the firmware anything, and
// whether the firmware looks.
func interruptRow(s subject) row {
	r := row{Group: "Radio", Name: "Interrupts", Expected: "enabled, and read",
		Why: "How the radio says a packet has arrived. With none enabled the firmware is never " +
			"told, however well it receives."}
	n := s.stat
	switch {
	case !s.up():
		r.Found, r.Verdict = s.idle(), isWaiting
	case n.Radio.IRQMask == 0:
		r.Found, r.Verdict = "none enabled", isFault
	case n.IRQReads == 0 && n.Heard > 0:
		r.Found, r.Verdict = fmt.Sprintf("never read, after %d packets", n.Heard), isFault
	case n.IRQReads == 0:
		r.Found, r.Verdict = "enabled, not read yet", isWaiting
	default:
		r.Found, r.Verdict = fmt.Sprintf("enabled, read %d times", n.IRQReads), isFine
	}
	return r
}

// packetLineRow is DIO1, the one wire that says a packet is ready. Judged only
// while the radio listens, because the firmware points the same line at
// something else to transmit.
func packetLineRow(s subject) row {
	r := row{Group: "Radio", Name: "Packet line (DIO1)", Where: packetPin(s.board),
		Expected: "rises when a packet is complete",
		Why: "The wire that wakes the firmware for a packet. A board where it stays low " +
			"receives perfectly and forwards nothing."}
	c := s.stat.Radio
	switch {
	case !s.up():
		r.Found, r.Verdict = s.idle(), isWaiting
	case !c.DIO1Reported:
		r.Found, r.Verdict = "not reported by this build", isUnwatched
	case c.Mode != chipModeRecv:
		r.Found, r.Verdict = "not listening just now", isWaiting
	case c.DIO1Mask&irqRxDone == 0:
		r.Found, r.Verdict = "not connected to received packets", isFault
	case c.DIO1Mask&(irqPreamble|irqSyncWord|irqHeaderOK) != 0:
		r.Found, r.Verdict = "also rises before the packet is complete", needsLook
		r.Why = "The line is already high when the packet finishes, so a driver waiting for it " +
			"to rise can miss the packet. Some firmware does this on purpose and copes."
	default:
		r.Found, r.Verdict = "rises when a packet is complete", isFine
	}
	return r
}

// amplifierRow is the front-end module, judged where the line stood when the
// node last began to transmit: it is meant to be low while the node listens.
func amplifierRow(s subject) row {
	fem := s.board.FEM
	r := row{Group: "Radio", Name: "Amplifier", Expected: "switched in to transmit",
		Why: "An external amplifier and antenna switch the firmware brings in with a pin of " +
			"its own. Nothing in the radio's settings says whether it did."}
	if s.board.QEMU != nil && s.board.QEMU.FEM != 0 {
		r.Where = s.pin(s.board.QEMU.FEM)
	}
	switch firmware.FemState(s.stat.Radio.FemAtTx) {
	case firmware.FemIn:
		r.Found, r.Verdict = "switched in at the last transmission", isFine
	case firmware.FemOut:
		r.Found, r.Verdict = "left out at the last transmission", isFault
		r.Why = fmt.Sprintf("Its packets leave %.0f dB weaker than the board is capable of, and "+
			"nothing in the radio's own settings shows it.", fem.TxGainDB+fem.TxLossDB)
	default:
		r.Found, r.Verdict = "nothing sent yet", isWaiting
		if !s.up() {
			r.Found = s.idle()
		}
	}
	return r
}

func clockRow(s subject) row {
	c := s.stat.Radio
	r := row{Group: "Radio", Name: "Clock", Expected: "keeps up with the run",
		Found: fmt.Sprintf("%.2f× the run's", c.ClockRatio), Verdict: isFine,
		Why: "How fast the emulated processor runs against the radio channel. Behind, every " +
			"wait and retry the firmware times comes late."}
	switch {
	case c.Lockstep:
		r.Found = "held in step with the run"
	case c.ClockBehind:
		r.Verdict = needsLook
		r.Why = "This computer cannot run the board as fast as the run is going, so its waits " +
			"and retries come late and its timing results are not the firmware's. Slow the " +
			"run down, or emulate fewer boards."
	}
	return r
}

func mhz(hz float64) string    { return fmt.Sprintf("%.3f MHz", hz/1e6) }
func dbm(p float64) string     { return trimZero(fmt.Sprintf("%.1f", p)) + " dBm" }
func trimZero(s string) string { return strings.TrimSuffix(s, ".0") }

func modulation(sf, denominator int, bwHz float64) string {
	return fmt.Sprintf("SF%d, %s kHz, 4/%d", sf, trimZero(fmt.Sprintf("%.1f", bwHz/1000)), denominator)
}

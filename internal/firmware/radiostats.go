package firmware

// RadioStats is what the node's radio reports about the channel decisions the
// firmware made through it.
type RadioStats struct {
	// IRQReads is how many times the driver read the interrupt register, and
	// BusyReads how many of those found a detection flag set - the firmware's
	// own view of how often the air looked occupied.
	IRQReads, BusyReads uint32

	// ConsoleBaud is what the firmware set the board's console UART to, or
	// zero where nothing has said.
	//
	// Zero has two causes and they are not the same fact: a board whose
	// console is the USB peripheral has no line rate to report, and an
	// emulator older than this field reports nothing. Which of the two it is
	// comes from the board's own profile, not from here.
	ConsoleBaud uint32
	// BusyMs is how long those flags were up.
	BusyMs uint32
	// SpuriousUp counts deliberately injected false detections, on the faulty
	// chip variants. Zero on a chip that behaves.
	SpuriousUp uint32

	// Configured reports that the fields below were sent at all. A node built
	// before the radio reported its own configuration leaves them zero, and
	// zero is a legal value for most of them.
	Configured bool

	// RxGainReg is register 0x08AC as the firmware last left it: 0x96 boosted,
	// 0x94 power saving. Reported raw because deciding what a value is worth in
	// decibels is the engine's business, not the chip's.
	//
	// Worth watching because MeshCore re-applies the compile-time
	// SX126X_RX_BOOSTED_GAIN macro on every AGC reset rather than the operator's
	// runtime setting, so the two silently diverge - and the firmware's own CLI
	// keeps reporting the setting the operator chose.
	RxGainReg uint8

	// TxPowerDBm is what SetTxParams asked the PA for. Not what leaves the
	// antenna: a board with a front-end module adds to this, and only if the
	// firmware switched the module on.
	TxPowerDBm int8

	// FemEnabled is the front-end module's transmit-enable line as it stands
	// now. Useful for showing what the radio is doing; not the right thing to
	// compute power from, because the line is meant to be low while the node
	// listens and RadioLib only raises it just before a transmission.
	FemEnabled bool

	// FemAtTx is where the line stood at the instant this node last began
	// transmitting, which is the only moment it decides anything.
	FemAtTx FemState

	// The modem, as the firmware programmed it. None of this was visible from
	// outside the chip before, which is how a node set to the wrong spreading
	// factor looks exactly like one set to the right one.
	Mode         uint8 // 0 standby, 1 rx, 2 tx, 3 cad
	SF           uint8
	CR           uint8
	FreqHz       uint32
	BandwidthHz  uint32
	PreambleSyms uint16
	// SyncWord is the network's mark, as the chip's two registers hold it, and
	// zero from a node that does not say. InvertIQ is mirrored chirps.
	SyncWord uint16
	InvertIQ bool
	// Framing is the header, CRC and low data rate settings.
	Framing Framing

	// IRQMask is what the firmware allowed into the chip's interrupt status
	// register; IRQFlags is what is currently raised. The pair is how a node that
	// has stopped transmitting because a flag stuck is told apart from one with
	// nothing to say.
	IRQMask, IRQFlags uint16

	// DIO1Mask is the narrower set the firmware wired out to the DIO1 pin, which
	// is not the same thing as IRQMask and is worth reporting separately because
	// confusing the two is a fault that has already happened: the chip model read
	// the enable mask where the datasheet's SetDioIrqParams gives the routing
	// mask, so HeaderValid raised DIO1 part-way through a carrier. The pin was
	// then already high when RxDone arrived, and RadioLib attaches it on the
	// rising edge, so the firmware never learned the packet was there.
	//
	// RadioLib's receive default is RxDone alone here, against an IRQMask that
	// also carries Timeout, CrcErr, HeaderValid and HeaderErr. The two being
	// equal is therefore a sign worth noticing rather than a normal reading.
	DIO1Mask uint16
	// DIO1Reported separates "this node did not say" from "this node said zero",
	// the same way Configured does above: a radioserver older than this field
	// sends a shorter record, and a zero DIO1 mask is a legal thing for a chip to
	// be holding before the firmware has configured it.
	DIO1Reported bool

	// IRQSuppressed counts events the chip had to raise and the firmware's
	// IrqMask kept out of the status register. A masked event is silence, and
	// silence reads exactly like a quiet channel: a firmware that never
	// enabled PREAMBLE_DETECTED and one that never heard a preamble report the
	// same busy figures, and only this separates them.
	//
	// SuppressedReported is false for a chip older than the count, which
	// ignored the mask and so had nothing to suppress - not zero, unknown.
	IRQSuppressed      uint32
	SuppressedReported bool

	// CPUMs is how far the firmware's own clock has run, and ChipMs how far
	// the engine has run the chip, both in milliseconds since the board
	// started. Lockstep says the two are held together.
	//
	// Running free, the chip keeps the engine's time and the CPU the
	// emulator's, which cannot go faster than the host and goes slower on a
	// busy one. The firmware's af waits, retry timers and relay delays then
	// stretch against the channel by the ratio of the two, and nothing else
	// shows it: the node simply looks slow, or deaf.
	//
	// ClockReported is false from an emulator that does not say, which is
	// every one but Renode's radio peripheral, and from an older one.
	CPUMs, ChipMs uint32
	Lockstep      bool
	ClockReported bool

	// Power is the hardware's own time in each state; see RadioPower.
	Power RadioPower
}

// ClockRatio is how fast the firmware's clock has run against the engine's,
// over the whole run: 1 keeps up, 0.4 means every timer the firmware sets takes
// two and a half times as long on the channel. ok is false until the board has
// said, and while too little engine time has passed to tell.
func (r RadioStats) ClockRatio() (ratio float64, ok bool) {
	if !r.ClockReported || r.ChipMs < clockRatioAfterMs {
		return 0, false
	}
	return float64(r.CPUMs) / float64(r.ChipMs), true
}

// ClockBehind reports a firmware clock far enough behind the engine's to
// change what the node does on the air.
func (r RadioStats) ClockBehind() bool {
	ratio, ok := r.ClockRatio()
	return ok && !r.Lockstep && ratio < clockKeepsUp
}

const (
	// Boot is where the two part first: the emulator spends host time
	// building the machine before the engine starts counting.
	clockRatioAfterMs = 10000
	// A tenth behind is a tenth on every timer: past that, results are about
	// the host rather than the firmware.
	clockKeepsUp = 0.9
)

// FemState is whether a board's front-end module was in circuit when the node
// transmitted. Three states rather than a bool: a node that has not transmitted
// has not answered the question, and reading that as "the module was out" would
// dock it for having nothing to say.
type FemState uint8

const (
	FemUnknown FemState = 0
	FemOut     FemState = 1
	FemIn      FemState = 2
)

// Receive gain, as RadioLib writes it to register 0x08AC.
const (
	RxGainBoosted     uint8 = 0x96
	RxGainPowerSaving uint8 = 0x94
)

// RxBoosted reports whether the chip is in boosted receive gain.
//
// Only meaningful when Configured: an unreported register reads as zero, which
// is neither of the two values the datasheet defines.
func (s RadioStats) RxBoosted() bool { return s.RxGainReg == RxGainBoosted }

// Stats reports the radio's account of this node.
func (b *Bridge) Stats() RadioStats {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.stats
}

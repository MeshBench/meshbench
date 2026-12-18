package energy

// Measured is what an emulated board's hardware did over a span: the SX1262's
// time in each physical state, as the chip model timed it, and the CPU's
// executed instructions. Priced by Price into an average current, so a firmware
// change that sleeps the radio sooner or keeps the CPU halted longer shows as
// less current without anybody having to say which setting it changed.
type Measured struct {
	SpanMs float64
	// Microseconds in each radio state.
	SleepColdUs, SleepWarmUs, StbyRCUs, StbyXOSCUs, FSUs float64
	RxBoostedUs, RxSavingUs, CADUs                       float64
	// TxUsByDBm is transmit time by output power, index 0 at -17 dBm.
	TxUsByDBm [40]float64
	// Wakes from sleep, the firmware's and a sniff loop's own.
	Wakes float64
	// DCDC is the regulator the firmware chose for the radio.
	DCDC bool
	// CPUInstructions is what the CPU executed over the span; CPUKnown is
	// false where the emulator did not say, and the CPU is then priced as
	// running throughout, which is the pessimistic answer.
	CPUInstructions float64
	CPUKnown        bool
	// CPUMIPS is the rate the emulator ran the CPU at, which is what its
	// instructions took time at. Zero leaves the datasheet's rate.
	CPUMIPS float64
}

// MCU is a processor's current running and halted.
type MCU struct {
	Name string
	// RunMA is the CPU executing from flash at full clock; SleepUA is halted
	// in WFI with the RTC kept running, which is where firmware idles.
	RunMA, SleepUA float64
	// MIPS turns instructions into running time: instructions a second, not
	// the clock. An emulated board is run at this rate too, so both sides
	// agree on how long an instruction took.
	MIPS float64
}

// MCUs are the processors priced from their datasheets. A board whose MCU is
// not here has its CPU left out of the breakdown rather than guessed.
//
// nRF52840: Nordic's product specification, current consumption, CPU running
// from flash with cache at 64 MHz on the DC-DC regulator, and System ON idle
// with the RTC running and RAM retained. 50 MIPS at a 64 MHz clock is about
// 1.3 cycles an instruction: a Cortex-M4 retires most instructions in one,
// and loses the rest to taken branches, loads and flash wait states the
// cache misses. One a clock would be a floor on running time, not an
// estimate of it.
//
// ESP32-S3: Espressif's ESP32-S3 Series Datasheet v2.2, Table 5-9, Modem-sleep
// at 240 MHz with all peripheral clocks enabled - an Arduino firmware leaves
// its UARTs, SPI and timers clocked - and Wi-Fi gated: one core running 32-bit
// accesses with the other idle, 65.9 mA, and both cores in WAITI, 47.6 mA.
// Halted is not asleep on this part: WAITI keeps the clocks running, which is
// why an ESP32 repeater draws tens of milliamps doing nothing.
//
// ESP32: the ESP32 Series Datasheet v5.3, Table 4-2, gives Modem-sleep at
// 240 MHz on a dual-core chip only as a range, 30 to 68 mA, with the CPU's
// load deciding where in it a chip sits. Its ends are taken as idle and
// running; the datasheet gives no WAITI figure to do better with.
//
// Both run at 250 MIPS, the rate QEMU's -icount runs them at (four
// nanoseconds an instruction). Running time is counted against the rate the
// emulator reports, which is this one unless a board was run at half speed.
var MCUs = map[string]MCU{
	"nRF52840": {Name: "nRF52840", RunMA: 3.3, SleepUA: 3, MIPS: 50},
	"ESP32-S3": {Name: "ESP32-S3", RunMA: 65.9, SleepUA: 47600, MIPS: 250},
	"ESP32":    {Name: "ESP32", RunMA: 68, SleepUA: 30000, MIPS: 250},
}

// SX1262 currents, from Semtech's SX1261/2 datasheet: sleep cold and warm,
// both standbys, synthesiser on, and receive at the power-saving and boosted
// gains, on the DC-DC regulator. The LDO's receive figure is the datasheet's;
// its boosted figure scales the DC-DC step, which the datasheet does not give
// separately. Transmit is SX1262TxCurrentMA.
const (
	sx1262SleepColdUA = 0.16
	sx1262SleepWarmUA = 0.6
	sx1262StbyRCMA    = 0.6
	sx1262StbyXOSCMA  = 0.8
	sx1262FSMA        = 2.1
	sx1262RxDCDCMA    = 4.6
	sx1262RxBoostMA   = 5.3
	sx1262RxLDOMA     = 8.2
	// A wake from warm sleep restores the configuration and starts the
	// oscillator, about a third of a millisecond at standby current.
	sx1262WakeMs = 0.34
)

// Draw is an average current, split by where it went.
type Draw struct {
	RadioRxMA, RadioTxMA, RadioRestMA float64
	CPURunMA, CPUSleepMA              float64
	BoardMA                           float64
	// CPUShare is the fraction of the span the CPU ran; CPUPriced is false
	// where the board's MCU has no datasheet figures here.
	CPUShare  float64
	CPUPriced bool
}

// TotalMA is the whole draw.
func (d Draw) TotalMA() float64 {
	return d.RadioRxMA + d.RadioTxMA + d.RadioRestMA + d.CPURunMA + d.CPUSleepMA + d.BoardMA
}

// Price turns measured time into current, for a board's MCU and its own
// quiescent draw (regulator, charger, LEDs), which boardUA carries.
func (m Measured) Price(mcu MCU, havePricing bool, boardUA float64) Draw {
	var d Draw
	if m.SpanMs <= 0 {
		return d
	}
	spanUs := m.SpanMs * 1000
	rx, boost := sx1262RxDCDCMA, sx1262RxBoostMA
	if !m.DCDC {
		rx, boost = sx1262RxLDOMA, sx1262RxLDOMA*sx1262RxBoostMA/sx1262RxDCDCMA
	}
	d.RadioRxMA = (m.RxSavingUs*rx + m.RxBoostedUs*boost + m.CADUs*rx) / spanUs
	for i, us := range m.TxUsByDBm {
		d.RadioTxMA += us * SX1262TxCurrentMA(float64(i-17)) / spanUs
	}
	d.RadioRestMA = (m.SleepColdUs*sx1262SleepColdUA/1000 + m.SleepWarmUs*sx1262SleepWarmUA/1000 +
		m.StbyRCUs*sx1262StbyRCMA + m.StbyXOSCUs*sx1262StbyXOSCMA + m.FSUs*sx1262FSMA +
		m.Wakes*sx1262WakeMs*1000*sx1262StbyRCMA) / spanUs
	d.BoardMA = boardUA / 1000
	if !havePricing {
		return d
	}
	d.CPUPriced = true
	d.CPUShare = 1
	rate := mcu.MIPS
	if m.CPUMIPS > 0 {
		rate = m.CPUMIPS
	}
	if m.CPUKnown && rate > 0 {
		d.CPUShare = min(1, m.CPUInstructions/(rate*m.SpanMs*1000))
	}
	d.CPURunMA = d.CPUShare * mcu.RunMA
	d.CPUSleepMA = (1 - d.CPUShare) * mcu.SleepUA / 1000
	return d
}

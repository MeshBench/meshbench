package energy

import (
	"math"
	"testing"
)

// A second of continuous receive against the same second as a sniff loop at a
// tenth duty: what rxps saves has to come out of the time, not out of a flag.
func TestASniffLoopCostsItsListeningShare(t *testing.T) {
	cont := Measured{SpanMs: 1000, RxSavingUs: 1e6, DCDC: true}
	sniff := Measured{SpanMs: 1000, RxSavingUs: 1e5, SleepWarmUs: 9e5, Wakes: 10, DCDC: true}
	a := cont.Price(MCU{}, false, 0).TotalMA()
	b := sniff.Price(MCU{}, false, 0).TotalMA()
	if math.Abs(a-4.6) > 1e-9 {
		t.Fatalf("continuous receive priced at %.3f mA, want 4.6", a)
	}
	if b > a/5 {
		t.Errorf("a tenth-duty sniff loop priced at %.3f mA against %.3f continuous", b, a)
	}
}

func TestTheLDOCostsMoreToListenOn(t *testing.T) {
	dc := Measured{SpanMs: 1000, RxSavingUs: 1e6, DCDC: true}.Price(MCU{}, false, 0)
	ldo := Measured{SpanMs: 1000, RxSavingUs: 1e6}.Price(MCU{}, false, 0)
	if ldo.RadioRxMA <= dc.RadioRxMA*1.5 {
		t.Errorf("LDO receive %.2f mA, DC-DC %.2f", ldo.RadioRxMA, dc.RadioRxMA)
	}
}

// The CPU's share comes from what it executed: a firmware that halts between
// events pays the run current only for the instructions it ran.
func TestTheCPUIsPricedFromWhatItExecuted(t *testing.T) {
	mcu := MCUs["nRF52840"]
	perSecond := mcu.MIPS * 1e6
	idle := Measured{SpanMs: 1000, CPUInstructions: perSecond * 0.05, CPUKnown: true}.Price(mcu, true, 0)
	busy := Measured{SpanMs: 1000, CPUInstructions: perSecond, CPUKnown: true}.Price(mcu, true, 0)
	if math.Abs(idle.CPUShare-0.05) > 1e-9 || math.Abs(busy.CPUShare-1) > 1e-9 {
		t.Fatalf("shares %.3f and %.3f, want 0.05 and 1", idle.CPUShare, busy.CPUShare)
	}
	if busy.CPURunMA < 15*idle.CPURunMA {
		t.Errorf("a CPU that never halts costs %.2f mA against %.2f", busy.CPURunMA, idle.CPURunMA)
	}
	unknown := Measured{SpanMs: 1000}.Price(mcu, true, 0)
	if unknown.CPUShare != 1 {
		t.Error("a CPU that did not report should be priced as running, the pessimistic case")
	}
}

// A chip run at half its clock executes half as many instructions, and is as
// busy: its share comes from the rate it ran at, not the datasheet's.
func TestTheCPUShareIsAtTheRateItRan(t *testing.T) {
	esp := MCUs["ESP32"]
	m := Measured{SpanMs: 1000, CPUKnown: true, CPUInstructions: 125e6, CPUMIPS: 125}
	if d := m.Price(esp, true, 0); d.CPUShare < 0.999 {
		t.Errorf("a chip busy throughout at 125 MIPS priced at share %.2f", d.CPUShare)
	}
	m.CPUMIPS = 0
	if d := m.Price(esp, true, 0); d.CPUShare > 0.501 || d.CPUShare < 0.499 {
		t.Errorf("with no rate reported, share %.2f, want the datasheet's 0.5", d.CPUShare)
	}
}

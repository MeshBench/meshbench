package energy

import (
	"math"
	"testing"
)

func TestEstimateSplitsTheListeningBoardAndKeepsItsTotal(t *testing.T) {
	l := Load{SleepUA: 20, IdleMA: 12, RxMA: 14, TxMA: SX1262TxCurrentMA}
	d := DutyFromAirtime(100, 0, 1000, true)
	e := l.Estimate(d, 22, MCUs["nRF52840"])
	if math.Abs(e.TotalMA()-l.AverageMA(d, 22)) > 1e-9 {
		t.Fatalf("parts add to %v, the load averages %v", e.TotalMA(), l.AverageMA(d, 22))
	}
	// 90% listening: the radio at its datasheet receive current, the MCU
	// running, the board the rest of the 14 mA.
	if math.Abs(e.RadioRxMA-0.9*4.6) > 1e-9 || math.Abs(e.CPURunMA-0.9*3.3) > 1e-9 || math.Abs(e.BoardMA-0.9*(14-4.6-3.3)) > 1e-9 {
		t.Fatalf("split = %+v", e)
	}
	if !e.CPUPriced || e.CPUShare != 0.9 {
		t.Fatalf("CPU share %v priced %v", e.CPUShare, e.CPUPriced)
	}
}

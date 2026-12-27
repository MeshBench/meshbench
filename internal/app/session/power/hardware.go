package power

import (
	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/mesh/energy"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// hardwareAfterMs is how much engine time the hardware ledger needs before it
// replaces the airtime estimate: a few seconds in, one advert dominates it.
const hardwareAfterMs = 30000

// hardwareDraw prices what the node's emulated hardware did since the first
// report, which leaves out the boot. The first report is kept on the wiring;
// a clock that went backwards is a new run, and starts it again.
func hardwareDraw(s *session.Sim, name string, wr *wiring) (energy.Draw, string, bool) {
	now, ok := s.HardwareSample(name)
	if !ok {
		return energy.Draw{}, "", false
	}
	wr.began(now)
	m := since(*wr.hwBase, now)
	wr.hwSpanMs = m.SpanMs
	if m.SpanMs < hardwareAfterMs {
		return energy.Draw{}, "", false
	}
	var mcu energy.MCU
	var priced bool
	var boardUA float64
	if b, err := board.BoardByName(now.Board); err == nil {
		mcu, priced = energy.MCUs[b.MCU]
		boardUA = b.SleepUA
	}
	return m.Price(mcu, priced, boardUA), mcu.Name, true
}

// began keeps the first report of a run, which every later one is measured from.
func (wr *wiring) began(now session.HardwareSample) {
	if wr.hwBase == nil || restarted(*wr.hwBase, now) {
		wr.hwBase = &now
	}
}

// noteFirstReports catches every emulated board's first report as it is made.
// Left until somebody opened the node's power, the average began at that
// moment and said nothing about the run before it.
func noteFirstReports(s *session.Sim, wired map[string]*wiring, nodes []scenario.Node, sample func(string) (session.HardwareSample, bool)) {
	for _, n := range nodes {
		if now, ok := sample(n.Name); ok {
			wiringOf(s, wired, n.Name).began(now)
		}
	}
}

// restarted is whether now is a new run of the hardware rather than later in
// the same one. The engine's clock going back is one; the counters going back
// while it runs on is the other, and the common one: a node stopped and
// started again keeps the engine's clock and starts its chip's at zero, and
// subtracting across that wrapped every unsigned counter to about 1.8e19.
func restarted(a, b session.HardwareSample) bool {
	p, q := a.Power, b.Power
	if b.ChipMs < a.ChipMs || q.CPUInstructions < p.CPUInstructions ||
		q.WakesCold < p.WakesCold || q.WakesWarm < p.WakesWarm || q.SniffWindows < p.SniffWindows {
		return true
	}
	for _, c := range [][2]uint64{{p.SleepColdUs, q.SleepColdUs}, {p.SleepWarmUs, q.SleepWarmUs},
		{p.StbyRCUs, q.StbyRCUs}, {p.StbyXOSCUs, q.StbyXOSCUs}, {p.FSUs, q.FSUs},
		{p.RxBoostedUs, q.RxBoostedUs}, {p.RxSavingUs, q.RxSavingUs}, {p.TxUs, q.TxUs}, {p.CADUs, q.CADUs}} {
		if c[1] < c[0] {
			return true
		}
	}
	for i := range q.TxMsByDBm {
		if q.TxMsByDBm[i] < p.TxMsByDBm[i] {
			return true
		}
	}
	return false
}

// since is the hardware's time between two reports.
func since(a, b session.HardwareSample) energy.Measured {
	p, q := a.Power, b.Power
	d := func(x, y uint64) float64 { return float64(y - x) }
	m := energy.Measured{
		SpanMs:      float64(b.ChipMs - a.ChipMs),
		SleepColdUs: d(p.SleepColdUs, q.SleepColdUs), SleepWarmUs: d(p.SleepWarmUs, q.SleepWarmUs),
		StbyRCUs: d(p.StbyRCUs, q.StbyRCUs), StbyXOSCUs: d(p.StbyXOSCUs, q.StbyXOSCUs),
		FSUs: d(p.FSUs, q.FSUs), RxBoostedUs: d(p.RxBoostedUs, q.RxBoostedUs),
		RxSavingUs: d(p.RxSavingUs, q.RxSavingUs), CADUs: d(p.CADUs, q.CADUs),
		Wakes: float64(q.WakesCold + q.WakesWarm + q.SniffWindows -
			p.WakesCold - p.WakesWarm - p.SniffWindows),
		DCDC:            q.DCDC,
		CPUInstructions: d(p.CPUInstructions, q.CPUInstructions),
		CPUKnown:        q.CPUMIPS > 0,
		CPUMIPS:         float64(q.CPUMIPS),
	}
	for i := range m.TxUsByDBm {
		m.TxUsByDBm[i] = float64(q.TxMsByDBm[i]-p.TxMsByDBm[i]) * 1000
	}
	return m
}

// estimateMCU is the processor a node not emulated is priced as: the
// nRF52840 most MeshCore repeaters are built on.
var estimateMCU = energy.MCUs["nRF52840"]

// drawAnswer is the breakdown as node.power reports it.
func drawAnswer(d energy.Draw, mcu string, dcdc bool) map[string]any {
	reg := "ldo"
	if dcdc {
		reg = "dcdc"
	}
	return map[string]any{
		"radio_rx_ma": d.RadioRxMA, "radio_tx_ma": d.RadioTxMA, "radio_rest_ma": d.RadioRestMA,
		"cpu_run_ma": d.CPURunMA, "cpu_sleep_ma": d.CPUSleepMA, "board_ma": d.BoardMA,
		"cpu_share": d.CPUShare, "cpu_priced": d.CPUPriced, "mcu": mcu, "regulator": reg,
	}
}

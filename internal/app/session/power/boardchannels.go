package power

import (
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// boardChannels is what an emulated board's own chips timed: how busy its
// processor was and how its radio spent the time, over the board's last ten
// seconds. Measured inside the board, so a firmware change that keeps the CPU
// awake longer or the radio out of sleep shows here as it would on the bench.
// None from a node whose backend does not time its hardware.
func boardChannels(s *session.Sim, n scenario.Node) []session.Reading {
	h, ok := s.HardwareSample(n.Name)
	if !ok {
		return nil
	}
	p, t, thing := h.Power, float64(h.ChipMs), n.Name+" board"
	// rate is a counter's growth a millisecond of the board's own clock.
	rate := func(key string, v float64) (float64, bool) {
		r, ok := s.RateOf(n.Name+"|board|"+key, t, v, currentSpanMs)
		return max(0, r), ok
	}
	mk := func(key, label, unit, note string, v float64, has bool) session.Reading {
		return session.Reading{ID: n.Name + "|" + key, Thing: thing, Label: label, Unit: unit, Note: note, Value: v, Has: has}
	}
	// share is a time counter in microseconds as a percentage of the span.
	share := func(key, label, note string, us ...uint64) session.Reading {
		var sum float64
		for _, u := range us {
			sum += float64(u)
		}
		r, ok := rate(key, sum)
		return mk(key, label, "%", note, r/10, ok)
	}
	var out []session.Reading
	if p.CPUMIPS > 0 {
		ips, ok := rate("instructions", float64(p.CPUInstructions))
		busy := min(100, ips/(float64(p.CPUMIPS)*1000)*100)
		out = append(out,
			mk("cpu_busy_pct", "CPU busy", "%", "Share of the time the processor ran rather than slept, from the instructions it executed", busy, ok),
			mk("cpu_asleep_pct", "CPU asleep", "%", "Share of the time the processor was halted, waiting for something to do", 100-busy, ok),
			mk("cpu_mips", "Instructions", "M/s", "Millions of instructions executed a second", ips/1000, ok))
	}
	if p.RAMSize > 0 {
		kb := float64(p.RAMUsed) / 1024
		out = append(out,
			mk("ram_used", "RAM used", "kB", "Data RAM the firmware has written since boot: its statics, the most heap it held and the deepest its stacks went. A high-water mark, so freed memory stays counted", kb, true),
			mk("ram_used_pct", "RAM full", "%", "The same, as a share of the board's data RAM", float64(p.RAMUsed)/float64(p.RAMSize)*100, true))
	}
	reg := mk("radio_reg", "Regulator", "", "The supply the firmware chose for the radio: the LDO draws nearly twice as much receiving", 0, true)
	reg.Text = map[bool]string{true: "DC-DC", false: "LDO"}[p.DCDC]
	wakes, ok := rate("wakes", float64(p.WakesCold+p.WakesWarm+p.SniffWindows))
	out = append(out,
		share("radio_rx_pct", "Radio receiving", "Receiving or listening, at either gain", p.RxBoostedUs, p.RxSavingUs),
		share("radio_tx_pct", "Radio transmitting", "", p.TxUs),
		share("radio_cad_pct", "Radio CAD", "Checking the channel for activity before sending", p.CADUs),
		share("radio_stby_pct", "Radio standby", "Awake but neither sending nor receiving", p.StbyRCUs, p.StbyXOSCUs, p.FSUs),
		share("radio_sleep_pct", "Radio asleep", "", p.SleepColdUs, p.SleepWarmUs),
		mk("radio_wakes", "Radio wakes", "/min", "Times the radio was woken from sleep; each costs a start-up no state shows", wakes*60000, ok),
		reg)
	return out
}

// storageChannels is how full each of a board's persistent stores is.
func storageChannels(s *session.Sim, n scenario.Node) []session.Reading {
	var out []session.Reading
	for _, st := range s.BoardStorage(n.Name) {
		mk := func(key, label, unit, note string, v float64, has bool) session.Reading {
			return session.Reading{ID: n.Name + "|" + key, Thing: n.Name + " board", Label: label, Unit: unit, Note: note, Value: v, Has: has}
		}
		out = append(out,
			mk("store_"+st.Key, st.Label+" used", "kB", st.Note, float64(st.Used)/1024, true),
			mk("store_"+st.Key+"_pct", st.Label+" full", "%", fmt.Sprintf("The same, as a share of the %.0f kB it has", float64(st.Size)/1024), float64(st.Used)/float64(max(1, st.Size))*100, st.Size > 0))
	}
	worn, _ := s.BoardWear(n.Name)
	for _, c := range worn {
		out = append(out, session.Reading{ID: n.Name + "|wear_" + c.Key, Thing: n.Name + " board", Label: c.Label + " wear", Unit: "%",
			Note:  fmt.Sprintf("Erases of its busiest sector, as a share of the %d it is rated for", c.Rated),
			Value: float64(c.Busiest) / float64(c.Rated) * 100, Has: true})
	}
	return out
}

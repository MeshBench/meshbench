package power

import (
	"fmt"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/mesh/energy"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// currentSpanMs is how much of the node's own measured time a "now" current
// averages over: long enough to hold a few packets, short enough to show one.
const currentSpanMs = 10000

// partLabels names the parts of a node's current as a person reads them, in
// the order they are offered.
var partLabels = []struct{ key, label, note string }{
	{"radio_tx_ma", "Transmitting", "The radio sending"}, {"radio_rx_ma", "Receiving", "The radio receiving and listening"},
	{"radio_rest_ma", "Radio idle", "The radio in standby or asleep"}, {"cpu_run_ma", "CPU running", "The processor awake and working"},
	{"cpu_sleep_ma", "CPU asleep", "The processor asleep between jobs"}, {"board_ma", "Board", "Everything else on the board: regulator, LEDs, sensors"},
}

// channels is what the power domain publishes for a node: its current and
// where it goes, and the battery and panel it has.
func channels(s *session.Sim, w *state.World, n scenario.Node, wr *wiring) []session.Reading {
	sp := s.Supply(n.Name)
	l, draw, by := measure(s, w, n, sp, wr)
	mk := func(thing, key, label, unit, note string, v float64) session.Reading {
		return session.Reading{ID: n.Name + "|" + key, Thing: thing, Label: label, Unit: unit, Note: note, Value: v, Has: true}
	}
	// What it drew over its last few seconds: each average times the span it
	// covers is a running total of charge, and its rate is the current. Kept
	// per measure, since the hardware's span and the run's are different
	// clocks and one does not carry on from the other.
	now := func(key string, avg float64) float64 {
		v, ok := s.RateOf(n.Name+"|"+by+"|"+key, l.SpanMs, avg*l.SpanMs, currentSpanMs)
		if !ok {
			return avg
		}
		return max(0, v)
	}
	how := "Measured on the emulated board."
	if by != "hardware" {
		how = "Estimated from time on air, by datasheet: run it on an emulated board to measure it."
	}
	cur := now("total", l.AvgMA)
	share, _ := draw["cpu_share"].(float64)
	priced, _ := draw["cpu_priced"].(bool)
	out := []session.Reading{
		mk(n.Name, "total_ma", "Current", "mA", "What it drew over its last ten seconds. "+how, cur),
		mk(n.Name, "avg_ma", "Average", "mA", "What it has drawn on average over the whole run", l.AvgMA),
		mk(n.Name, "mah_day", "Per day", "mAh", "What it would use in a day at its average", l.MAhPerDay),
		mk(n.Name, "power_mw", "Power", "mW", fmt.Sprintf("Its current at the %.1f V rail it is quoted at", boardV), cur*boardV),
		mk(n.Name, "energy_mwh", "Energy used", "mWh", "What it has used since the run began", l.AvgMA*boardV*l.SpanMs/3.6e6),
		mk(n.Name, "charge_mah", "Charge used", "mAh", "What it has drawn since the run began, whatever it ran from", l.AvgMA*l.SpanMs/3.6e6),
	}
	if priced {
		cpuNote := "Share of the time the processor was running rather than asleep. "
		if by != "hardware" {
			cpuNote += "Nothing measures it on a node not emulated, so it is taken as awake whenever it listens - the pessimistic answer."
		} else {
			cpuNote += "From the instructions the emulated processor executed."
		}
		out = append(out, mk(n.Name, "cpu_awake_pct", "CPU awake", "%", cpuNote, now("cpu_share", share)*100))
	}
	for _, p := range partLabels {
		v, _ := draw[p.key].(float64)
		r := mk(n.Name, p.key, p.label, "mA", p.note+". "+how, now(p.key, v))
		r.Part = true
		out = append(out, r)
	}
	out = append(out, supplyChannels(n, sp, wr, l, w.NowMs, mk)...)
	return out
}

// supplyChannels is what feeds the node: the pack's account, the panel and
// the USB lead, each under its own name.
func supplyChannels(n scenario.Node, sp session.Supply, wr *wiring, l ledger, nowMs uint32, mk func(thing, key, label, unit, note string, v float64) session.Reading) []session.Reading {
	f, name := l.Flow, n.Name
	var out []session.Reading
	src, srcNote := source(sp, wr, l)
	on := mk(name+" supply", "source", "Running from", "", srcNote, 0)
	on.Text = src
	out = append(out, on)
	if capMAh := sp.Battery.CapacityMAh; capMAh > 0 {
		thing := name + " battery"
		out = append(out,
			mk(thing, "batt_pct", "Charge", "%", "", l.SoC*100),
			mk(thing, "batt_v", "Voltage", "V", "What its battery pin would read", volts(sp, l)),
			mk(thing, "batt_ma", "Current", "mA", "Into the pack when positive, out of it when negative", f.BattMA),
			mk(thing, "batt_left", "Remaining", "mAh", "", l.SoC*capMAh),
			mk(thing, "batt_used", "Used", "mAh", "Taken out of the pack since the run began", f.UsedMAh),
			mk(thing, "batt_charged", "Charged", "mAh", "Put into the pack since the run began; what a full pack could not take is not counted", f.ChargedMAh))
		left := mk(thing, "batt_hours", "Time left", "h", "How long the charge lasts at the current it is losing now", 0)
		if f.BattMA < 0 {
			left.Value = l.SoC * capMAh / -f.BattMA
		} else {
			left.Has = false
		}
		out = append(out, left)
	}
	if !sp.NoPanel {
		thing := name + " solar"
		at := wr.day.Add(time.Duration(nowMs) * time.Millisecond)
		lat, lon := sp.Where(n)
		sun := energy.SunAt(lat, lon, at.YearDay(), float64(at.Hour())+float64(at.Minute())/60)
		out = append(out,
			mk(thing, "solar_w", "Power in", "W", "What the panel gives at the run's time of day", l.HarvestW),
			mk(thing, "solar_ma", "Current", "mA", "The panel's current at the pack's voltage", f.PanelMA),
			mk(thing, "solar_mwh", "Energy in", "mWh", "All the panel has given since the run began", f.SolarMWh),
			mk(thing, "solar_sun", "Sun height", "°", "The sun above the horizon at the node: below 0 is night", sun.ElevationDeg))
		if sp.Battery.CapacityMAh > 0 {
			out = append(out,
				mk(thing, "solar_charged", "Charged", "mAh", "What the panel put into the pack", f.SolarChargedMAh),
				mk(thing, "solar_direct", "Used direct", "mAh", "What the board ran on straight from the panel, never stored", f.SolarDirectMAh))
		}
	}
	if wr.mains() {
		thing := name + " " + map[string]string{"bench": "bench supply", "computer": "USB", "adapter": "USB"}[wr.usb]
		mA := l.AvgMA
		if f.BattMA > 0 {
			mA += f.BattMA
		}
		out = append(out, mk(thing, "usb_ma", "Current", "mA", "What the supply gives the board and its charger", mA))
		if sp.Battery.CapacityMAh > 0 {
			out = append(out, mk(thing, "usb_charged", "Charged", "mAh", "What it put into the pack", f.USBChargedMAh))
		}
	}
	return out
}

// source says, in a word, what the node is running from now.
func source(sp session.Supply, wr *wiring, l ledger) (string, string) {
	switch {
	case l.Flat:
		return "Flat", "Nothing is powering it"
	case wr.mains():
		return "Mains", "Running from the USB or bench supply, which also charges any pack"
	case l.HarvestW*1000/boardV >= l.AvgMA:
		return "Solar", "The panel gives more than it draws"
	case l.HarvestW > 0 && sp.Battery.CapacityMAh > 0:
		return "Solar + battery", "The panel gives some of what it draws; the pack the rest"
	case sp.Battery.CapacityMAh > 0 || wr.usb == "bank":
		return "Battery", "Running from its pack"
	}
	return "Flat", "Nothing is powering it"
}

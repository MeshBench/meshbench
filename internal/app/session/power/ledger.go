package power

import (
	"math"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/mesh/energy"
	"github.com/MeshBench/meshbench/internal/world/scenario"
	"github.com/MeshBench/meshbench/internal/world/weather"
)

// ledger is where one node's charge went over the run so far.
type ledger struct {
	TxMs, RxMs, ListenMs float64
	AvgMA, MAhPerDay     float64
	SoC, HarvestW        float64
	Flat                 bool
	// Est is AvgMA split by part, while it is priced from airtime.
	Est energy.Draw
	// SpanMs is the stretch of time AvgMA and its parts average over, so a
	// reader can difference two answers into the current between them.
	SpanMs float64
	Flow   flow
}

// flow is where the pack's charge came from and went over the run, and what
// it is doing now. Charge a full pack could not take is not counted as in.
type flow struct {
	SoC, HarvestW float64
	// InMA is what the panel and USB push towards the pack now; BattMA is the
	// pack's own current now, positive charging and negative discharging.
	InMA, BattMA float64
	// ChargedMAh went into the pack, UsedMAh came out of it, and SolarMWh is
	// all the panel gave, stored or used straight away.
	ChargedMAh, UsedMAh, SolarMWh float64
	// SolarChargedMAh and USBChargedMAh are ChargedMAh by where it came
	// from; SolarDirectMAh is the panel's current the board used as it came,
	// never stored.
	SolarChargedMAh, USBChargedMAh, SolarDirectMAh float64
	// PanelMA is the panel's current now, at the pack's voltage.
	PanelMA float64
}

// usbChargeMA is what a USB source pushes into the pack: the 500 mA a USB 2
// port promises, which is also roughly what small boards' chargers take.
const usbChargeMA = 500

// ledgerFor works out the node's battery at this moment of the run.
//
// Sending time is the channel's own airtime for the node; decoding time is
// what it heard at its own mean packet length, since the counters keep
// packets rather than seconds; everything else is listening, because a
// repeater never sleeps. The run's clock starts at midnight UTC on the chosen
// day, so the sun rises in the run when it rose that day.
func ledgerFor(w *state.World, n scenario.Node, sp session.Supply, wr *wiring) ledger {
	now := float64(w.NowMs)
	var l ledger
	for _, sc := range w.Scores {
		if sc.Name != n.Name {
			continue
		}
		l.TxMs = sc.AirtimeMs
		if sc.Sent > 0 {
			l.RxMs = float64(sc.Heard) * sc.AirtimeMs / float64(sc.Sent)
		}
	}
	l.ListenMs = math.Max(0, now-l.TxMs-l.RxMs)
	load := session.NodeLoad()
	if now > 0 {
		d := energy.DutyFromAirtime(l.TxMs, l.RxMs, now, true)
		l.Est = load.Estimate(d, n.TxPowerDBm, estimateMCU)
		l.AvgMA = load.AverageMA(d, n.TxPowerDBm)
	} else {
		l.Est = load.Estimate(energy.Duty{RxFraction: 1}, n.TxPowerDBm, estimateMCU)
		l.AvgMA = load.RxMA
	}
	l.SpanMs = now
	l.MAhPerDay = l.AvgMA * 24
	l.Flow = run(sp, wr, n, now, l.AvgMA)
	l.SoC, l.HarvestW = l.Flow.SoC, l.Flow.HarvestW
	l.Flat = flat(sp, wr, l)
	return l
}

// boardV is what a panel's watts are divided by to compare them with a
// board's draw when nothing stores the charge: the regulated rail the draw is
// quoted at, near enough for whether it runs.
const boardV = 3.7

// flat is whether the node has no power at this moment. On mains it never
// is; with a pack, when the pack is dead; with no pack at all - a panel
// straight into the board - whenever the panel gives less than it draws,
// which is every night.
func flat(sp session.Supply, wr *wiring, l ledger) bool {
	if wr.mains() {
		return false
	}
	if sp.Battery.CapacityMAh <= 0 && wr.usb != "bank" {
		return l.HarvestW*1000/boardV < l.AvgMA
	}
	return sp.Battery.Dead(l.SoC)
}

// hardware replaces the airtime estimate with what the hardware measured, and
// runs the pack again on it.
func (l *ledger) hardware(d energy.Draw, sp session.Supply, wr *wiring, n scenario.Node, nowMs uint32) {
	l.AvgMA = d.TotalMA()
	l.SpanMs = wr.hwSpanMs
	l.MAhPerDay = l.AvgMA * 24
	l.Flow = run(sp, wr, n, float64(nowMs), l.AvgMA)
	l.SoC, l.HarvestW = l.Flow.SoC, l.Flow.HarvestW
	l.Flat = flat(sp, wr, *l)
}

// run takes the pack from full at the start of the run, or from the charge it
// was last set to, to now, in ten-minute
// steps, keeping account of what went in and out, and says what the panel
// gives at this moment.
func run(sp session.Supply, wr *wiring, n scenario.Node, nowMs, avgMA float64) flow {
	var f flow
	at := wr.sunAt
	capMAh := sp.Battery.CapacityMAh
	if wr.usb == "bank" {
		capMAh += wr.bankMAh
	}
	const step = 10 * 60 * 1000.0
	for t := 0.0; t < nowMs; t += step {
		f.SolarMWh += panelW(sp, n, at(t)) * math.Min(step, nowMs-t) / 3.6e3
	}
	f.HarvestW = panelW(sp, n, at(nowMs))
	f.PanelMA = f.HarvestW * 1000 / boardV
	if capMAh <= 0 {
		return f
	}
	sun := func(t, soc float64) float64 {
		return panelW(sp, n, at(t)) / math.Max(sp.Battery.VoltageAt(soc), 0.1) * 1000
	}
	usb := 0.0
	if wr.mains() {
		usb = usbChargeMA
	}
	f.SoC = 1
	if wr.startSoC != nil {
		f.SoC = *wr.startSoC
	}
	for t := wr.startMs; t < nowMs; t += step {
		dt := math.Min(step, nowMs-t)
		pv := sun(t, f.SoC)
		f.SolarDirectMAh += math.Min(pv, avgMA) * dt / 3.6e6
		next := math.Max(0, math.Min(1, f.SoC+(pv+usb-avgMA)*dt/3.6e6/capMAh))
		if d := (next - f.SoC) * capMAh; d > 0 {
			f.ChargedMAh += d
			f.SolarChargedMAh += d * pv / (pv + usb)
			f.USBChargedMAh += d * usb / (pv + usb)
		} else {
			f.UsedMAh -= d
		}
		f.SoC = next
	}
	f.PanelMA = sun(nowMs, f.SoC)
	f.InMA = f.PanelMA + usb
	f.BattMA = f.InMA - avgMA
	if (f.SoC >= 1 && f.BattMA > 0) || (sp.Battery.Dead(f.SoC) && f.BattMA < 0) {
		f.BattMA = 0
	}
	return f
}

// panelW is the panel's output at one moment: measured light when the year
// has been fetched, the month's average sky when it has not.
func panelW(sp session.Supply, n scenario.Node, at time.Time) float64 {
	if sp.NoPanel || sp.Panel.PeakW <= 0 {
		return 0
	}
	day := at.YearDay()
	if day > 365 {
		day = 365
	}
	hour := float64(at.Hour()) + float64(at.Minute())/60
	lat, lon := sp.Where(n)
	sun := energy.SunAt(lat, lon, day, hour)
	if len(sp.Hours) >= 8760 {
		return sp.Panel.HarvestFromHour(sun, sp.Hours[weather.HourIndex(at)])
	}
	return sp.Panel.HarvestW(sun, energy.AverageSky[int(at.Month())-1])
}

// answer is node.power's reply: the supply as set, and the ledger.
func answer(name string, sp session.Supply, wr *wiring, l ledger) map[string]any {
	panel := map[string]any{"w": 0.0}
	if !sp.NoPanel {
		panel = map[string]any{"w": sp.Panel.PeakW, "tilt_deg": sp.Panel.TiltDeg, "facing_deg": sp.Panel.AzimuthDeg,
			"charge_efficiency": sp.Panel.ChargeEfficiency}
	}
	usb := wr.usb
	if usb == "" {
		usb = "none"
	}
	return map[string]any{
		"node":    name,
		"battery": map[string]any{"chemistry": string(sp.Battery.Chemistry), "capacity_mah": sp.Battery.CapacityMAh, "cells": sp.Battery.Cells, "cutoff_v": sp.Battery.CutoffV},
		"panel":   panel, "usb": usb, "bank_mah": wr.bankMAh, "console_cable": cableWord(wr),
		"day": wr.sunAt(0).Format("2006-01-02"), "weather": wr.weather, "lat": sp.Lat, "lon": sp.Lon,
		"tx_ms": l.TxMs, "rx_ms": l.RxMs, "listen_ms": l.ListenMs,
		"avg_ma": l.AvgMA, "mah_per_day": l.MAhPerDay, "span_ms": l.SpanMs,
		"soc": l.SoC, "harvest_w": l.HarvestW, "flat": l.Flat, "volts": volts(sp, l),
	}
}

func cableWord(wr *wiring) string {
	if wr.noCable {
		return "out"
	}
	return "in"
}

// volts is the pack's terminal voltage at its charge now, which is what a
// board's battery ADC reads; none without a pack.
func volts(sp session.Supply, l ledger) float64 {
	if sp.Battery.CapacityMAh <= 0 {
		return 0
	}
	return math.Round(sp.Battery.VoltageAt(l.SoC)*1000) / 1000
}

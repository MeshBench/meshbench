package power

import (
	"math"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/mesh/energy"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// ledger is where one node's charge went over the run so far.
type ledger struct {
	TxMs, RxMs, ListenMs float64
	AvgMA, MAhPerDay     float64
	SoC, HarvestW        float64
	Flat                 bool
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
		l.AvgMA = load.AverageMA(d, n.TxPowerDBm)
	} else {
		l.AvgMA = load.RxMA
	}
	l.MAhPerDay = l.AvgMA * 24
	l.SoC, l.HarvestW = charge(sp, wr, n, now, l.AvgMA)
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
	if wr.usb == "adapter" || wr.usb == "computer" {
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
	l.MAhPerDay = l.AvgMA * 24
	l.SoC, l.HarvestW = charge(sp, wr, n, float64(nowMs), l.AvgMA)
	l.Flat = flat(sp, wr, *l)
}

// charge runs the pack from full at the start of the run to now, in
// ten-minute steps, and says what the panel gives at this moment.
func charge(sp session.Supply, wr *wiring, n scenario.Node, nowMs, avgMA float64) (soc, harvestW float64) {
	capMAh := sp.Battery.CapacityMAh
	if wr.usb == "bank" {
		capMAh += wr.bankMAh
	}
	if capMAh <= 0 {
		return 0, panelW(sp, n, wr.day.Add(time.Duration(nowMs)*time.Millisecond))
	}
	soc = 1
	const step = 10 * 60 * 1000.0
	for t := 0.0; t < nowMs; t += step {
		dt := math.Min(step, nowMs-t)
		at := wr.day.Add(time.Duration(t) * time.Millisecond)
		inMA := panelW(sp, n, at) / math.Max(sp.Battery.VoltageAt(soc), 0.1) * 1000
		if wr.usb == "adapter" || wr.usb == "computer" {
			inMA += usbChargeMA
		}
		soc = math.Max(0, math.Min(1, soc+(inMA-avgMA)*dt/3.6e6/capMAh))
	}
	return soc, panelW(sp, n, wr.day.Add(time.Duration(nowMs)*time.Millisecond))
}

// panelW is the panel's output at one moment: measured light when the year
// has been fetched, the stated month's cloud when it has not.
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
		return sp.Panel.HarvestFromGHIW(sun, day, sp.Hours[(day-1)*24+at.Hour()].GHIWM2)
	}
	cloud, _ := session.StatedWeather()
	return sp.Panel.HarvestW(sun, cloud[int(at.Month())-1])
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
		"panel":   panel, "usb": usb, "bank_mah": wr.bankMAh,
		"day": wr.day.Format("2006-01-02"), "weather": wr.weather, "lat": sp.Lat, "lon": sp.Lon,
		"tx_ms": l.TxMs, "rx_ms": l.RxMs, "listen_ms": l.ListenMs,
		"avg_ma": l.AvgMA, "mah_per_day": l.MAhPerDay,
		"soc": l.SoC, "harvest_w": l.HarvestW, "flat": l.Flat, "volts": volts(sp, l),
	}
}

// volts is the pack's terminal voltage at its charge now, which is what a
// board's battery ADC reads; none without a pack.
func volts(sp session.Supply, l ledger) float64 {
	if sp.Battery.CapacityMAh <= 0 {
		return 0
	}
	return math.Round(sp.Battery.VoltageAt(l.SoC)*1000) / 1000
}

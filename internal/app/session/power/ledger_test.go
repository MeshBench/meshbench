package power

import (
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/mesh/energy"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// A 2,000 mAh cell with no panel, drawing 20 mA, is empty after 100 hours;
// at 50 hours it is about half; on a USB adapter it never leaves full.
func TestTheBatteryDrainsOnTheRunsClockAndUSBKeepsItFull(t *testing.T) {
	sp := session.Supply{Battery: energy.Battery{Chemistry: energy.LiIon, CapacityMAh: 2000, Cells: 1, CutoffV: 3.3}, NoPanel: true}
	n := scenario.Node{Name: "R", Position: scenario.LatLon{Lat: 56.2, Lon: -3.2}}
	wr := &wiring{day: time.Date(2025, 12, 21, 0, 0, 0, 0, time.UTC)}
	half := run(sp, wr, n, 50*3600*1000, 20).SoC
	if half < 0.45 || half > 0.55 {
		t.Fatalf("after 50 h at 20 mA: %.2f of charge, want about half", half)
	}
	if empty := run(sp, wr, n, 120*3600*1000, 20).SoC; !sp.Battery.Dead(empty) {
		t.Fatalf("after 120 h at 20 mA: %.2f of charge and not flat", empty)
	}
	wr.usb = "adapter"
	if full := run(sp, wr, n, 120*3600*1000, 20).SoC; full != 1 {
		t.Fatalf("on a USB adapter: %.2f of charge, want full", full)
	}
}

// With no battery a panel powers the board only while the sun covers its
// draw: running at a June noon, flat at midnight, and never flat on mains.
func TestWithNoBatteryTheNodeRunsOnlyOnTheSun(t *testing.T) {
	n := scenario.Node{Position: scenario.LatLon{Lat: 56.2, Lon: -3.2}}
	sp := session.Supply{Panel: energy.Panel{PeakW: 6, TiltDeg: 40, AzimuthDeg: 180, ChargeEfficiency: 0.75}}
	noon := time.Date(2025, 6, 21, 0, 0, 0, 0, time.UTC)
	wr := &wiring{day: noon}
	at := func(h float64) ledger {
		var l ledger
		l.AvgMA = 14
		f := run(sp, wr, n, h*3600*1000, l.AvgMA)
		l.SoC, l.HarvestW = f.SoC, f.HarvestW
		l.Flat = flat(sp, wr, l)
		return l
	}
	if l := at(12); l.Flat {
		t.Fatalf("June noon, %.2f W in: flat", l.HarvestW)
	}
	if l := at(0.5); !l.Flat {
		t.Fatalf("half past midnight, %.2f W in: not flat", l.HarvestW)
	}
	if v := volts(sp, at(12)); v != 0 {
		t.Fatalf("no battery reads %.2f V", v)
	}
	wr.usb = "adapter"
	if l := at(0.5); l.Flat {
		t.Fatal("on a USB adapter at night: flat")
	}
}

// A panel facing south at midday in June gives power; the same panel at
// midnight gives none, and so does no panel.
func TestThePanelFollowsTheSunOnTheChosenDay(t *testing.T) {
	n := scenario.Node{Position: scenario.LatLon{Lat: 56.2, Lon: -3.2}}
	sp := session.Supply{Panel: energy.Panel{PeakW: 10, TiltDeg: 40, AzimuthDeg: 180}}
	noon := time.Date(2025, 6, 21, 12, 0, 0, 0, time.UTC)
	if w := panelW(sp, n, noon); w <= 1 {
		t.Fatalf("June noon: %.2f W from a 10 W panel", w)
	}
	if w := panelW(sp, n, noon.Add(12*time.Hour)); w != 0 {
		t.Fatalf("midnight: %.2f W", w)
	}
	sp.NoPanel = true
	if w := panelW(sp, n, noon); w != 0 {
		t.Fatalf("no panel: %.2f W", w)
	}
}

// Swapping the stated four-cell LiFePO4 pack for one Li-ion cell must move the
// cut-off with it, or a full cell reads as flat.
func TestANewPackTakesItsOwnCutoff(t *testing.T) {
	b := energy.Battery{Chemistry: energy.LiFePO4, CapacityMAh: 20000, Cells: 4, CutoffV: 10}
	if _, err := applyBattery(map[string]any{"battery": "li-ion", "cells": 1.0}, &b); err != nil {
		t.Fatal(err)
	}
	if b.Dead(1) {
		t.Fatalf("a full one-cell Li-ion reads flat against a %.1f V cut-off", b.CutoffV)
	}
}

// An MPPT controller in place of the board's own charger keeps more of the
// same panel's output, and an efficiency outside (0, 1] is refused.
func TestAnMPPTControllerChargesMoreFromTheSamePanel(t *testing.T) {
	n := scenario.Node{Position: scenario.LatLon{Lat: 56.2, Lon: -3.2}}
	sp := session.Supply{Panel: energy.Panel{PeakW: 5, TiltDeg: 40, AzimuthDeg: 180, SoilingFactor: 0.9, ChargeEfficiency: 0.75}}
	noon := time.Date(2025, 6, 21, 12, 0, 0, 0, time.UTC)
	own := panelW(sp, n, noon)
	if _, err := applyCharger(map[string]any{"charge_efficiency": 0.95}, &sp); err != nil {
		t.Fatal(err)
	}
	if mppt := panelW(sp, n, noon); mppt <= own {
		t.Fatalf("MPPT gave %.2f W against the board charger's %.2f W", mppt, own)
	}
	if _, err := applyCharger(map[string]any{"charge_efficiency": 1.5}, &sp); err == nil {
		t.Fatal("an efficiency of 1.5 was accepted")
	}
}

// A run that starts at 22:00 has the night's sun at its zero, and a later day
// keeps that start time.
func TestTheRunsStartTimeMovesTheSun(t *testing.T) {
	wr := &wiring{day: time.Date(2025, 6, 21, 0, 0, 0, 0, time.UTC)}
	if _, err := applyWiring(map[string]any{"start": "12:30"}, wr); err != nil {
		t.Fatal(err)
	}
	if _, err := applyWiring(map[string]any{"day": "2025-06-20"}, wr); err != nil {
		t.Fatal(err)
	}
	if got := wr.day.Format("2006-01-02 15:04"); got != "2025-06-20 12:30" {
		t.Fatalf("run starts %s, want 2025-06-20 12:30", got)
	}
	if _, err := applyWiring(map[string]any{"start": "24:10"}, wr); err == nil {
		t.Fatal("24:10 taken as a start time")
	}
}

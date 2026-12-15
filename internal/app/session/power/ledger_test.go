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
	half, _ := charge(sp, wr, n, 50*3600*1000, 20)
	if half < 0.45 || half > 0.55 {
		t.Fatalf("after 50 h at 20 mA: %.2f of charge, want about half", half)
	}
	if empty, _ := charge(sp, wr, n, 120*3600*1000, 20); !sp.Battery.Dead(empty) {
		t.Fatalf("after 120 h at 20 mA: %.2f of charge and not flat", empty)
	}
	wr.usb = "adapter"
	if full, _ := charge(sp, wr, n, 120*3600*1000, 20); full != 1 {
		t.Fatalf("on a USB adapter: %.2f of charge, want full", full)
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

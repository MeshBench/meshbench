// The boards a node can be run on, said in the terms somebody choosing one
// needs: what it shows, what can be pressed, whether its power is measured,
// and what it will take for a battery and a panel.
package session

import (
	"github.com/MeshBench/meshbench/internal/app/resource"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/state"
	hw "github.com/MeshBench/meshbench/internal/firmware/board"
)

func registerBoardProfiles(st *state.Store) {
	st.Handle("board.profiles", func(_ *state.World, _ any) (any, error) {
		ok, _ := hw.EmulatableBoards()
		out := make([]map[string]any, 0, len(ok))
		for _, b := range ok {
			out = append(out, boardProfile(b))
		}
		return map[string]any{"boards": out, "mppt_efficiency": hw.MPPTEfficiency}, nil
	})
}

func boardProfile(b hw.Board) map[string]any {
	p := map[string]any{
		"board": b.Name, "vendor": b.Vendor, "mcu": b.MCU,
		// Measured where the emulator reports the processor's work, which is
		// Renode's nRF52 boards today; the rest are priced from airtime.
		"power_measured": b.Renode != nil,
		// The emulator tools this board needs and this machine has not got,
		// so the choice can say so beside itself rather than in a start
		// error after it has been made.
		"missing_tools": missingOrNone(boardToolCount(b.Name)),
		"battery": map[string]any{"chemistry": string(b.Battery.Chemistry),
			"capacity_mah": b.Battery.CapacityMAh, "cells": b.Battery.Cells},
		"charge_efficiency": b.Panel.ChargeEfficiency,
	}
	var lamps, buttons []string
	var pins []int
	if h := b.Hardware; h != nil {
		if s := h.Screen; s != nil {
			p["screen"] = s.Ink.String()
		}
		for _, part := range h.PartsOfKind(hw.Lamp) {
			lamps = append(lamps, part.Name)
		}
		for _, part := range h.PartsOfKind(hw.Button) {
			buttons, pins = append(buttons, part.Name), append(pins, part.Pin)
		}
	}
	p["lamps"], p["buttons"], p["button_pins"] = lamps, buttons, pins
	// The four pins a trackball turns, as up, down, left and right on screen.
	if balls := b.Hardware.PartsOfKind(hw.Ball); len(balls) > 0 {
		p["ball"] = balls[0].Pins
	}
	p["bootloader"], p["no_blank"] = usualBootloader(b), ""
	if err := canBlank(b); err != nil {
		p["no_blank"] = err.Error()
	}
	p["touch"] = len(b.Hardware.PartsOfKind(hw.Touch)) > 0
	p["keyboard"] = len(b.Hardware.PartsOfKind(hw.Keys)) > 0
	p["what"] = boardWhat(b, lamps)
	p["wiring"] = boardWiring(b)
	if s := b.Supply; s != nil {
		p["supply"] = map[string]any{"slots": s.Slots, "holder": s.Holder,
			"parallel": s.Parallel, "solar": s.Solar, "solar_max_v": s.SolarMaxV}
	}
	return p
}

// usualBootloader is where a board's bootloader comes from when a build names
// none: in an ESP32's image, the maker's file, or nowhere MeshBench knows, and
// then the firmware starts on its own.
func usualBootloader(b hw.Board) string {
	switch {
	case b.QEMU != nil:
		return "image"
	case resource.KnowsBootloader(b.Name):
		return "maker"
	}
	return "none"
}

// boardWhat is one line for a picker: the processor, then what it shows.
func boardWhat(b hw.Board, lamps []string) string {
	shows := "no screen"
	switch {
	case b.Hardware != nil && b.Hardware.Screen != nil:
		shows = b.Hardware.Screen.Ink.String() + " screen"
	case len(lamps) > 0:
		shows = "LEDs only"
	}
	return strings.Join([]string{b.MCU, shows}, " · ")
}

// missingOrNone is missingTools, as an empty list rather than nil, so the
// field is always there to read.
func missingOrNone(needed map[string]int) []string {
	if m := missingTools(needed); m != nil {
		return m
	}
	return []string{}
}

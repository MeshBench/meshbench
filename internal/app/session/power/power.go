package power

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/mesh/energy"
	"github.com/MeshBench/meshbench/internal/world/scenario"
	"github.com/MeshBench/meshbench/internal/world/weather"
)

// wiring is what a node is plugged into beyond the battery and panel the
// year model already knows: a USB source, and which real day the run is.
type wiring struct {
	// set is whether node.power has changed anything on this node. Only a
	// node set so can go flat or count in a battery check: a wiring is also
	// made, with defaults, when a node's readings are only looked at, and a
	// run must not turn out differently for having been looked at.
	set bool
	// offFlat is a node whose firmware the power domain took down when it
	// went flat, and has not yet brought back.
	offFlat bool
	usb     string // "", "adapter", "computer", "bank" or "bench"
	bankMAh float64
	// startSoC and startMs are the charge the pack was last set to, and when
	// in the run: it is full at the start unless set.
	startSoC *float64
	startMs  float64
	// noCable is a board whose USB console cable has been pulled out.
	noCable bool
	// powerOn is a battery just fitted to a board with no USB: that is what
	// turns it on, so its firmware starts again on what the battery gives.
	powerOn bool
	// day is when the sun of this node's run starts, where a caller gave the
	// node one of its own; zero, it follows the bench's clock, which is clock.
	day   time.Time
	clock func(ms float64) time.Time
	// weather is "measured", "fetching", or why it fell back to the stated
	// months, said as it is shown.
	weather string
	// tried is the year last asked of the archive, so a failure is not
	// retried on every poll.
	tried int
	// hwBase is the hardware ledger's first report this run, so the boot is
	// not priced as though the node had been running.
	hwBase *session.HardwareSample
	// hwSpanMs is how long the hardware ledger has been measuring since
	// hwBase, the span its averages cover.
	hwSpanMs float64
}

// wiringOf is a node's wiring, made with the defaults on first use.
func wiringOf(s *session.Sim, wired map[string]*wiring, name string) *wiring {
	if wired[name] == nil {
		wired[name] = &wiring{clock: s.TimeAt, weather: "average months: no real day fetched yet"}
	}
	return wired[name]
}

// measure is one node's power at this moment: the ledger, the draw by part,
// and whether that was measured from emulated hardware or estimated from time
// on air.
func measure(s *session.Sim, w *state.World, n scenario.Node, sp session.Supply, wr *wiring) (ledger, map[string]any, string) {
	l := ledgerFor(w, n, sp, wr)
	if d, mcu, ok := hardwareDraw(s, n.Name, wr); ok {
		l.hardware(d, sp, wr, n, w.NowMs)
		return l, drawAnswer(d, mcu, wr.hwBase.Power.DCDC), "hardware"
	}
	return l, drawAnswer(l.Est, estimateMCU.Name, true), "airtime"
}

// mains is whether the node is on a supply that never runs out: a USB
// adapter, a computer's port, or the bench supply a breadboard node with
// nothing wired to it runs on.
func (wr *wiring) mains() bool {
	return wr.usb == "adapter" || wr.usb == "computer" || wr.usb == "bench"
}

// weatherDone carries a fetched year back onto the store's goroutine.
type weatherDone struct {
	node     string
	year     int
	lat, lon float64
	hours    []energy.Hour
	err      error
}

func registerPower(st *state.Store, s *session.Sim) {
	wired := map[string]*wiring{}
	archive := weather.Archive{}

	st.Handle("node.power", func(w *state.World, p any) (any, error) {
		name := session.PrimaryString(p, "node")
		idx := -1
		for i, n := range s.Nodes() {
			if n.Name == name {
				idx = i
			}
		}
		if idx < 0 {
			return nil, session.NoSuchNode(name)
		}
		n := s.Nodes()[idx]
		wr := wiringOf(s, wired, name)
		sp := s.Supply(name)
		changed, err := apply(p, &sp, wr)
		if err != nil {
			return nil, err
		}
		charged, err := applyCharge(p, wr, float64(w.NowMs))
		if err != nil {
			return nil, err
		}
		if changed || charged {
			s.SetSupply(name, sp)
			wr.powerOn = wr.powerOn || !wr.set && wr.noCable && !wr.mains()
			wr.set = true
		}
		// A real day wants its year of weather; fetch it once, off the store.
		if year := wr.sunAt(0).Year(); !sp.NoPanel && sp.WeatherYear != year && wr.tried != year {
			wr.weather, wr.tried = "fetching", year
			lat, lon := sp.Where(n)
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
				defer cancel()
				hs, err := archive.Year(ctx, lat, lon, year)
				_, _ = st.Do(context.Background(), "power.weather", weatherDone{node: name, year: year, lat: lat, lon: lon, hours: hs, err: err})
			}()
		}
		l, draw, by := measure(s, w, n, sp, wr)
		if changed || charged {
			feedBoard(s, n, sp, wr, l)
		}
		out := answer(n.Name, sp, wr, l)
		out["measured_by"], out["draw"] = by, draw
		out["off_flat"], out["switched_off"] = wr.offFlat, s.SwitchedOff(n.Name)
		return out, nil
	})
	s.AddChannels(func(w *state.World, n scenario.Node) []session.Reading {
		return append(channels(s, w, n, wiringOf(s, wired, n.Name)), append(boardChannels(s, n), storageChannels(s, n)...)...)
	})

	s.AddStepHook(flatness(s, wired))

	s.AnswerAssertion("battery", func(w *state.World, a state.Assertion) (bool, string, string) {
		return batteryCheck(s, wired, w, a)
	})

	// A year on the node's own battery and panel: at a duty cycle the caller
	// names, or - named none - at the draw this run measured for it, which
	// is how the bench's comparison runs two firmwares through one site.
	st.Handle("power.year", func(w *state.World, p any) (any, error) {
		name := session.PrimaryString(p, "node")
		for _, n := range s.Nodes() {
			if n.Name != name {
				continue
			}
			return yearAt(s, w, n, wiringOf(s, wired, name), p)
		}
		return nil, session.NoSuchNode(name)
	})

	st.HandleInternal("power.weather", func(w *state.World, p any) (any, error) {
		d, ok := p.(weatherDone)
		if !ok {
			return nil, session.WrongCallback("power.weather")
		}
		wr := wired[d.node]
		if wr == nil || !stillWanted(s, d, wr) {
			// Asked for a place or a year the node has since left: putting it
			// on now would run the new square on the old one's light, and mark
			// the year fetched so the right one never is.
			return nil, nil
		}
		if d.err != nil {
			// Said in the status line too: a run on the average months that
			// looks like a run on a real day is the mistake to prevent.
			wr.weather = "average months: " + d.err.Error()
			w.Say(fmt.Sprintf("%s: no measured weather (%v); using the average months", d.node, d.err))
			return nil, nil //nolint:nilerr // a failed fetch falls back and says so; it is not this verb failing
		}
		sp := s.Supply(d.node)
		sp.Hours, sp.WeatherYear = d.hours, d.year
		s.SetSupply(d.node, sp)
		wr.weather = "measured"
		w.Say(fmt.Sprintf("%s: measured weather for %d at its square", d.node, d.year))
		return nil, nil
	})
}

// sunAt is the day and hour whose measured light a moment of the run has. A
// date the archive has not reached has the same day of the last whole year it
// holds.
func (wr *wiring) sunAt(ms float64) time.Time {
	if !wr.day.IsZero() {
		return wr.day.Add(time.Duration(ms) * time.Millisecond)
	}
	at := wr.clock(ms)
	if last := weather.LatestFullYear(time.Now()); at.Year() > last {
		day := at.Day()
		if at.Month() == time.February && day == 29 {
			day = 28
		}
		at = time.Date(last, at.Month(), day, at.Hour(), at.Minute(), at.Second(), 0, time.UTC)
	}
	return at
}

// stillWanted is whether a fetched year is still the one the node needs: the
// same node, at the same square, on a day in that year.
func stillWanted(s *session.Sim, d weatherDone, wr *wiring) bool {
	if wr.sunAt(0).Year() != d.year {
		return false
	}
	for _, n := range s.Nodes() {
		if n.Name == d.node {
			lat, lon := s.Supply(d.node).Where(n)
			return lat == d.lat && lon == d.lon
		}
	}
	return false
}

// apply sets whatever the call named and leaves the rest.
//
// A battery or panel put back after "none" starts from the default part:
// "none" is stored as an empty part, and setting only the capacity or the
// watts on that left a pack with no chemistry or cut-off, which never went
// flat, or a panel lying flat and facing north.
func apply(p any, sp *session.Supply, wr *wiring) (bool, error) {
	if v, ok := session.NamedNum(p, "capacity_mah"); ok && v > 0 && sp.NoBattery {
		sp.Battery = session.DefaultBattery()
	}
	if v, ok := session.NamedNum(p, "panel_w"); ok && v > 0 && sp.NoPanel {
		sp.Panel = session.DefaultPanel()
	}
	b, err := applyBattery(p, &sp.Battery)
	if err != nil {
		return false, err
	}
	if v, ok := session.NamedNum(p, "capacity_mah"); ok {
		sp.NoBattery = v == 0
	}
	pl, err := applyPlace(p, sp, wr)
	if err != nil {
		return false, err
	}
	w, err := applyWiring(p, wr)
	if err != nil {
		return false, err
	}
	c, err := applyCharger(p, sp)
	if err != nil {
		return false, err
	}
	return applyPanel(p, sp) || b || pl || w || c, nil
}

// applyCharger sets what the charger keeps of the panel's output: the board's
// own, or an MPPT controller put between them, which loses less.
func applyCharger(p any, sp *session.Supply) (bool, error) {
	v, ok := session.NamedNum(p, "charge_efficiency")
	if !ok {
		return false, nil
	}
	if v <= 0 || v > 1 {
		return false, fmt.Errorf("charge_efficiency %.2f: want above 0 and up to 1", v)
	}
	sp.Panel.ChargeEfficiency = v
	return true, nil
}

func applyBattery(p any, b *energy.Battery) (bool, error) {
	pack := false
	if v, ok := session.StringField(p, "battery"); ok && v != "" {
		switch c := energy.Chemistry(strings.ToLower(v)); c {
		case energy.LiIon, energy.LiFePO4, energy.Alkaline:
			b.Chemistry, pack = c, true
		default:
			return false, fmt.Errorf("battery %q: want li-ion, lifepo4 or alkaline", v)
		}
	}
	if v, ok := session.NamedNum(p, "cells"); ok && v >= 1 {
		b.Cells, pack = int(v), true
	}
	changed := pack
	// Zero is no battery at all: a panel straight into the board, which runs
	// only while the sun covers what it draws.
	if v, ok := session.NamedNum(p, "capacity_mah"); ok && v >= 0 {
		b.CapacityMAh, changed = v, true
	}
	if v, ok := session.NamedNum(p, "cutoff_v"); ok && v > 0 {
		b.CutoffV, changed = v, true
	} else if pack {
		// A new chemistry or cell count with the old cut-off reads a
		// one-cell pack as flat against a four-cell floor.
		b.CutoffV = b.EmptyV()
	}
	return changed, nil
}

func applyPanel(p any, sp *session.Supply) bool {
	changed := false
	if v, ok := session.NamedNum(p, "panel_w"); ok {
		sp.Panel.PeakW, sp.NoPanel, changed = v, v <= 0, true
	}
	if v, ok := session.NamedNum(p, "tilt_deg"); ok {
		sp.Panel.TiltDeg, changed = max(0, min(90, v)), true
	}
	if v, ok := session.NamedNum(p, "facing_deg"); ok {
		sp.Panel.AzimuthDeg, changed = mod360(v), true
	}
	return changed
}

// applyCharge sets the pack's charge at this moment, which is also what a new
// run starts from.
func applyCharge(p any, wr *wiring, nowMs float64) (bool, error) {
	v, ok := session.NamedNum(p, "charge_pct")
	if !ok {
		return false, nil
	}
	if v < 0 || v > 100 {
		return false, fmt.Errorf("charge_pct %.1f: want 0 to 100", v)
	}
	soc := v / 100
	wr.startSoC, wr.startMs = &soc, nowMs
	return true, nil
}

func applyWiring(p any, wr *wiring) (bool, error) {
	changed := false
	if v, ok := session.StringField(p, "usb"); ok {
		switch v {
		case "", "none", "adapter", "computer", "bank", "bench":
			wr.usb, changed = strings.TrimPrefix(v, "none"), true
		default:
			return false, fmt.Errorf("usb %q: want none, adapter, computer, bank or bench", v)
		}
	}
	if v, ok := session.StringField(p, "console_cable"); ok {
		switch v {
		case "in", "out":
			wr.noCable, changed = v == "out", true
		default:
			return false, fmt.Errorf("console_cable %q: want in or out", v)
		}
	}
	if v, ok := session.NamedNum(p, "bank_mah"); ok && v >= 0 {
		wr.bankMAh, changed = v, true
	}
	if v, ok := session.StringField(p, "day"); ok && v != "" {
		d, err := time.Parse("2006-01-02", v)
		if err != nil {
			return false, fmt.Errorf("day %q: want YYYY-MM-DD", v)
		}
		if last := weather.LatestFullYear(time.Now()); d.Year() > last {
			return false, fmt.Errorf("day %s: the weather archive holds whole years up to %d", v, last)
		}
		wr.day, changed = d.Add(wr.sunAt(0).Sub(dateOf(wr.sunAt(0)))), true
	}
	if v, ok := session.StringField(p, "start"); ok && v != "" {
		var h, m int
		if n, _ := fmt.Sscanf(v, "%d:%d", &h, &m); n != 2 || h < 0 || h > 23 || m < 0 || m > 59 {
			return false, fmt.Errorf("start %q: want a time of day like 22:00", v)
		}
		wr.day, changed = dateOf(wr.sunAt(0)).Add(time.Duration(h)*time.Hour+time.Duration(m)*time.Minute), true
	}
	return changed, nil
}

// dateOf is the midnight UTC that starts t's day. wr.day is that midnight
// plus the run's start time, so a run that starts at 22:00 has the sun of
// 22:00 at its zero.
func dateOf(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// applyPlace sets where the panel stands, when the call names a place.
func applyPlace(p any, sp *session.Supply, wr *wiring) (bool, error) {
	changed := false
	lat, okLat := session.NamedNum(p, "lat")
	lon, okLon := session.NamedNum(p, "lon")
	if okLat != okLon {
		return false, fmt.Errorf("a place needs both lat and lon")
	}
	if okLat {
		if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
			return false, fmt.Errorf("%.4f, %.4f is not a place on Earth", lat, lon)
		}
		// Moving the panel moves its weather: the fetched year was for the
		// old square.
		sp.Lat, sp.Lon, sp.Hours, sp.WeatherYear, wr.tried, changed = lat, lon, nil, 0, 0, true
	}
	return changed, nil
}

func mod360(v float64) float64 {
	for v < 0 {
		v += 360
	}
	for v >= 360 {
		v -= 360
	}
	return v
}

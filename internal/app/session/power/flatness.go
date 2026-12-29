package power

import (
	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// recoverSoC is the charge a flat node's pack must get back to before its
// firmware starts again, so a node at the cut-off does not flicker on and off
// with every passing cloud.
const recoverSoC = 0.2

// flatness takes a node with no power left off the air, as the real board
// would go, and brings it back: with a pack once it is back to recoverSoC,
// with none as soon as it has power again. Checked once a second of the run's
// time, on the run's clock, so a script sees nodes go flat exactly as the
// window does.
func flatness(s *session.Sim, wired map[string]*wiring) func(w *state.World) {
	var lastMs uint32
	return func(w *state.World) {
		if w.NowMs < lastMs {
			lastMs = 0
			for _, wr := range wired {
				wr.offFlat, wr.startMs = false, 0
			}
		}
		if w.NowMs-lastMs < 1000 {
			return
		}
		lastMs = w.NowMs
		noteFirstReports(s, wired, s.Nodes(), s.HardwareSample)
		for _, n := range s.Nodes() {
			wr, ok := wired[n.Name]
			if !ok || !wr.set || !n.Kind.RunsFirmware() {
				continue
			}
			sp := s.Supply(n.Name)
			l, _, _ := measure(s, w, n, sp, wr)
			feedBoard(s, n, sp, wr, l)
			if wr.powerOn && w.Playing {
				if s.StopFirmware(w, n.Name, "a battery was fitted") != nil ||
					s.StartFirmware(w, n.Name, "it is on its battery") != nil {
					continue
				}
				wr.powerOn = false
			}
			switch {
			case l.Flat && !wr.offFlat && w.Playing:
				if s.StopFirmware(w, n.Name, "its power ran out") == nil {
					wr.offFlat = true
				}
			case wr.offFlat && !l.Flat && (sp.NoBattery || l.SoC >= recoverSoC):
				if s.StartFirmware(w, n.Name, "it has power again") == nil {
					wr.offFlat = false
				}
			}
		}
	}
}

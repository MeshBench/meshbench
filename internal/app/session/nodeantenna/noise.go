package nodeantenna

import (
	"fmt"
	"math"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/study/linkbudget"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// mostSiteNoiseDB is past the worst a mast shared with transmitters does.
const mostSiteNoiseDB = 80

// registerNoise is how noisy the place a node stands in is: read with only a
// node named, and set to the noise floor that node reports.
func registerNoise(st *state.Store, s *session.Sim) {
	st.Handle("node.noise", func(w *state.World, p any) (any, error) {
		name, _ := session.StringField(p, "node")
		if name == "" {
			return nil, session.BadParams("node.noise needs a node")
		}
		i, ok := s.NodeIndex(name)
		if !ok {
			return nil, session.NoSuchNode(name)
		}
		n := s.Nodes()[i]
		if n.Kind == scenario.Emitter {
			return nil, session.BadParams("%s is an interference source, and hears nothing", name)
		}
		was, quiet := noiseFloors(n)
		floor, err := session.NamedNumInRange("node.noise", "floor_dbm", p, was, math.Floor(quiet), quiet+mostSiteNoiseDB)
		if err != nil {
			return nil, err
		}
		if floor == was {
			return describeNoise(n), nil
		}
		n.SiteNoiseDB = max(0, floor-quiet)
		nodes := append([]scenario.Node(nil), s.Nodes()...)
		nodes[i] = n
		commit(st, s, w, nodes)
		w.Say(fmt.Sprintf("%s has a noise floor of %.0f dBm, %.0f dB above a quiet place", name, max(floor, quiet), n.SiteNoiseDB))
		return describeNoise(n), nil
	})
}

// noiseFloors is the noise floor of a node where it stands, and in a place with
// no noise of its own, to a tenth of a decibel.
func noiseFloors(n scenario.Node) (here, quiet float64) {
	here = linkbudget.NoiseFloorDBm(n)
	return math.Round(here*10) / 10, math.Round((here-n.SiteNoiseDB)*10) / 10
}

func describeNoise(n scenario.Node) map[string]any {
	here, quiet := noiseFloors(n)
	return map[string]any{"node": n.Name, "floor_dbm": here, "quiet_dbm": quiet}
}

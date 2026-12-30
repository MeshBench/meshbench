package board

import (
	"fmt"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
)

// wearSettles is how long a board runs before its wear is projected. Its first
// start formats storage and writes its settings, which says nothing about a
// day's use.
const wearSettles = 10 * time.Minute

// registerBoardWear: how many erases the board's flash has had, against how
// many it is rated for.
func registerBoardWear(st *state.Store, s *session.Sim) {
	st.Handle("board.wear", func(_ *state.World, p any) (any, error) {
		name, _ := session.StringField(p, "node")
		if name == "" {
			return nil, fmt.Errorf("board.wear needs a node")
		}
		eng := s.LiveEngine()
		if eng == nil {
			return nil, session.ErrNoSimulation
		}
		if n, ok := eng.NodeByName(name); !ok || n.Firmware == nil {
			return nil, fmt.Errorf("%s is not running", name)
		}
		worn, ms := s.BoardWear(name)
		chips := make([]map[string]any, 0, len(worn))
		for _, c := range worn {
			chips = append(chips, map[string]any{"chip": c.Key, "label": c.Label, "busiest": c.Busiest, "at": c.At,
				"this_run": c.Run, "total": c.Total, "sectors": c.Worn, "rated": c.Rated,
				"days_left": daysLeft(c, time.Duration(ms)*time.Millisecond)})
		}
		return map[string]any{"node": name, "chips": chips, "ran_s": ms / 1000}, nil
	})
}

// daysLeft is how many days of what this run has done the busiest sector has
// left, or nil when the run is too short or has not touched it.
func daysLeft(c firmware.Wear, ran time.Duration) any {
	if ran < wearSettles || c.Run == 0 {
		return nil
	}
	left := float64(c.Rated) - float64(c.Busiest)
	return max(0, left/float64(c.Run)*ran.Hours()/24)
}

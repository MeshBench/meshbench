package session

import (
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/state"
)

const (
	// defaultKeepEvents is about 1 GB, and a day of a busy network of 56.
	defaultKeepEvents = 2_000_000
	// minKeepEvents leaves enough for the timeline and an open packet.
	minKeepEvents = 10_000
)

// keepEvents is how many of a run's newest events are kept; zero is all.
func (s *Sim) keepEvents() int {
	if s.prefs.KeepEvents == nil {
		return defaultKeepEvents
	}
	return *s.prefs.KeepEvents
}

func registerKeepEvents(st *state.Store, s *Sim) {
	st.Handle("events.keep", func(w *state.World, p any) (any, error) {
		v, asked, err := NumAsked("events.keep", "count", p)
		if err != nil {
			return nil, err
		}
		if asked {
			n := int(v)
			if n != 0 && n < minKeepEvents || float64(n) != v {
				return nil, badParams("events.keep: count is a whole number, %d or more, or 0 for every event", minKeepEvents)
			}
			s.prefs.KeepEvents = &n
			_ = s.savePrefs(w)
			if s.eng != nil {
				s.eng.SetKeepEvents(n)
			}
			if n == 0 {
				w.Say("keeping every event of a run")
			} else {
				w.Say(fmt.Sprintf("keeping the newest %d events of a run", n))
			}
		}
		out := map[string]any{"count": s.keepEvents(), "kept": 0, "dropped": 0}
		if s.eng != nil {
			gone := s.eng.EventsDropped()
			out["dropped"], out["kept"] = gone, s.eng.EventCount()-gone
		}
		return out, nil
	})
}

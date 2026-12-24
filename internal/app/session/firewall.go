package session

import (
	"context"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/diag/firewall"
)

// registerFirewall adds the pair that says whether another device can get
// past this computer's firewall, and asks for it to be let past.
func registerFirewall(st *state.Store) {
	st.Handle("firewall.state", func(_ *state.World, _ any) (any, error) {
		return firewall.Read(), nil
	})
	st.Handle("firewall.allow", func(w *state.World, _ any) (any, error) {
		if !firewall.Read().Asks {
			return nil, firewall.Allow()
		}
		// Windows holds the call until its question is answered, and the
		// session has to go on meanwhile.
		go func() {
			said := ""
			if err := firewall.Allow(); err != nil {
				said = err.Error()
			}
			_, _ = st.Do(context.Background(), "firewall.asked", map[string]any{"said": said})
		}()
		w.Say("Windows asks for permission to let other devices reach MeshBench")
		return map[string]any{"asking": true}, nil
	})
	st.HandleInternal("firewall.asked", func(w *state.World, p any) (any, error) {
		said, _ := stringField(p, "said")
		if said == "" {
			said = "other devices can reach MeshBench now"
		}
		w.Say(said)
		return nil, nil
	})
}

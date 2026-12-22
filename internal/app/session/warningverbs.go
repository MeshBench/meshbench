package session

import "github.com/MeshBench/meshbench/internal/app/state"

func registerWarnings(st *state.Store) {
	st.Handle("warnings.list", func(w *state.World, _ any) (any, error) {
		return map[string]any{"warnings": append([]state.Warning{}, w.Warnings...)}, nil
	})
	st.Handle("warnings.dismiss", func(w *state.World, p any) (any, error) {
		id, err := numInRange("warnings.dismiss", "id", p, 0, 0, 1<<53)
		if err != nil {
			return nil, err
		}
		return map[string]any{"dismissed": w.Dismiss(uint64(id)), "left": len(w.Warnings)}, nil
	})
}

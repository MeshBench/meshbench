package experiment

import (
	"context"
	"os"
	"path/filepath"
	"sort"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// cellBuilds is the distinct firmware each role runs in this cell, once the arm
// has been written over the scenario. Version only; the file it resolves to and
// its size are filled in by resolveBuild once the attach has cached them.
func cellBuilds(nodes []scenario.Node, sweep session.SweepArm) []BuildRef {
	seen := map[string]bool{}
	var out []BuildRef
	for _, n := range nodes {
		if !n.Kind.RunsFirmware() {
			continue
		}
		n = session.WithFirmware(n, sweep)
		role := session.NodeRole(n)
		key := role + "@" + n.Firmware.Version
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, BuildRef{Role: role, Version: n.Firmware.Version})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Role != out[j].Role {
			return out[i].Role < out[j].Role
		}
		return out[i].Version < out[j].Version
	})
	return out
}

// resolveBuild fills in the file a build ref resolved to and its size. Best
// effort: a build that will not resolve is one the attach has already failed
// on, and that failure is in Err.
func resolveBuild(ctx context.Context, b *BuildRef) {
	path, err := firmware.Resolve(ctx, "", b.Role, b.Version, firmware.DefaultCacheDir())
	if err != nil {
		return
	}
	b.File = filepath.Base(path)
	if st, statErr := os.Stat(path); statErr == nil {
		b.Bytes = st.Size()
	}
}

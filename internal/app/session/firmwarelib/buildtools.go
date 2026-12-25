package firmwarelib

import (
	"context"
	"fmt"
	"slices"

	"github.com/MeshBench/meshbench/internal/app/resource"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

// buildTools is the compiler to build with, downloaded first where this
// computer has none: whoever asked for a build has asked for what it takes,
// and the page says how much that is before the press. It is empty where a
// meshcore-native checkout does the building.
func buildTools(ctx context.Context, st *state.Store, job string) (string, error) {
	if firmware.FindBuildScript() != "" {
		return "", nil
	}
	const name = "zig"
	tools := &resource.Toolchain{Dir: emulated.ToolsDir(), Find: emulated.FindTool}
	if zig, err := emulated.FindTool(name); err == nil && !slices.Contains(tools.Outdated(), name) {
		return zig, nil
	}
	err := tools.Fetch(ctx, name, "", func(done, total int64) {
		what := fmt.Sprintf("getting the build tools, once: %d of %d MB", done/1e6, total/1e6)
		if done >= total {
			what = "unpacking the build tools, once"
		}
		_, _ = st.Do(ctx, "job.progress", state.Job{ID: job, Done: int(done >> 10), Total: int(total >> 10), What: what})
	})
	if err != nil {
		return "", err
	}
	_, _ = st.Do(ctx, "resource.list", nil)
	return emulated.FindTool(name)
}

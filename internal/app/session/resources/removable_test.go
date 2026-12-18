package resources

import "testing"

// Remove is offered for what MeshBench downloaded, and for nothing it only
// found: an emulator named by a setting stayed "on disk" after Remove took
// the cache's copy, so the button looked broken.
func TestOnlyMeshBenchsOwnCopyIsRemovable(t *testing.T) {
	cache := "/home/a/.cache/meshbench"
	cases := []struct {
		state, path string
		want        bool
	}{
		{"on disk", "/home/a/.cache/meshbench/softdevice/s140-6.1.1", true},
		{"in use", "/home/a/.cache/meshbench/tools/qemu-system-xtensa", true},
		{"on disk", "/opt/renode/renode", false},
		{"on disk", "/home/a/.cache/meshbench-scratch/x", false},
		{"on disk", cache, false},
		{"available", "", false},
	}
	for _, c := range cases {
		if got := removable(c.state, c.path, cache); got != c.want {
			t.Errorf("%s at %q: removable %v, want %v", c.state, c.path, got, c.want)
		}
	}
}

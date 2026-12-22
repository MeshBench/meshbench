package resources

import (
	"slices"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/resource"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// Each download names the boards it is for, which is what the page filters by.
func TestADownloadNamesTheBoardsItIsFor(t *testing.T) {
	uses := func(kind resource.Kind, name string) []string {
		return boardsUsing(state.ResourceRow{Kind: string(kind), Name: name})
	}
	if got := uses(resource.BootloaderKind, "Heltec_t114"); !slices.Equal(got, []string{"Heltec_t114"}) {
		t.Errorf("a T114 bootloader is for %v", got)
	}
	sd := uses(resource.SoftDeviceKind, "s140")
	if !slices.Contains(sd, "RAK_4631") || slices.Contains(sd, "Heltec_v3") {
		t.Errorf("a SoftDevice is for %v", sd)
	}
	if got := uses(resource.Kind("terrain"), "map"); got == nil || len(got) != 0 {
		t.Errorf("the map is for %v, want an empty list", got)
	}
}

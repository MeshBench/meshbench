package session

import (
	"context"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/fakenative"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// Play brought a node up while its build change was waiting for that start to
// finish, and the change then said it had failed: "R5 is already running". Up
// on the build asked for is done; up on the one before it is started again.
func TestANodeAlreadyUpOnItsNewBuildIsNotAFailure(t *testing.T) {
	t.Setenv(fakenative.EnvMode, fakenative.ModeAttach)
	t.Setenv(firmware.EnvNativeBinary, fakenative.Path())
	t.Setenv(firmware.EnvNodeFS, t.TempDir())
	ctx := context.Background()
	st, s := state.New(10), &Sim{gpuAsked: true}
	Register(st, s)
	n := repeaterNode("R5")
	n.Firmware = scenario.FirmwareRef{Version: "old"}
	s.build([]scenario.Node{n}, 869.618)
	t.Cleanup(s.Close)
	if err := s.eng.AttachNative(ctx, 1); err != nil {
		t.Fatal(err)
	}
	en, _ := s.eng.NodeByName("R5")
	first := s.eng.FirmwareOf(en)
	if err := s.bringUpOn(ctx, s.eng, "R5", 1); err != nil || s.eng.FirmwareOf(en) != first {
		t.Fatalf("a node already on its build was restarted or refused: %v", err)
	}
	s.eng.PinFirmware("R5", "new")
	if err := s.bringUpOn(ctx, s.eng, "R5", 1); err != nil {
		t.Fatal(err)
	}
	if with, ok := s.eng.StartedWith(en); !ok || with.Version != "new" || s.eng.FirmwareOf(en) == first {
		t.Errorf("a node up on the old build was left there: %+v %v", with, ok)
	}
}

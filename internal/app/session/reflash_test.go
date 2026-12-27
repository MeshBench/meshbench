package session

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

// Choosing a board starts it, and choosing its build two seconds later landed
// in the middle of that boot: the node came up on the first build, was said to
// run the second, and stayed on the first.
func TestABuildChosenDuringABootIsTheOneThatRuns(t *testing.T) {
	t.Setenv(fakenative.EnvMode, fakenative.ModeAttach)
	t.Setenv(firmware.EnvNativeBinary, fakenative.Path())
	t.Setenv(firmware.EnvNodeFS, t.TempDir())
	st, s := state.New(10), &Sim{gpuAsked: true}
	Register(st, s)
	n := repeaterNode("R5")
	n.Firmware = scenario.FirmwareRef{Version: "old"}
	s.build([]scenario.Node{n}, 869.618)
	t.Cleanup(s.Close)
	booted := make(chan error, 1)
	go func() { booted <- s.eng.AttachNative(t.Context(), 1) }()
	// Its log is made as its process is about to start.
	log := filepath.Join(firmware.NodeWorkDir("R5"), "stderr.log")
	for i := 0; i < 2000; i++ {
		if _, err := os.Stat(log); err == nil {
			break
		}
		time.Sleep(time.Millisecond)
	}
	s.eng.PinFirmware("R5", "new")
	if err := s.bringUpOn(t.Context(), s.eng, "R5", 1); err != nil {
		t.Fatal(err)
	}
	if err := <-booted; err != nil {
		t.Fatal(err)
	}
	en, _ := s.eng.NodeByName("R5")
	if with, up := s.eng.StartedWith(en); !up || with.Version != "new" {
		t.Errorf("runs %q, up %v", with.Version, up)
	}
}

// A start that brought the node up while the build change was still closing its
// old program left it marked as switched off: it sent, answered its console,
// and was never offered another message.
func TestANodeUpAfterItsBuildChangedIsNotLeftDeaf(t *testing.T) {
	t.Setenv(fakenative.EnvMode, fakenative.ModeAttach)
	t.Setenv(firmware.EnvNativeBinary, fakenative.Path())
	t.Setenv(firmware.EnvNodeFS, t.TempDir())
	st, s := state.New(10), &Sim{gpuAsked: true}
	Register(st, s)
	s.build([]scenario.Node{repeaterNode("R5")}, 869.618)
	t.Cleanup(s.Close)
	if err := s.eng.AttachNative(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	s.eng.KeepDown("R5", true)
	if err := s.bringUpOn(t.Context(), s.eng, "R5", 1); err != nil {
		t.Fatal(err)
	}
	if s.eng.IsKeptDown("R5") {
		t.Error("the node is running, and the engine still counts it as switched off")
	}
}

// A build chosen while the bench was still being put together lost its engine
// to the next part dropped, and the status line called that a failure.
func TestABuildChosenOnANetworkSinceReplacedIsNotCalledAFailure(t *testing.T) {
	t.Setenv(fakenative.EnvMode, fakenative.ModeAttach)
	t.Setenv(firmware.EnvNativeBinary, fakenative.Path())
	t.Setenv(firmware.EnvNodeFS, t.TempDir())
	st, s := state.New(10), &Sim{gpuAsked: true}
	Register(st, s)
	s.build([]scenario.Node{repeaterNode("West Lomond")}, 869.618)
	t.Cleanup(s.Close)
	go st.Run(t.Context())
	if err := s.eng.Close(); err != nil {
		t.Fatal(err)
	}
	if err := s.Reflash(t.Context(), st, "West Lomond", Build{Role: "simple_repeater", Version: "v1.18.0"}, 1); err != nil {
		t.Fatal(err)
	}
	said := ""
	for i := 0; i < 200 && !strings.Contains(said, "West Lomond"); i++ {
		time.Sleep(25 * time.Millisecond)
		said = st.Snapshot().Status
	}
	if strings.Contains(said, "failed") || !strings.Contains(said, "when it next starts") {
		t.Errorf("said %q", said)
	}
}

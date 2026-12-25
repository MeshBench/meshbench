package emulated

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// fakeQEMU is a script that refuses -icount options it does not know, the way
// QEMU does, knowing exact-io only when told to.
func fakeQEMU(t *testing.T, knowsExactIO bool) string {
	t.Helper()
	body := "#!/bin/sh\ncase \"$2\" in *exact-io*) exit 1;; esac\nexit 0\n"
	if knowsExactIO {
		body = "#!/bin/sh\nexit 0\n"
	}
	p := filepath.Join(t.TempDir(), "qemu-system-xtensa")
	if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestQEMULockstepFollowsTheBoardsSwitch(t *testing.T) {
	bin := fakeQEMU(t, false)
	t.Setenv(EnvRenodeLockstep, "0")
	var env []string
	if args := qemuLockstep(context.Background(), &env, bin, false); args != nil || env != nil {
		t.Fatalf("free running asked for %v %v", args, env)
	}
	t.Setenv(EnvRenodeLockstep, "1")
	args := qemuLockstep(context.Background(), &env, bin, false)
	if !slices.Equal(args, []string{"-icount", "shift=2,sleep=off"}) || !slices.Contains(env, "MESHBENCH_RADIO_LOCKSTEP=1") {
		t.Fatalf("in step: %v %v", args, env)
	}
}

// A QEMU that has exact-io gets it; the released one, which refuses it, does
// not, and still boots.
func TestQEMULockstepAsksForInexactIOOnlyWhereItIsKnown(t *testing.T) {
	t.Setenv(EnvRenodeLockstep, "1")
	var env []string
	if args := qemuLockstep(context.Background(), &env, fakeQEMU(t, true), false); !slices.Equal(args, []string{"-icount", "shift=2,sleep=off,exact-io=off"}) {
		t.Fatalf("args = %v", args)
	}
}

// Half speed is one more step of the shift: eight nanoseconds an instruction.
func TestHalfSpeedDoublesAnInstructionsTime(t *testing.T) {
	t.Setenv(EnvQEMUHalfSpeed, "1")
	if got := qemuShift(); got != qemuInsnShift+1 {
		t.Errorf("half speed shift %d, want %d", got, qemuInsnShift+1)
	}
	t.Setenv(EnvQEMUHalfSpeed, "0")
	if got := qemuShift(); got != qemuInsnShift {
		t.Errorf("full speed shift %d, want %d", got, qemuInsnShift)
	}
}

// A board waiting in its bootloader answers a flasher on this computer's time,
// whatever its firmware is held to once it has some.
func TestABoardInItsBootloaderRunsFree(t *testing.T) {
	t.Setenv(EnvRenodeLockstep, "1")
	var env []string
	if args := qemuLockstep(context.Background(), &env, fakeQEMU(t, true), true); args != nil || env != nil {
		t.Errorf("held to the run with %v and %v", args, env)
	}
}

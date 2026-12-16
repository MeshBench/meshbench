package emulated

import (
	"slices"
	"testing"
)

func TestQEMULockstepFollowsTheBoardsSwitch(t *testing.T) {
	t.Setenv(EnvRenodeLockstep, "0")
	var env []string
	if args := qemuLockstep(&env); args != nil || env != nil {
		t.Fatalf("free running asked for %v %v", args, env)
	}
	t.Setenv(EnvRenodeLockstep, "1")
	args := qemuLockstep(&env)
	if !slices.Equal(args, []string{"-icount", "shift=2,sleep=off"}) || !slices.Contains(env, "MESHBENCH_RADIO_LOCKSTEP=1") {
		t.Fatalf("in step: %v %v", args, env)
	}
}

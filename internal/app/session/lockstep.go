package session

import (
	"os"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

// registerLockstep is the switch between emulated boards held to the run's
// clock and boards left to keep this computer's time.
//
// Held, a board runs a millisecond of firmware for every millisecond of run, so
// its timers and the traffic reaching it agree at any speed, and the run goes
// as fast as the slowest board manages. Free, the run never waits for a board,
// and a board that falls behind sees its frames arrive early by its own clock:
// quicker, and a timing or power result from it is not one to trust.
//
// The choice is the machine's, like the GPU switch, and is read by a board as
// it starts, so a board already running keeps the clock it started with.
func registerLockstep(st *state.Store, s *Sim) {
	st.Handle("emu.lockstep", func(w *state.World, p any) (any, error) {
		if on, ok := boolField(p, "on"); ok {
			setLockstep(on)
			s.prefs.Lockstep = &on
			_ = s.savePrefs(w)
			if on {
				w.Say("emulated boards will keep in step with the run; boards already running change when they next start")
			} else {
				w.Say("emulated boards will run free of the run's clock - faster, but their timing and power are not to be trusted; boards already running change when they next start")
			}
		}
		return map[string]any{"on": lockstepOn()}, nil
	})
}

// setLockstep is the environment variable a board reads as it starts, which
// is also how a launch from the command line chooses.
func setLockstep(on bool) {
	v := "0"
	if on {
		v = "1"
	}
	_ = os.Setenv(emulated.EnvRenodeLockstep, v)
}

func lockstepOn() bool { return os.Getenv(emulated.EnvRenodeLockstep) == "1" }

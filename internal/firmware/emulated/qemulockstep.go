package emulated

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"time"
)

// qemuInsnShift is the virtual time an instruction takes under -icount, as a
// power of two in nanoseconds: 4 ns, so 250 million a second, near an ESP32's
// 240 MHz at about one instruction a clock.
const qemuInsnShift = 2

// EnvQEMUHalfSpeed runs an ESP32 held to the run at half its clock: 8 ns an
// instruction, 125 million a second. A MeshCore ESP32 never sleeps, so the
// emulator executes every instruction of every millisecond, and half as many
// is about twice as fast to run. The board reports the rate it ran at, and its
// power is priced against that rate, so a chip busy all the time still reads
// as busy all the time; what is slower is the firmware's own work, such as
// signing a packet, which takes twice as long as on the real chip.
const EnvQEMUHalfSpeed = "MESHBENCH_QEMU_HALF_SPEED"

// qemuShift is the -icount shift a board starts with.
func qemuShift() int {
	if os.Getenv(EnvQEMUHalfSpeed) == "1" {
		return qemuInsnShift + 1
	}
	return qemuInsnShift
}

// qemuLockstep holds an ESP32 to the engine's clock, the way Renode's boards
// are held. Under -icount QEMU's virtual clock is the instructions executed,
// and idle time is skipped rather than waited out (sleep=off), so the radio
// device can tick the chip on that clock and hold the CPU at each millisecond
// the engine has not yet granted. The same count is what the board's CPU load
// is measured from. Running free, neither: the CPU then runs on the host.
//
// exact-io=off, where the QEMU has it, lets a register read from the middle
// of a block see the count as of the block's start rather than re-running
// the block to end there: at most a microsecond out against a millisecond
// step, and MeshCore's loop polls the timer and the radio's pins on every
// pass, so it is a quarter of the time the board takes.
func qemuLockstep(ctx context.Context, env *[]string, bin string) []string {
	if os.Getenv(EnvRenodeLockstep) != "1" {
		return nil
	}
	*env = append(*env, "MESHBENCH_RADIO_LOCKSTEP=1")
	opt := fmt.Sprintf("shift=%d,sleep=off", qemuShift())
	if qemuTakes(ctx, bin, "-icount", opt+",exact-io=off") {
		opt += ",exact-io=off"
	}
	return []string{"-icount", opt}
}

var (
	takesMu sync.Mutex
	takes   = map[string]bool{}
)

// qemuTakes reports whether a QEMU accepts an option, by giving it the option
// and -version: an option it does not know is refused before it prints the
// version. Asked once a binary, because the answer is the build's.
func qemuTakes(ctx context.Context, bin string, opt ...string) bool {
	key := fmt.Sprint(bin, opt)
	takesMu.Lock()
	defer takesMu.Unlock()
	if ok, asked := takes[key]; asked {
		return ok
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	err := exec.CommandContext(ctx, bin, append(opt, "-version")...).Run() //nolint:gosec // our own emulator, with fixed options
	takes[key] = err == nil
	return err == nil
}

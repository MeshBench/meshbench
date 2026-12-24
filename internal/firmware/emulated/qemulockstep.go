package emulated

import (
	"context"
	"fmt"
	"os"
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
//
// A board held in its ROM bootloader runs free. It has no radio up, so there is
// nothing to keep in step, and it is answering a flasher that keeps this
// computer's time: held, an original ESP32's ROM takes over three seconds to
// start, and a flasher gives up on one that is silent for half a second.
func qemuLockstep(ctx context.Context, env *[]string, bin string, bootloader bool) []string {
	if bootloader || os.Getenv(EnvRenodeLockstep) != "1" {
		return nil
	}
	*env = append(*env, "MESHBENCH_RADIO_LOCKSTEP=1")
	opt := fmt.Sprintf("shift=%d,sleep=off", qemuShift())
	if qemuTakes(ctx, bin, "-icount", opt+",exact-io=off") {
		opt += ",exact-io=off"
	}
	return []string{"-icount", opt}
}

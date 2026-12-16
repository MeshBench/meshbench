package emulated

import (
	"fmt"
	"os"
)

// qemuInsnShift is the virtual time an instruction takes under -icount, as a
// power of two in nanoseconds: 4 ns, so 250 million a second, near an ESP32's
// 240 MHz at about one instruction a clock.
const qemuInsnShift = 2

// qemuLockstep holds an ESP32 to the engine's clock, the way Renode's boards
// are held. Under -icount QEMU's virtual clock is the instructions executed,
// and idle time is skipped rather than waited out (sleep=off), so the radio
// device can tick the chip on that clock and hold the CPU at each millisecond
// the engine has not yet granted. The same count is what the board's CPU load
// is measured from. Running free, neither: the CPU then runs on the host.
func qemuLockstep(env *[]string) []string {
	if os.Getenv(EnvRenodeLockstep) != "1" {
		return nil
	}
	*env = append(*env, "MESHBENCH_RADIO_LOCKSTEP=1")
	return []string{"-icount", fmt.Sprintf("shift=%d,sleep=off", qemuInsnShift)}
}

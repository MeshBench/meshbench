package emulated

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// answer is what a QEMU said to one question and whether it accepted it.
type answer struct {
	said string
	ok   bool
}

var (
	askedMu sync.Mutex
	asked   = map[string]answer{}
)

// askKey names one question to one build. The file's age is in it because a
// newer emulator is fetched over the old one's path while the window is open.
func askKey(bin string, args []string) string {
	var age int64
	if st, err := os.Stat(bin); err == nil {
		age = st.ModTime().UnixNano()
	}
	return fmt.Sprint(bin, age, args)
}

// askQEMU puts one question to a QEMU and remembers the answer, which is the
// build's and does not change.
func askQEMU(ctx context.Context, bin string, args ...string) answer {
	key := askKey(bin, args)
	askedMu.Lock()
	defer askedMu.Unlock()
	if a, known := asked[key]; known {
		return a
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	//nolint:gosec // G204: the emulator this package looked up, asked fixed questions
	out, err := firmware.HideConsole(exec.CommandContext(ctx, bin, args...)).CombinedOutput()
	a := answer{said: string(out), ok: err == nil}
	asked[key] = a
	return a
}

// qemuTakes reports whether a QEMU accepts an option, by giving it the option
// and -version: an option it does not know is refused before it prints the
// version.
func qemuTakes(ctx context.Context, bin string, opt ...string) bool {
	return askQEMU(ctx, bin, append(opt, "-version")...).ok
}

// qemuHasNIC reports whether a machine takes a network card.
func qemuHasNIC(ctx context.Context, bin, machine, model string) bool {
	return askQEMU(ctx, bin, "-machine", machine, "-nic", "model=help").lists(model)
}

// qemuHasUserNet reports whether a QEMU was built with the user-mode network a
// board's Wi-Fi is put on. One without it refuses to start when given one.
func qemuHasUserNet(ctx context.Context, bin string) bool {
	return askQEMU(ctx, bin, "-netdev", "help").lists("user")
}

// lists reports whether a line of the answer is exactly this name.
func (a answer) lists(name string) bool {
	for _, line := range strings.Split(a.said, "\n") {
		if strings.TrimSpace(line) == name {
			return true
		}
	}
	return false
}

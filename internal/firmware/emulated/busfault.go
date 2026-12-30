package emulated

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// busFaults counts the bus faults a board's emulator has logged. An nRF52840
// prints nothing as it faults, so its console never says.
type busFaults struct {
	mu    sync.Mutex
	at    int64
	crash firmware.Crash
}

const busFaultText = "bus fault: "

// read takes up whatever the log has gained since it was last read. A line
// still being written is left for next time.
func (b *busFaults) read(path string) firmware.Crash {
	b.mu.Lock()
	defer b.mu.Unlock()
	f, err := os.Open(path)
	if err != nil {
		return b.crash
	}
	defer func() { _ = f.Close() }()
	if st, err := f.Stat(); err == nil && st.Size() < b.at {
		b.at, b.crash = 0, firmware.Crash{}
	}
	if _, err := f.Seek(b.at, io.SeekStart); err != nil {
		return b.crash
	}
	for r := bufio.NewReader(f); ; {
		line, err := r.ReadString('\n')
		if err != nil {
			return b.crash
		}
		b.at += int64(len(line))
		if _, said, ok := strings.Cut(line, busFaultText); ok {
			b.crash.Count++
			b.crash.Reason = "bus fault"
			b.crash.Last = "Bus fault: " + strings.TrimSpace(said)
		}
	}
}

func (e *EmulatedNode) busFault() firmware.Crash {
	if e.Emulator == QEMU {
		return firmware.Crash{}
	}
	return e.faults.read(filepath.Join(e.Dir, emulatorLogName))
}

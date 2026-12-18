// The nRF52 half of a blank board: it is its own bootloader, waiting for a
// flasher on the chip's own USB port, and what it keeps is the application
// the bootloader committed.
package session

import (
	"os"
	"path/filepath"
	"sync"

	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

// touch is the 1200-baud touch a flasher sends an nRF52 board: the port
// opened at 1200 baud and closed again. The Adafruit core answers it by
// restarting into its bootloader's serial DFU, and so does this, whether the
// board is running what was flashed or is in the bootloader already.
type touch struct {
	mu      sync.Mutex
	rate    uint32
	dtr     bool
	restart func(download bool)
}

func (t *touch) baud(rate uint32) {
	t.mu.Lock()
	t.rate = rate
	t.mu.Unlock()
}

func (t *touch) lines(dtr, _ bool) {
	t.mu.Lock()
	closed := t.dtr && !dtr && t.rate == 1200
	t.dtr = dtr
	t.mu.Unlock()
	if closed {
		go t.restart(true)
	}
}

// flashedNRF52 is the application a blank nRF52's bootloader committed, or
// why there is none.
func flashedNRF52(dir string) (flashed, string, error) {
	base, img, ok := emulated.KeptApplication(dir)
	if !ok {
		return flashed{}, "nothing has been flashed onto it yet: the bootloader records an application only once a flasher's update has finished", nil
	}
	return flashed{img: img, base: base}, "", nil
}

// forgetFlash makes a board out of the box: whatever a board of this name
// was flashed with before is not on this one. A reset keeps it; a new board
// does not.
func forgetFlash(dir string) {
	_ = os.Remove(filepath.Join(dir, "flash.bin.src"))
	kept, _ := filepath.Glob(filepath.Join(dir, "flash-*.bin"))
	for _, f := range kept {
		_ = os.Remove(f)
	}
}

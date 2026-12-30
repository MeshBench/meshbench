package emulated

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Where a power cut lands: straight away, or half way through the next erase or
// write of the board's flash.
const (
	CutNow     = "now"
	CutAtErase = "erase"
	CutAtWrite = "write"
)

// cutGrace is how long an emulator has to reach a wait on its flash and cut
// itself off there. One that is not touching flash never does, and is killed.
const cutGrace = 300 * time.Millisecond

// cutPath is the file that asks this node's emulator for a power cut.
func (e *EmulatedNode) cutPath() string { return filepath.Join(e.Dir, "power-cut") }

func (e *EmulatedNode) forgetCut() {
	_ = os.Remove(e.cutPath())
	_ = os.Remove(e.cutPath() + ".done")
}

// CutPower asks for a power cut. For CutNow it waits for the flash operation
// under way to be left half done, or finds there is none; the caller stops the
// node after it. An empty when takes back one still waiting.
func (e *EmulatedNode) CutPower(when string) error {
	gone := e.Exited()
	if gone == nil {
		return fmt.Errorf("%s is not running", e.NodeName)
	}
	e.forgetCut()
	if when == "" {
		return nil
	}
	if err := os.WriteFile(e.cutPath(), []byte(when), 0o600); err != nil {
		return err
	}
	if when != CutNow {
		return nil
	}
	select {
	case <-gone:
	case <-time.After(cutGrace):
	}
	return nil
}

// CutDuring is the flash operation the power went in the middle of, or empty
// when it went at any other time.
func (e *EmulatedNode) CutDuring() string {
	b, err := os.ReadFile(e.cutPath() + ".done")
	if err != nil {
		return ""
	}
	return string(b)
}

package engine

import (
	"sync"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// A reader and a build change racing over one node: the readouts run on the
// store's goroutine while a worker stops the node, and the reader must see the
// process or nothing, never a half-cleared node. Run with -race.
func TestDetachAndFirmwareOfAgree(t *testing.T) {
	e := &Engine{}
	n := &Node{Firmware: &firmware.Node{}}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			if fw := e.FirmwareOf(n); fw != nil {
				_ = fw.Backend // reading through it is what crashed
			}
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			if e.Detach(n) != nil {
				e.mu.Lock()
				n.Firmware = &firmware.Node{}
				e.mu.Unlock()
			}
		}
	}()
	wg.Wait()
	if got := e.Detach(n); got == nil {
		t.Fatal("Detach returned nothing for a node that had a process")
	}
	if e.FirmwareOf(n) != nil {
		t.Fatal("the node still has a process after Detach")
	}
}

package firmware_test

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// A panic is counted however the console's output is cut up on its way past,
// and the reason is ESP-IDF's own words for it.
func TestAPanicIsCountedAcrossTheWritesItArrivesIn(t *testing.T) {
	var w firmware.CrashWatch
	out := "entry 0x403c98d0\nGuru Meditation Error: Core  0 panic'ed (Coprocessor exception). \n\nRebooting...\n" +
		"ESP-ROM:esp32s3-20210327\nGuru Meditation Error: Core  0 panic'ed (Coprocessor exception). \n"
	for i := 0; i < len(out); i += 7 {
		_, _ = w.Write([]byte(out[i:min(i+7, len(out))]))
	}
	c := w.Crash()
	if c.Count != 2 || c.Reason != "Coprocessor exception" {
		t.Errorf("got %+v, want two Coprocessor exception panics", c)
	}
}

// An assertion is a crash too, and a board that has said neither has none.
func TestAnAssertIsACrashAndQuietIsNot(t *testing.T) {
	var w firmware.CrashWatch
	_, _ = w.Write([]byte("Repeater ID: 50BC\n"))
	if c := w.Crash(); c.Count != 0 {
		t.Errorf("a quiet board reported %+v", c)
	}
	_, _ = w.Write([]byte("assert failed: xQueueSemaphoreTake queue.c:1545 (pxQueue->uxItemSize == 0)\n"))
	if c := w.Crash(); c.Count != 1 || c.Reason != "assert failed" {
		t.Errorf("got %+v, want one failed assert", c)
	}
}

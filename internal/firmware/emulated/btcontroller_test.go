package emulated

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"
)

// Published MeshCore builds have no symbols; their controller entry points
// are found by signature. Run against images on disk when they are there.
func TestControllerFoundInPublishedImages(t *testing.T) {
	for _, c := range []struct{ env, chip string }{
		{"MB_BT_IMAGE_S3", "esp32s3"},
		{"MB_BT_IMAGE_ESP32", "esp32"},
	} {
		path := os.Getenv(c.env)
		if path == "" {
			continue
		}
		flash, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		hooks, err := btControllerHooks(flash, c.chip)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		t.Logf("%s: %s", c.chip, hooks)
		if strings.Count(hooks, "=") != 8 {
			t.Errorf("%s: not every entry point found: %s", path, hooks)
		}
	}
}

// An image with no application in it is said so, not searched.
func TestNoControllerInAnEmptyImage(t *testing.T) {
	if _, err := btControllerHooks(make([]byte, 0x10000), "esp32s3"); err == nil {
		t.Error("an empty image was searched")
	}
}

// flashWith builds a merged image whose application holds each function of
// a set at its reference address, moved by shift, as another link would.
func flashWith(t *testing.T, set btSet, shift uint32) []byte {
	t.Helper()
	names := make([]string, 0, len(set.functions))
	for n := range set.functions {
		names = append(names, n)
	}
	sort.Strings(names)
	flash := make([]byte, 0x10000, 0x10000+0x1000)
	copy(flash[0x8000:], []byte{0xaa, 0x50, 0x00, 0x10, 0x00, 0x00, 0x01, 0x00})
	app := []byte{0xe9, byte(len(names))}
	app = append(app, make([]byte, 22)...)
	for _, n := range names {
		f := set.functions[n]
		var h [8]byte
		binary.LittleEndian.PutUint32(h[:], f.addr+shift)
		binary.LittleEndian.PutUint32(h[4:], uint32(len(f.code)))
		app = append(append(app, h[:]...), f.code...)
	}
	return append(flash, app...)
}

// Each chip's controller is found wherever the link put it, at the addresses
// it was put at.
func TestControllerFoundWhereverTheLinkPutIt(t *testing.T) {
	sets, err := btSets()
	if err != nil {
		t.Fatal(err)
	}
	for _, set := range sets {
		const shift = 0x2310
		hooks, err := btControllerHooks(flashWith(t, set, shift), set.chip)
		if err != nil {
			t.Fatalf("%s: %v", set.chip, err)
		}
		for name, f := range set.functions {
			if want := fmt.Sprintf("%s=%#x", name, f.addr+shift); !strings.Contains(hooks, want) {
				t.Errorf("%s: %s missing from %s", set.chip, want, hooks)
			}
		}
	}
}

// A chip with no signatures is refused with the reason, not guessed at.
func TestAnUnknownFrameworkIsRefused(t *testing.T) {
	sets, _ := btSets()
	if _, err := btControllerHooks(flashWith(t, sets[0], 0), "esp32c3"); !errors.Is(err, ErrNoBluetoothController) {
		t.Errorf("got %v", err)
	}
}

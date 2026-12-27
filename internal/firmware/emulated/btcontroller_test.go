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
		if strings.Count(hooks, "=") < 7 {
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
			hook, _, _ := strings.Cut(name, ":")
			if want := fmt.Sprintf("%s=%#x", hook, f.addr+shift); !strings.Contains(hooks, want) {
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

// A Zephyr build boots through MCUboot and has no partition table, so its
// companion started with a controller nothing models and never answered.
func TestAnMCUbootImageIsSearched(t *testing.T) {
	sets, err := btSets()
	if err != nil {
		t.Fatal(err)
	}
	set := zephyrSet(t, sets, "esp32s3")
	flash := make([]byte, 0x200000)
	put := func(at int, v uint32) { binary.LittleEndian.PutUint32(flash[at:], v) }
	const slot, iram, irom = 0x10000, 0x40374000, 0x42000000
	put(slot, mcubootMagic)
	put(slot+0x20, espLoadMagic)
	for i, v := range []uint32{iram, 0x100, 0x20000} {
		put(slot+0x28+4*i, v)
	}
	for i, v := range []uint32{irom, 0x30000, 0x100000} {
		put(slot+0x58+4*i, v)
	}
	for _, f := range set.functions {
		at := slot + 0x30000 + int(f.addr) - irom
		if f.addr < irom {
			at = slot + 0x100 + int(f.addr) - iram
		}
		copy(flash[at:], f.code)
	}
	hooks, err := btControllerHooks(flash, "esp32s3")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"task_stack=2048", fmt.Sprintf("init=%#x", set.functions["init"].addr)} {
		if !strings.Contains(hooks, want) {
			t.Errorf("%s missing from %s", want, hooks)
		}
	}
}

// ZephCore's T-Beam companion is its own bootloader: no partition table, and
// the code it runs from flash in segments its header does not count.
func TestASimpleBootImageIsSearched(t *testing.T) {
	sets, err := btSets()
	if err != nil {
		t.Fatal(err)
	}
	set := zephyrSet(t, sets, "esp32")
	iram, irom := segment{addr: 0x40080000, data: make([]byte, 0x20000)}, segment{addr: 0x400d0000, data: make([]byte, 0x40000)}
	for _, f := range set.functions {
		for _, sg := range []segment{iram, irom} {
			if f.addr >= sg.addr && int(f.addr-sg.addr) < len(sg.data) {
				copy(sg.data[f.addr-sg.addr:], f.code)
			}
		}
	}
	flash := append(make([]byte, 0x1000), espImageMagic, 1)
	flash = append(flash, make([]byte, 22)...)
	add := func(sg segment) {
		flash = binary.LittleEndian.AppendUint32(flash, sg.addr)
		flash = binary.LittleEndian.AppendUint32(flash, uint32(len(sg.data)))
		flash = append(flash, sg.data...)
	}
	add(iram)
	flash = append(flash, make([]byte, 16-len(flash)%16)...)
	add(segment{data: make([]byte, 0x100)})
	add(irom)
	hooks, err := btControllerHooks(flash, "esp32")
	if err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("init=%#x", set.functions["init"].addr); !strings.Contains(hooks, want) {
		t.Errorf("%s has no %s", hooks, want)
	}
}

func zephyrSet(t *testing.T, sets []btSet, chip string) btSet {
	t.Helper()
	for _, s := range sets {
		if s.chip == chip && s.task != "" {
			return s
		}
	}
	t.Fatalf("no Zephyr set for the %s", chip)
	return btSet{}
}

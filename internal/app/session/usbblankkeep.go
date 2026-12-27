// Keeping what a flasher wrote onto a blank board: reading it back off the
// board's flash and putting it in the library as a build for that board.
package session

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

// blankRole is what was flashed, read from the image itself: a companion
// keeps contacts and, over Bluetooth, a BLE name; anything else MeshCore
// publishes for these boards is taken as a repeater, and the person flashing
// it can say otherwise.
func blankRole(img []byte) string {
	switch {
	case bytes.Contains(img, []byte("get ble.name")):
		return "companion_radio_ble"
	case bytes.Contains(img, []byte("/contacts3")):
		return "companion_radio_usb"
	}
	return "simple_repeater"
}

// written is the flash up to its last byte that is not erased, rounded to a
// sector: a merged image as the flasher wrote it, without megabytes of 0xFF.
func written(flash []byte) []byte {
	end := len(bytes.TrimRight(flash, "\xff"))
	if end == 0 {
		return nil
	}
	if r := end % 4096; r != 0 {
		end += 4096 - r
	}
	return flash[:min(end, len(flash))]
}

// flashed is what a flasher left on a blank board: an image, and for an
// nRF52 the address its application starts at, which its UF2 records.
type flashed struct {
	img  []byte
	base uint32
	// dir is where an nRF52's board is kept, whose bootloader may have been
	// flashed too.
	dir string
}

// flashedESP32 is what a flasher wrote onto a blank ESP32, as the merged
// image a board needs from 0x0, or why it is not one.
func flashedESP32(dir string) (flashed, string, error) {
	flash, err := os.ReadFile(filepath.Join(dir, "flash.bin"))
	if err != nil {
		return flashed{}, "", err
	}
	img := written(flash)
	// What a flasher writes without its erase box ticked is only the
	// application, at 0x10000: an update for a board that already has a
	// bootloader. A blank one has none, and would not start.
	if len(flash) > appOffset && flash[appOffset] == 0xE9 && !startsWithBootloader(img) {
		return flashed{}, "only the application was written, at 0x10000, with no bootloader before it: a blank board needs the whole image, so tick Erase device in the flasher (it then writes the merged image from 0x0) and flash it again", nil
	}
	if !startsWithBootloader(img) {
		return flashed{}, "nothing has been flashed onto it yet", nil
	}
	return flashed{img: img}, "", nil
}

// startsWithBootloader says whether an image has a bootloader where the chip
// looks for one: at 0x0 on an S3 and the chips after it, and at 0x1000 on the
// first ESP32, whose merged images open with erased bytes.
func startsWithBootloader(img []byte) bool {
	return len(img) > 0x1000 && (img[0] == 0xE9 || (img[0] == 0xFF && img[0x1000] == 0xE9))
}

// keepFlashed puts what was flashed onto a blank board into the library as a
// build for that board.
func keepFlashed(st *state.Store, w *state.World, b *cabledBoard, f flashed, role, version string) (any, error) {
	if role == "" {
		role = blankRole(f.img)
	}
	if version == "" {
		version = "flashed-" + time.Now().Format("20060102-1504")
	}
	dir, err := os.MkdirTemp("", "meshbench-kept-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	path := filepath.Join(dir, "flashed.bin")
	if f.base != 0 {
		path = filepath.Join(dir, "flashed.uf2")
		err = emulated.WriteUF2(path, f.base, f.img)
	} else {
		err = os.WriteFile(path, f.img, 0o644)
	}
	if err != nil {
		return nil, err
	}
	cat := &firmware.Catalogue{CacheDir: firmware.DefaultCacheDir()}
	img, err := cat.Import(path, b.board, role, version)
	if err != nil {
		return nil, err
	}
	boot, err := keepItsBootloader(img.URL, b.board, f)
	if err != nil {
		return nil, err
	}
	go func() { _, _ = st.Do(context.Background(), "firmware.rescan", nil) }()
	w.Say(fmt.Sprintf("what was flashed onto %s is in the library as %s %s for %s", b.name, role, version, b.board))
	return map[string]any{"kept": true, "board": b.board, "role": role, "version": version, "bytes": len(f.img), "bootloader": boot}, nil
}

// keepItsBootloader keeps the bootloader flashed onto the board with the build
// that was flashed through it, so a node given the build starts behind the same
// one. Empty where the board still holds its maker's.
func keepItsBootloader(image, board string, f flashed) (string, error) {
	if f.base == 0 {
		return "", nil
	}
	boot, err := emulated.KeepInstalledBootloader(f.dir, board)
	if err != nil || boot == "" {
		return "", err
	}
	set := firmware.LoadBuildSettings(image)
	set.Bootloader = boot
	return boot, firmware.SaveBuildSettings(image, set)
}

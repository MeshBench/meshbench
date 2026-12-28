package emulated

// An ESP32's bootloader is the first thing in its flash, inside the image a
// build is published as. One of somebody's own is written over it, as a
// flashing tool writes it to a board, and the rest of the flash is left alone.

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	espMagic       = 0xE9
	espHeaderBytes = 24
	// espAppDescription opens an application's first segment.
	espAppDescription = 0xABCD5432
)

// espBootAt is where an ESP32 flash image keeps its bootloader, or -1 where it
// is not one.
func espBootAt(flash []byte) int {
	switch {
	case len(flash) < partitionTableOffset:
		return -1
	case flash[0] == espMagic:
		return 0
	case flash[0x1000] == espMagic:
		return 0x1000
	}
	return -1
}

// readESPBootloader is a bootloader.bin, checked against the image it is to go
// in front of: for the same chip, small enough, and a bootloader at all.
func readESPBootloader(file string, flash []byte) ([]byte, error) {
	name := filepath.Base(file)
	boot, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	at := espBootAt(flash)
	if at < 0 {
		return nil, errors.New("this build is not a whole ESP32 image, so it has no bootloader to change")
	}
	switch {
	case HasPartitionTable(boot):
		return nil, fmt.Errorf("%s is a whole flash image, not a bootloader: add it as a firmware instead", name)
	case len(boot) < espHeaderBytes+16 || boot[0] != espMagic:
		return nil, fmt.Errorf("%s is not an ESP32 bootloader: choose the bootloader.bin its build makes", name)
	case binary.LittleEndian.Uint32(boot[espHeaderBytes+8:]) == espAppDescription:
		return nil, fmt.Errorf("%s is an application, not a bootloader: choose the bootloader.bin its build makes", name)
	case !bytes.Equal(boot[12:14], flash[at+12:at+14]):
		return nil, fmt.Errorf("%s is a bootloader for %s, and this build is for %s", name,
			espChipName(boot[12:]), espChipName(flash[at+12:]))
	case at+len(boot) > partitionTableOffset:
		return nil, fmt.Errorf("%s is too large to be a bootloader: it would run into the partition table", name)
	}
	return boot, nil
}

func espChipName(id []byte) string {
	if n := espChips[binary.LittleEndian.Uint16(id)]; n != "" {
		return n
	}
	return "another chip"
}

// keepESPBootloader keeps a bootloader.bin for the build in image.
func keepESPBootloader(file, image, dir string) (string, error) {
	flash, err := os.ReadFile(image)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(filepath.Ext(file), ".bin") {
		return "", fmt.Errorf("%s is not an ESP32 bootloader: choose the bootloader.bin its build makes", filepath.Base(file))
	}
	boot, err := readESPBootloader(file, flash)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	kept := filepath.Join(dir, filepath.Base(file))
	if err := os.WriteFile(kept, boot, 0o644); err != nil { //nolint:gosec // a bootloader in the library, read by the emulator
		return "", err
	}
	return fileByContent(kept)
}

// asFlashed is a bootloader as esptool writes one: the flash mode, speed and
// size are the board's, taken from the image it goes into, and the digest at
// its end is worked out again over them. A bootloader built for a smaller chip
// would otherwise stop the application, which is told the size by it.
func asFlashed(boot, was []byte) []byte {
	out := bytes.Clone(boot)
	copy(out[2:4], was[2:4])
	if out[23] != 1 {
		return out
	}
	end := espHeaderBytes
	for range out[1] {
		if end+8 > len(out) {
			return out
		}
		end += 8 + int(binary.LittleEndian.Uint32(out[end+4:]))
	}
	// The checksum is the last byte of the next sixteen.
	end = end&^15 + 16
	if end < 0 || end+sha256.Size > len(out) {
		return out
	}
	sum := sha256.Sum256(out[:end])
	copy(out[end:], sum[:])
	return out
}

// espBootMark is the file beside a node's flash that says which chosen
// bootloader is on it. One a flashing tool wrote since stays, while the
// build's choice is the same.
func espBootMark(flash string) string { return flash + ".boot" }

// putESPBootloader has the flash a node runs from hold the bootloader its
// build names, or the image's own where own is empty. It writes only when that
// has changed since it last did.
func putESPBootloader(image, own, flash string) error {
	want := ""
	if own != "" {
		want = filepath.Base(own)
	}
	mark := espBootMark(flash)
	have, err := os.ReadFile(mark)
	if string(have) == want && (err == nil || want == "") {
		return nil
	}
	img, err := os.ReadFile(image)
	if err != nil {
		return err
	}
	at := espBootAt(img)
	if at < 0 {
		return fmt.Errorf("firmware: %s has no bootloader in it", filepath.Base(image))
	}
	region := bytes.Clone(img[at:partitionTableOffset])
	if own != "" {
		boot, err := readESPBootloader(own, img)
		if err != nil {
			return err
		}
		boot = asFlashed(boot, region)
		for i := range region {
			region[i] = 0xFF
		}
		copy(region, boot)
	}
	f, err := os.OpenFile(flash, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	_, werr := f.WriteAt(region, int64(at))
	if err := errors.Join(werr, f.Close()); err != nil {
		return err
	}
	if want == "" {
		return os.Remove(mark)
	}
	return os.WriteFile(mark, []byte(want), 0o644) //nolint:gosec // a note beside the node's flash
}

// PadImageBehind is PadImageKeeping, with the bootloader in own on the board
// in place of the image's, or the image's own again where own is empty.
func PadImageBehind(image, own, flash string) error {
	if _, err := PadImageKeeping(image, flash); err != nil {
		return err
	}
	return putESPBootloader(image, own, flash)
}

var espIDFVersion = regexp.MustCompile(`v[3-9]\.[0-9]+(?:\.[0-9]+)?[0-9A-Za-z.+-]*`)

// espBootloaderName is what an ESP32 bootloader can be called: the ESP-IDF it
// was built with, or a fingerprint where it does not say.
func espBootloaderName(region []byte) string {
	boot := bytes.TrimRight(region, "\xff")
	if len(boot) < espHeaderBytes+16 || boot[0] != espMagic {
		return ""
	}
	if v := espIDFVersion.Find(boot); v != nil {
		return "ESP-IDF " + string(v)
	}
	return fmt.Sprintf("no name, sha256 %x", sha256.Sum256(boot))[:len("no name, sha256 ")+8]
}

// espBootloaderHeld says which bootloader an ESP32 board holds: the one in its
// build, one chosen for the build, or one a flashing tool wrote since.
func (e *EmulatedNode) espBootloaderHeld() BootloaderState {
	flash, err := os.ReadFile(e.Image)
	if err != nil {
		return BootloaderState{From: "none", Note: "The board's flash cannot be read."}
	}
	at := espBootAt(flash)
	if at < 0 {
		return BootloaderState{From: "none", Note: "The board's flash is blank: a flashing tool writes its bootloader."}
	}
	held := flash[at:partitionTableOffset]
	st := BootloaderState{Bootloader: espBootloaderName(held), From: "update", Fits: true}
	img, err := os.ReadFile(e.Build)
	if err != nil || espBootAt(img) != at {
		return st
	}
	region := img[at:partitionTableOffset]
	if own := e.ownBootloader(); own != "" {
		if boot, err := os.ReadFile(own); err == nil && len(boot) > espHeaderBytes &&
			bytes.HasPrefix(held, asFlashed(boot, region)) {
			st.From = "build"
		}
	} else if bytes.Equal(held, region) {
		st.From = "image"
	}
	return st
}

// forgetESPBootloader has the next start write the build's bootloader again,
// over one a flashing tool put on the board.
func (e *EmulatedNode) forgetESPBootloader() error {
	return os.WriteFile(espBootMark(e.Image), []byte("write again"), 0o644) //nolint:gosec // a note beside the node's flash
}

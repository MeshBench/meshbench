package emulated

// A bootloader somebody chooses for a build of their own, where no source
// publishes the two together.

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// chosenBootloaders is the folder they are kept in, beside the ones the
// sources' builds bring.
const chosenBootloaders = "chosen"

// KeepBootloader keeps the bootloader in file for the build in image, and
// answers where it is below the bootloader folder: a .zip update package or a
// .hex, with a SoftDevice and a bootloader in it. One made for another
// SoftDevice than the build is refused, because the board would not start.
func KeepBootloader(file, image string) (string, error) {
	base, err := UF2Base(image)
	if err != nil {
		return "", fmt.Errorf("only an nRF52 board's build runs behind a bootloader of its own: an ESP32 board's is part of its image")
	}
	dir := filepath.Join(firmware.BootloaderDir(), chosenBootloaders)
	var kept string
	switch strings.ToLower(filepath.Ext(file)) {
	case ".zip":
		kept, err = WriteBuildBootloader(file, dir)
	case ".hex":
		kept, err = writeChosenHex(file, dir)
	default:
		return "", fmt.Errorf("%s is not a bootloader file: choose the .zip update package or the .hex its maker publishes", filepath.Base(file))
	}
	if err != nil {
		return "", err
	}
	regions, err := ReadIntelHex(kept)
	if err != nil {
		return "", err
	}
	if flash := flatten(regions); !boardFits(flash, base) {
		_ = os.Remove(kept)
		sd, _ := softDeviceIn(flash)
		return "", fmt.Errorf("this bootloader comes with SoftDevice %s, and the build is made for another, so the board would not start: choose the bootloader the build's maker names", sd.Name())
	}
	return fileByContent(kept)
}

// ChosenBootloader reports whether a build's bootloader is one kept here,
// rather than one a source published with it.
func ChosenBootloader(name string) bool { return strings.HasPrefix(name, chosenBootloaders+"/") }

// SetBootloader has a build's settings name the bootloader in file, or the
// board maker's again where file is empty.
func SetBootloader(set *firmware.BuildSettings, file, image string) error {
	set.Bootloader, set.BootloaderSource = "", ""
	if file != "" {
		kept, err := KeepBootloader(file, image)
		if err != nil {
			return err
		}
		set.Bootloader, set.BootloaderSource = kept, file
	}
	if set.Source != "" {
		set.SourceSum, _ = set.Sum()
	}
	return nil
}

// fileByContent names a kept bootloader for what is in it: two people's
// bootloader.hex are two files, and a board can tell that the one its build
// goes behind has changed.
func fileByContent(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	name := fmt.Sprintf("%s-%x.hex", strings.TrimSuffix(filepath.Base(path), ".hex"), sha256.Sum256(b))
	name = name[:len(name)-len(".hex")-56] + ".hex"
	return chosenBootloaders + "/" + name, os.Rename(path, filepath.Join(filepath.Dir(path), name)) //nolint:gosec // both names are ones this package gave the file, in its own folder
}

// KeepInstalledBootloader keeps the bootloader and SoftDevice a flasher put on
// the board in dir, for the build kept from the same board, or is empty where
// the board still holds its maker's.
func KeepInstalledBootloader(dir, board string) (string, error) {
	e := &EmulatedNode{Dir: dir, BoardBootloader: BootloaderHex(board)}
	flash := e.boardFlash()
	sd, ok := softDeviceIn(flash)
	if !ok || bootloaderIn(flash) == "" {
		return "", nil
	}
	if maker := e.makerFlash(); maker != nil {
		was, _ := softDeviceIn(maker)
		if bootloaderIn(maker) == bootloaderIn(flash) && was == sd {
			return "", nil
		}
	}
	out := filepath.Join(firmware.BootloaderDir(), chosenBootloaders)
	if err := os.MkdirAll(out, 0o755); err != nil {
		return "", err
	}
	words := binary.LittleEndian.AppendUint32(nil, nrf52BootloaderBase)
	path := filepath.Join(out, "installed_"+strings.ReplaceAll(sd.Name(), " ", "_")+".hex")
	if err := writeIntelHex(path, []Region{
		{Addr: 0, Data: flash[:sd.End]},
		{Addr: nrf52BootloaderBase, Data: untilErased(flash[nrf52BootloaderBase:nrf52MBRParams])},
		{Addr: nrf52UICRBootloader, Data: binary.LittleEndian.AppendUint32(words, nrf52MBRParams)},
	}); err != nil {
		return "", err
	}
	return fileByContent(path)
}

// writeChosenHex keeps a .hex that carries both halves, adding the two words
// that send the MBR to its bootloader where the file leaves them out.
func writeChosenHex(file, dir string) (string, error) {
	regions, err := ReadIntelHex(file)
	if err != nil {
		return "", fmt.Errorf("%s cannot be read as a .hex: %w", filepath.Base(file), err)
	}
	flash := flatten(regions)
	if bootloaderIn(flash) == "" {
		return "", fmt.Errorf("%s holds no nRF52 bootloader", filepath.Base(file))
	}
	if _, ok := softDeviceIn(flash); !ok {
		return "", fmt.Errorf("%s holds a bootloader without its SoftDevice: choose the file that has both, often named with s140 in it", filepath.Base(file))
	}
	named := false
	for _, r := range regions {
		named = named || r.Addr <= nrf52UICRBootloader && nrf52UICRBootloader < r.Addr+uint32(len(r.Data))
	}
	if !named {
		words := binary.LittleEndian.AppendUint32(nil, nrf52BootloaderBase)
		regions = append(regions, Region{Addr: nrf52UICRBootloader, Data: binary.LittleEndian.AppendUint32(words, nrf52MBRParams)})
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	out := filepath.Join(dir, filepath.Base(file))
	return out, writeIntelHex(out, regions)
}

// untilErased is b without the erased bytes at its end.
func untilErased(b []byte) []byte {
	for len(b) > 0 && b[len(b)-1] == 0xFF {
		b = b[:len(b)-1]
	}
	return b
}

// CheckBootloader is why the bootloader in file cannot go beneath the build
// this node runs, or nil. An empty file, the maker's again, always can.
func (e *EmulatedNode) CheckBootloader(file string) error {
	if file == "" {
		return nil
	}
	_, err := KeepBootloader(file, e.Image)
	return err
}

// ChooseBootloader gives the build this node runs the bootloader in file, or
// takes a chosen one away where file is empty, and forgets what the board
// held, as programming it over a debugger does. What the firmware stored is
// kept.
func (e *EmulatedNode) ChooseBootloader(file string) error {
	set := firmware.LoadBuildSettings(e.Image)
	if err := SetBootloader(&set, file, e.Image); err != nil {
		return err
	}
	if err := firmware.SaveBuildSettings(e.Image, set); err != nil {
		return err
	}
	return e.RestoreBootloader()
}

package emulated

import (
	"encoding/binary"
	"hash/crc32"
	"testing"
)

func TestSecureSettingsRecordsTheApplication(t *testing.T) {
	app := []byte{1, 2, 3, 4, 5, 6, 7, 8}
	flash := make([]byte, nrf52FlashBytes)
	for i := range flash {
		flash[i] = 0xFF
	}
	page := secureSettings(flash, app)
	copy(flash[nrf52BootSettings:], page)
	held := heldSettings(flash)
	if held == nil {
		t.Fatal("the page written for a blank board fails its own CRC")
	}
	u32 := func(at int) uint32 { return binary.LittleEndian.Uint32(held[at:]) }
	if u32(ssBank0Size) != 8 || u32(ssBank0CRC) != crc32.ChecksumIEEE(app) || u32(ssBank0Code) != bankValidApp {
		t.Errorf("bank 0 says size %d crc %08x code %d", u32(ssBank0Size), u32(ssBank0CRC), u32(ssBank0Code))
	}
	if held[ssAppValidation] != validateCRC32 || u32(ssAppValidation+1) != crc32.ChecksumIEEE(app) {
		t.Error("the application is not validated by its CRC")
	}
	if u32(ssValidationCRC) != crc32.ChecksumIEEE(held[ssSDValidation:ssValidationEnd]) {
		t.Error("the boot validation CRC does not cover the validation records")
	}
}

func TestSecureSettingsKeepsWhatTheBoardHolds(t *testing.T) {
	flash := make([]byte, nrf52FlashBytes)
	held := make([]byte, 0x1000)
	binary.LittleEndian.PutUint32(held[ssVersion:], secureSettingsVersion)
	binary.LittleEndian.PutUint32(held[0x0C:], 5) // bootloader version
	binary.LittleEndian.PutUint32(held[ssBank1Size:], 1234)
	binary.LittleEndian.PutUint32(held[ssProgress:], 99)
	binary.LittleEndian.PutUint32(held[ssCRC:], crc32.ChecksumIEEE(held[ssVersion:ssInitCommand]))
	// Only the backup is good: the main copy is what a part-way write leaves.
	copy(flash[secureSettingsBackup:], held)

	page := secureSettings(flash, []byte{9, 9, 9, 9})
	u32 := func(at int) uint32 { return binary.LittleEndian.Uint32(page[at:]) }
	if u32(0x0C) != 5 {
		t.Errorf("bootloader version %d, want the board's 5", u32(0x0C))
	}
	if u32(ssBank1Size) != 0 || u32(ssProgress) != 0 {
		t.Error("a staged bank 1 or a transfer in progress survived, so the bootloader would resume it")
	}
}

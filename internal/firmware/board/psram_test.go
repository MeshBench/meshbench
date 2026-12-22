package board

import "testing"

// A firmware built for a board's own RAM panics at start on one emulated
// without it, and restarts for ever. These are the boards whose makers list
// eight megabytes inside or beside an ESP32-S3.
func TestBoardsCarryTheirMakersRAM(t *testing.T) {
	for _, name := range []string{"RAK_3112", "Station_G2", "Station_G3_ESP32", "LilyGo_TDeck", "Heltec_E213", "Heltec_E290", "Xiao_S3"} {
		b, err := BoardByName(name)
		if err != nil || b.QEMU == nil {
			t.Errorf("%s has no emulated wiring", name)
			continue
		}
		if b.QEMU.PSRAMMB != 8 || !b.QEMU.PSRAMOctal {
			t.Errorf("%s is wired with %d MB, octal %v", name, b.QEMU.PSRAMMB, b.QEMU.PSRAMOctal)
		}
	}
}

// The two with a smaller, quad part inside the chip.
func TestTheSmallRAMBoardsCarryTwoMegabytes(t *testing.T) {
	for _, name := range []string{"LilyGo_T3S3_sx1262", "heltec_v4"} {
		b, err := BoardByName(name)
		if err != nil || b.QEMU == nil {
			t.Fatalf("%s has no emulated wiring", name)
		}
		if b.QEMU.PSRAMMB != 2 || b.QEMU.PSRAMOctal {
			t.Errorf("%s is wired with %d MB, octal %v", name, b.QEMU.PSRAMMB, b.QEMU.PSRAMOctal)
		}
	}
}

package session

import (
	"bytes"
	"testing"
)

func TestWhatWasFlashedIsCutAtItsLastSector(t *testing.T) {
	flash := bytes.Repeat([]byte{0xff}, 64<<10)
	if written(flash) != nil {
		t.Fatal("an erased flash should hold nothing")
	}
	flash[0], flash[5000] = 0xE9, 1
	if got := len(written(flash)); got != 8192 {
		t.Fatalf("kept %d bytes, want the two sectors that were written", got)
	}
}

func TestTheRoleIsReadFromTheImage(t *testing.T) {
	for img, want := range map[string]string{
		"x /contacts3 get ble.name": "companion_radio_ble",
		"x /contacts3":              "companion_radio_usb",
		"x Repeater":                "simple_repeater",
	} {
		if got := blankRole([]byte(img)); got != want {
			t.Errorf("%q read as %s, want %s", img, got, want)
		}
	}
}

// The two sequences esptool drives an S3's own USB port with: into the
// bootloader to connect, and the hard reset after writing, which starts
// what was written.
func TestTheResetLinesStartTheChipAsAFlasherAsks(t *testing.T) {
	got := make(chan bool, 4)
	r := &resetLines{restart: func(dl bool) { got <- dl }}
	for _, l := range [][2]bool{{false, false}, {true, false}, {false, true}, {false, false}} { // usb_reset
		r.set(l[0], l[1])
	}
	if dl := <-got; !dl {
		t.Fatal("connecting started the chip from flash, not into its bootloader")
	}
	for _, l := range [][2]bool{{false, true}, {false, false}} { // hard_reset
		r.set(l[0], l[1])
	}
	if dl := <-got; dl {
		t.Fatal("the hard reset after writing went back into the bootloader")
	}
	r.set(true, true) // a port opened with both lines up holds nothing
	r.set(false, false)
	select {
	case <-got:
		t.Fatal("opening and closing the port reset the chip")
	default:
	}
}

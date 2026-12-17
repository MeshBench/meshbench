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

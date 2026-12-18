package session

import (
	"bytes"
	"testing"
	"time"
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

// The sequences esptool drives a board with: the S3's own USB reset and the
// classic reset through a bridge's transistors, both into the bootloader,
// and the hard reset after writing, which starts what was written.
func TestTheResetLinesStartTheChipAsAFlasherAsks(t *testing.T) {
	got := make(chan bool, 4)
	r := &resetLines{restart: func(dl bool) { got <- dl }, settle: time.Millisecond}
	drive := func(seq ...[2]bool) bool {
		for _, l := range seq {
			r.set(l[0], l[1])
		}
		select {
		case dl := <-got:
			return dl
		case <-time.After(time.Second):
			t.Fatal("the chip was not started again")
			return false
		}
	}
	if !drive([2]bool{false, false}, [2]bool{true, false}, [2]bool{false, true}, [2]bool{false, false}) {
		t.Error("the USB reset started the chip from flash, not into its bootloader")
	}
	// Classic: RTS up, then DTR up and RTS down - through both high.
	if !drive([2]bool{false, true}, [2]bool{true, true}, [2]bool{true, false}) {
		t.Error("the classic reset started the chip from flash: GPIO0 was low when EN rose")
	}
	r.set(false, false)
	if drive([2]bool{false, true}, [2]bool{false, false}) {
		t.Error("the hard reset after writing went back into the bootloader")
	}
	r.set(true, true) // a port opened with both lines up holds nothing
	r.set(false, false)
	select {
	case <-got:
		t.Fatal("opening and closing the port reset the chip")
	case <-time.After(20 * time.Millisecond):
	}
}

// A port being opened sets its lines one at a time, and can pass through
// DTR high with RTS low on the way. Through a bridge's transistors that
// means nothing unless it is still so when EN rises: the hard reset after
// writing has to start what was written.
func TestABridgeBoardChoosesItsBootOnlyAsTheResetIsLetGo(t *testing.T) {
	got := make(chan bool, 4)
	r := &resetLines{bridge: true, restart: func(dl bool) { got <- dl }, settle: time.Millisecond}
	r.set(true, false) // the glitch
	r.set(false, false)
	r.set(false, true) // the hard reset
	r.set(false, false)
	select {
	case dl := <-got:
		if dl {
			t.Error("the hard reset went into the bootloader: the glitch before it was remembered")
		}
	case <-time.After(time.Second):
		t.Fatal("the chip was not started again")
	}
	r.set(false, true) // and the classic reset still reaches the bootloader
	r.set(true, true)
	r.set(true, false)
	if dl := <-got; !dl {
		t.Error("the classic reset started the chip from flash")
	}
}

package session

import (
	"bytes"
	"os"
	"path/filepath"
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

// A flasher resets again after half a second, and an emulator can take longer
// than that to start: resetting it each time would never let it answer.
func TestABootloaderStillStartingIsLeftToStart(t *testing.T) {
	var l loading
	now := time.Now()
	if l.still(now) {
		t.Error("a board that was never reset is not starting")
	}
	l.started(true, now)
	l.heard([]byte("rst:0x1 (POWERON_RESET)\r\nwaiting for download\r\n"))
	if !l.still(now.Add(time.Second)) {
		t.Error("its boot messages were taken for an answer to the flasher")
	}
	if l.still(now.Add(loadingPatience)) {
		t.Error("a bootloader that never answers has to be resettable")
	}
	l.heard([]byte{slipEnd, 1, 8})
	if l.still(now.Add(time.Second)) {
		t.Error("it has answered, so the next reset is a real one")
	}
	l.started(false, now)
	if l.still(now) {
		t.Error("started from its flash, it is not in its bootloader")
	}
}

// The old emulator lives until the new one is started. A chip held in reset
// says nothing, so nothing of it may reach a flasher that has just reset it.
func TestAChipInResetIsSilent(t *testing.T) {
	quiet, started := make(chan bool, 4), make(chan struct{})
	r := &resetLines{settle: time.Millisecond, mute: func(on bool) { quiet <- on },
		restart: func(bool) { <-started }}
	r.set(false, true)
	if on := <-quiet; !on {
		t.Fatal("pulling reset did not silence the chip")
	}
	r.set(false, false)
	select {
	case <-quiet:
		t.Fatal("the port was opened again before the new chip was running")
	case <-time.After(20 * time.Millisecond):
	}
	close(started)
	select {
	case on := <-quiet:
		if on {
			t.Error("silenced again instead of opened")
		}
	case <-time.After(time.Second):
		t.Error("the new chip was never let speak")
	}
}

// The first ESP32 keeps its bootloader at 0x1000 and an S3 at 0x0. A T-Beam
// that had been flashed whole was told that only its application was there.
func TestAWholeFlashIsKnownOnEitherChip(t *testing.T) {
	for name, c := range map[string]struct {
		at    []int
		whole bool
	}{
		"S3": {[]int{0, appOffset}, true}, "ESP32": {[]int{0x1000, appOffset}, true},
		"application only": {[]int{appOffset}, false}, "erased": {nil, false},
	} {
		flash := bytes.Repeat([]byte{0xff}, 128<<10)
		for _, at := range c.at {
			flash[at], flash[at+1] = 0xE9, 3
		}
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "flash.bin"), flash, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, why, err := flashedESP32(dir); err != nil || (why == "") != c.whole {
			t.Errorf("%s: %q, %v", name, why, err)
		}
	}
}

package usbip

import "testing"

// The maker's Windows driver asks the chip's version three times and gives up
// on one that refuses, and it moves the reset lines with a request of its own.
func TestACH9102AnswersItsMakersDriver(t *testing.T) {
	var dtr, rts bool
	d := &Device{Chip: CH9102, Lines: func(a, b bool) { dtr, rts = a, b }}
	got, ok := d.control(setup(0xC0, chVersion, 0, 7), nil)
	if !ok || len(got) != 7 || got[0] == 0 {
		t.Fatalf("version %x, answered %v", got, ok)
	}
	if _, ok := d.control(setup(0x40, chSetLines, ^uint16(chDTR), 0), nil); !ok || !dtr || rts {
		t.Errorf("DTR alone read as DTR %v RTS %v", dtr, rts)
	}
	if _, ok := d.control(setup(0x40, chSetLines, ^uint16(chRTS), 0), nil); !ok || dtr || !rts {
		t.Errorf("RTS alone read as DTR %v RTS %v", dtr, rts)
	}
	// Still a CDC device to a system that uses its own driver.
	if _, ok := d.control(setup(0x21, 0x22, 3, 0), nil); !ok || !dtr || !rts {
		t.Errorf("CDC lines read as DTR %v RTS %v", dtr, rts)
	}
}

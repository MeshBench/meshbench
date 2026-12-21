package emulated

import "testing"

// A bootloader is only booted under an image linked for its own SoftDevice;
// "7.x" is the image table's spelling for any 7.
func TestABootloaderOnlyRunsAnImageForItsOwnSoftDevice(t *testing.T) {
	for _, c := range []struct {
		have, want string
		same       bool
	}{
		{bootloaderSoftDevice("HT-n5262_bootloader-0.9.0_s140_6.1.1.hex"), "7.x", false},
		{bootloaderSoftDevice("HT-n5262_bootloader-0.9.0_s140_6.1.1.hex"), "6.1.1", true},
		{bootloaderSoftDevice("xiao_nrf52840_ble_bootloader-0.11.0_s140_7.3.0.hex"), "7.x", true},
		{bootloaderSoftDevice("xiao_nrf52840_ble_bootloader-0.11.0_s140_7.3.0.hex"), "6.1.1", false},
	} {
		if got := sameSoftDevice(c.have, c.want); got != c.same {
			t.Errorf("sameSoftDevice(%q, %q) = %v, want %v", c.have, c.want, got, c.same)
		}
	}
}

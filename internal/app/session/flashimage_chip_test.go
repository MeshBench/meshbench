package session

import "testing"

// Browse said an ESP32 image was not for a RAK4631 and the import stored it
// against one anyway, to be found out by a board that never came up.
func TestAnImageForAnotherChipIsRefused(t *testing.T) {
	whole := espImage(t, t.TempDir(), "heltec.bin", 0, 3, true)
	if err := RefuseHalfAnImage(whole, "Heltec_v3"); err != nil {
		t.Errorf("its own board refused it: %v", err)
	}
	if err := RefuseHalfAnImage(whole, "RAK_4631"); err == nil {
		t.Error("an ESP32 image was accepted for an nRF52840")
	}
}

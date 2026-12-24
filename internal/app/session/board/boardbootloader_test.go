package board

import "testing"

// Only an nRF52 board keeps a bootloader and SoftDevice beneath what is loaded.
func TestOnlyAnNRF52BoardIsAskedForItsBootloader(t *testing.T) {
	for board, want := range map[string]bool{"RAK_4631": true, "Heltec_v3": false, "LilyGo_TDeck": false, "nothing": false} {
		if got := hasSoftDeviceFlash(board); got != want {
			t.Errorf("%s: %v, want %v", board, got, want)
		}
	}
}

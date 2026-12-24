package benchble

import (
	"strings"
	"testing"
)

// Each reason Windows gives says what to do, and a way on without Bluetooth.
func TestWindowsRefusingTheRadioSaysWhatToDo(t *testing.T) {
	if err := radioRefused(winSuccess); err != nil {
		t.Errorf("Bluetooth that works was refused: %v", err)
	}
	for why, says := range map[int32]string{
		winRadioNotThere:    "off or missing: turn it on",
		winDisabledByUser:   "off or missing: turn it on",
		winInUse:            "another program",
		winDisabledByPolicy: "manages this computer",
		winNotSupported:     "USB Bluetooth adapter",
		winConsentRequired:  "Privacy & security",
		4:                   "turn it off and on",
		99:                  "turn it off and on",
	} {
		err := radioRefused(why)
		if err == nil || !strings.Contains(err.Error(), says) || !strings.Contains(err.Error(), "over Wi-Fi instead") {
			t.Errorf("reason %d says %v", why, err)
		}
	}
}

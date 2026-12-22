package board

import "testing"

// A board listened to on the wrong port starts, transmits, and answers nothing
// typed at it. MeshCore's own definition of each board says which it uses:
// ARDUINO_USB_CDC_ON_BOOT, in its variant or in the board file it builds on.
func TestEachBoardIsListenedToWhereItsFirmwareTalks(t *testing.T) {
	usb := map[string]bool{
		"Ebyte_EoRa-S3": true, "Heltec_E213": true, "Heltec_E290": true,
		"heltec_tracker_v2": true, "heltec_v4": true, "Heltec_Wireless_Tracker": true,
		"LilyGo_T3S3_sx1262": true, "LilyGo_TBeam_1W": true, "LilyGo_TDeck": true,
		"RAK_3112": true, "Station_G2": true, "Station_G3_ESP32": true, "Xiao_S3": true, "Xiao_S3_WIO": true,
		"Heltec_v3": false, "Heltec_WSL3": false, "Heltec_Wireless_Paper": false,
		"Generic_E22_sx1262": false, "Tbeam_SX1262": false,
	}
	for _, b := range Boards() {
		if b.QEMU == nil {
			continue
		}
		want, known := usb[b.Name]
		if !known {
			if b.QEMU.Machine == "esp32s3" {
				t.Errorf("%s: look up which port its firmware talks on and add it here", b.Name)
			}
			continue
		}
		if b.QEMU.ConsoleOnUSB != want {
			t.Errorf("%s: console on USB is %v, its firmware says %v", b.Name, b.QEMU.ConsoleOnUSB, want)
		}
	}
}

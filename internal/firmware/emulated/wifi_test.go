package emulated

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The state is the last thing the emulator said: an access point that went
// away takes its page with it, and a board that joins after being refused
// has its companion back.
func TestWiFiStateFollowsTheEmulatorLog(t *testing.T) {
	w := &WiFi{PagePort: 4100, CompanionPort: 4200}
	cases := []struct {
		name, log string
		want      WiFiState
	}{
		{"nothing said", "", WiFiState{}},
		{"own access point", "esp32_wifi: guest SoftAP MeshCore-OTA up\n",
			WiFiState{AccessPoint: "MeshCore-OTA", Page: "http://127.0.0.1:4100/"}},
		{"access point gone", "esp32_wifi: guest SoftAP MeshCore-OTA up\n" +
			"esp32_wifi: guest SoftAP MeshCore-OTA gone (stopped)\n", WiFiState{}},
		{"joining", "esp32_wifi: the bench's access point answers as home\n",
			WiFiState{Network: "home"}},
		{"joined", "esp32_wifi: the bench's access point answers as home\n" +
			"esp32_wifi: the station joined the protected network\n",
			WiFiState{Network: "home", Joined: true, Companion: "127.0.0.1:4200"}},
	}
	for _, c := range cases {
		if got := w.read(c.log); got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
	refused := w.read("esp32_wifi: the bench's access point answers as home\n" +
		"esp32_wifi: the station's password is not the network's - x\n")
	if refused.Joined || refused.Why == "" {
		t.Errorf("a refused board must say why and not be joined: %+v", refused)
	}
}

// The password is found by its place beside the network's name, so the
// strings must come out whole and in the order the image stores them.
func TestImageStringsKeepTheirOrder(t *testing.T) {
	dir := t.TempDir()
	img := filepath.Join(dir, "fw.bin")
	data := []byte("\x00\x01myssid\x00meshbench-test\x00\xff" + strings.Repeat("x", 64) + "\x00ab")
	if err := os.WriteFile(img, data, 0o600); err != nil {
		t.Fatal(err)
	}
	path, err := writeImageStrings(img, filepath.Join(dir, wifiStringsName))
	if err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if string(got) != "myssid\nmeshbench-test\nab\n" {
		t.Errorf("strings were %q; a run longer than a password is left out", got)
	}
}

// A machine with no Wi-Fi model, or no Wi-Fi at all, adds nothing.
func TestNoWiFiArgumentsWithoutAModel(t *testing.T) {
	var none *WiFi
	if args := none.qemuArgs(context.Background(), "qemu", "esp32s3", "", ""); args != nil {
		t.Errorf("a node with no Wi-Fi got %v", args)
	}
	if args := (&WiFi{}).qemuArgs(context.Background(), "qemu", "nrf52840", "", ""); args != nil {
		t.Errorf("a machine with no Wi-Fi model got %v", args)
	}
}

package emulated

import (
	"context"
	"net/netip"
	"strings"
	"testing"
)

// The state is the last thing the emulator said: an access point that went
// away takes its page with it, and a board that joins after being refused
// has its companion back.
func TestWiFiStateFollowsTheEmulatorLog(t *testing.T) {
	w := &WiFi{PagePort: 4100, CompanionPort: 4200, WebPort: 4300}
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
			WiFiState{Network: "home", Joined: true, Companion: "127.0.0.1:4200",
				Web: "http://127.0.0.1:4300/"}},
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

// The access switch opens only the network the board joins: the board's own
// access point stays closed, and the access point is handed the board's live
// flash, so a password typed at the console is found too.
func TestAccessOpensOnlyTheStationNetwork(t *testing.T) {
	nicsMu.Lock()
	nics["qemu-test\x00esp32s3"] = "esp32s3_wifi\n"
	nicsMu.Unlock()
	w := &WiFi{PagePort: 4100, CompanionPort: 4200, WebPort: 4300,
		Station: netip.MustParsePrefix("198.18.7.0/24")}
	for _, access := range []bool{false, true} {
		w.Access = access
		args := strings.Join(w.qemuArgs(context.Background(), "qemu-test", "esp32s3", "/n/flash.bin"), " ")
		ap, station, _ := strings.Cut(args, " -nic ")
		if !strings.Contains(ap, "restrict=on") {
			t.Errorf("access %v: the board's own access point must stay closed: %s", access, ap)
		}
		want := map[bool]string{false: "restrict=on", true: "restrict=off"}[access]
		if !strings.Contains(station, want) {
			t.Errorf("access %v: the station network wants %s: %s", access, want, station)
		}
		if !strings.Contains(station, "127.0.0.1:4300-198.18.7.15:80") {
			t.Errorf("the board's page on the station network is not forwarded: %s", station)
		}
		if !strings.Contains(ap, "psk-file=/n/flash.bin") {
			t.Errorf("the access point must read the board's flash: %s", ap)
		}
	}
	st := w.read("esp32_wifi: the station joined the protected network\n")
	if !st.Access || st.ThisComputer != "198.18.7.2" || st.Web != "http://127.0.0.1:4300/" {
		t.Errorf("a joined board with access says %+v", st)
	}
}

// A machine with no Wi-Fi model, or no Wi-Fi at all, adds nothing.
func TestNoWiFiArgumentsWithoutAModel(t *testing.T) {
	var none *WiFi
	if args := none.qemuArgs(context.Background(), "qemu", "esp32s3", ""); args != nil {
		t.Errorf("a node with no Wi-Fi got %v", args)
	}
	if args := (&WiFi{}).qemuArgs(context.Background(), "qemu", "nrf52840", ""); args != nil {
		t.Errorf("a machine with no Wi-Fi model got %v", args)
	}
}

package emulated

import (
	"context"
	"net/netip"
	"os"
	"path/filepath"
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
		for _, log := range []string{c.log, strings.ReplaceAll(c.log, "\n", "\r\n")} {
			if got := w.read(log); got != c.want {
				t.Errorf("%s, from %q: got %+v, want %+v", c.name, log, got, c.want)
			}
		}
	}
	refused := w.read("esp32_wifi: the bench's access point answers as home\n" +
		"esp32_wifi: the station's password is not the network's - x\n")
	if refused.Joined || refused.Why == "" {
		t.Errorf("a refused board must say why and not be joined: %+v", refused)
	}
}

// The page opened is the one the board named, since its root need not lead to
// it; one that named none opens at its root.
func TestTheBoardsPageIsTheOneItNamed(t *testing.T) {
	for _, c := range []struct{ console, want string }{
		{"", ""},
		{"  -> v1.19.0\r\n", ""},
		{"  -> Started: http://192.168.4.1/update\r\n", "update"},
		{"see http://192.168.4.1:80/setup.\"x\" then http://192.168.4.1/\r\n", ""},
		{"broker http://192.168.1.4/update\r\n", ""},
	} {
		dir := t.TempDir()
		write := func(name, body string) {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		write(emulatorLogName, "esp32_wifi: guest SoftAP MeshCore-OTA up\n")
		write(consoleLogName, c.console)
		st, ok := (&EmulatedNode{Dir: dir, WiFi: &WiFi{PagePort: 4100}}).WiFiState()
		if want := "http://127.0.0.1:4100/" + c.want; !ok || st.Page != want {
			t.Errorf("%q: page %q, want %q", c.console, st.Page, want)
		}
	}
}

// The access switch opens only the network the board joins: the board's own
// access point stays closed, and the access point is handed the board's live
// flash, so a password typed at the console is found too.
func TestAccessOpensOnlyTheStationNetwork(t *testing.T) {
	qemuSays(t, "qemu-test", "Available netdev backend types:\nsocket\nuser\n")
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

// qemuSays stands in for a QEMU with an ESP32-S3's Wi-Fi card and these
// network backends.
func qemuSays(t *testing.T, bin, backends string) {
	t.Helper()
	askedMu.Lock()
	defer askedMu.Unlock()
	asked[askKey(bin, []string{"-machine", "esp32s3", "-nic", "model=help"})] = answer{said: "esp32s3_wifi\n", ok: true}
	asked[askKey(bin, []string{"-netdev", "help"})] = answer{said: backends, ok: true}
}

// An emulator without user networking exits at once when given it, so the
// board starts without Wi-Fi and says so rather than not starting.
func TestAnEmulatorWithoutANetworkLeavesTheWiFiOut(t *testing.T) {
	qemuSays(t, "qemu-no-net", "Available netdev backend types:\nsocket\ntap\n")
	e := &EmulatedNode{WiFi: &WiFi{Station: netip.MustParsePrefix("198.18.7.0/24")}}
	if args := e.WiFi.qemuArgs(context.Background(), "qemu-no-net", "esp32s3", "/n/flash.bin"); args != nil {
		t.Errorf("a network this emulator refuses was asked for: %v", args)
	}
	st, has := e.WiFiState()
	if !has || !st.Missing || !strings.Contains(st.Why, "Resources") {
		t.Errorf("the board does not say why it has no Wi-Fi: %+v", st)
	}
}

package emulated

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// WiFi is the network an ESP32 board's own Wi-Fi finds: an access point in
// the emulator that answers to whatever name the board looks for, on a
// network of its own inside QEMU's user-mode stack. Nothing is bridged onto
// the host's network and no adapter is created, so it is the same on every
// operating system; what reaches the board is three loopback ports, and what
// the board reaches is nothing unless Access lets it out.
type WiFi struct {
	// PagePort reaches port 80 on the board when it runs an access point of
	// its own - MeshCore's "start ota" - which is where its update page is.
	PagePort int
	// CompanionPort reaches the companion's port 5000 when the board has
	// joined the bench's network as a station - the Wi-Fi companion build.
	CompanionPort int
	// WebPort reaches port 80 on the board on that same network, for a build
	// that serves a page while it is joined.
	WebPort int
	// Station is the network the board joins as a station (wifinet.go).
	Station netip.Prefix
	// Access lets the board's own connections out through this computer, as
	// a phone on a hotspot's are: to this computer at the station network's
	// .2, and to the networks this computer reaches. Off, they go nowhere.
	Access bool
}

const (
	wifiPagePort  = 80
	wifiCompanion = 5000
)

// NewWiFi takes the loopback ports a board's Wi-Fi is reached on, and the
// network it joins: the one kept in dir, the node's own directory, or a new
// draw.
func NewWiFi(access bool, dir string) (*WiFi, error) {
	var ports [3]int
	for i := range ports {
		p, err := loopbackPort()
		if err != nil {
			return nil, err
		}
		ports[i] = p
	}
	station, err := stationNet(dir)
	if err != nil {
		return nil, err
	}
	return &WiFi{PagePort: ports[0], CompanionPort: ports[1], WebPort: ports[2],
		Station: station, Access: access}, nil
}

// loopbackPort is a port nothing holds now. QEMU binds it a moment later,
// and a port taken in between fails the board's start with QEMU's own
// message rather than quietly.
func loopbackPort() (int, error) {
	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("emulated: a port for the board's Wi-Fi: %w", err)
	}
	defer func() { _ = ln.Close() }()
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		return 0, fmt.Errorf("emulated: a port for the board's Wi-Fi: %v is not a TCP address", ln.Addr())
	}
	return addr.Port, nil
}

// wifiModel is the QEMU network card that is a machine's Wi-Fi MAC.
func wifiModel(machine string) string {
	switch machine {
	case "esp32":
		return "esp32_wifi"
	case "esp32s3":
		return "esp32s3_wifi"
	}
	return ""
}

// qemuArgs puts the board's Wi-Fi on the command line, where the emulator
// has a model of this machine's MAC. One that has not leaves the board as it
// was: a PHY that calibrates and a MAC that sends nothing.
//
// The access point is a protected one, as the network a Wi-Fi build was made
// for is: it learns the password the way somebody setting up a router for an
// existing build would, by reading it out of the board. It is given the
// board's flash, which it reads again at every join, so a password built into
// the image and one typed at the console are both found; the ones beside the
// network's name are tried against the board's proof that it knows it.
func (w *WiFi) qemuArgs(ctx context.Context, bin, machine, flash string) []string {
	model := wifiModel(machine)
	if w == nil || model == "" || !qemuHasNIC(ctx, bin, machine, model) {
		return nil
	}
	ap := fmt.Sprintf("user,id=mbsoftap,net=%s,host=%s,restrict=on,hostfwd=tcp:127.0.0.1:%d-%s:%d",
		wifiAPNet, wifiAPHost, w.PagePort, wifiBoardAP, wifiPagePort)
	restrict := "on"
	if w.Access {
		restrict = "off"
	}
	board := host(w.Station, 15)
	nic := fmt.Sprintf("user,model=%s,net=%s,host=%s,dhcpstart=%s,restrict=%s,"+
		"hostfwd=tcp:127.0.0.1:%d-%s:%d,hostfwd=tcp:127.0.0.1:%d-%s:%d",
		model, w.Station, host(w.Station, 2), board, restrict,
		w.CompanionPort, board, wifiCompanion, w.WebPort, board, wifiPagePort)
	return []string{"-global", model + ".psk-file=" + flash,
		"-netdev", ap, "-global", model + ".ap-netdev=mbsoftap", "-nic", nic}
}

var (
	nicsMu sync.Mutex
	nics   = map[string]string{}
)

// qemuHasNIC asks a QEMU which network cards a machine takes. Asked once a
// binary and machine, because the answer is the build's.
func qemuHasNIC(ctx context.Context, bin, machine, model string) bool {
	key := bin + "\x00" + machine
	nicsMu.Lock()
	defer nicsMu.Unlock()
	list, asked := nics[key]
	if !asked {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		out, _ := exec.CommandContext(ctx, bin, "-machine", machine, "-nic", "model=help").CombinedOutput() //nolint:gosec // our own emulator, with fixed options
		list = string(out)
		nics[key] = list
	}
	for _, line := range strings.Split(list, "\n") {
		if strings.TrimSpace(line) == model {
			return true
		}
	}
	return false
}

// WiFiState is what a board's Wi-Fi is doing, as the emulator reports it.
type WiFiState struct {
	// AccessPoint is the network the board runs itself, and Page where its
	// web page is reached while it does: empty when it runs none.
	AccessPoint, Page string
	// Network is the name the bench's access point answered to, Joined
	// whether the board finished joining it, and Companion where its
	// companion port is reached once it has.
	Network   string
	Joined    bool
	Companion string
	// Web is where the board's port 80 is reached while it is joined, for a
	// build that serves a page there.
	Web string
	// Access is whether the board's own connections go out, and ThisComputer
	// the address it reaches this computer at when they do.
	Access       bool
	ThisComputer string
	// Why is the access point's refusal, when it refused the board.
	Why string
}

// The lines the emulator's access point writes to the emulator log, which is
// how the workbench hears what the board's Wi-Fi did.
const (
	wifiSaysAPUp    = "esp32_wifi: guest SoftAP "
	wifiSaysAnswers = "esp32_wifi: the bench's access point answers as "
	wifiSaysJoined  = "esp32_wifi: the station joined the protected network"
	wifiSaysRefused = "esp32_wifi: the station's password is not the network's"
)

// WiFiState reads the board's Wi-Fi from its emulator log; false where the
// board has none the workbench can reach.
func (e *EmulatedNode) WiFiState() (WiFiState, bool) {
	e.mu.Lock()
	w, dir := e.WiFi, e.Dir
	e.mu.Unlock()
	if w == nil {
		return WiFiState{}, false
	}
	data, err := os.ReadFile(filepath.Join(dir, emulatorLogName))
	if err != nil {
		return WiFiState{}, true
	}
	return w.read(string(data)), true
}

func (w *WiFi) read(log string) WiFiState {
	st := WiFiState{Access: w.Access}
	if w.Access {
		st.ThisComputer = host(w.Station, 2)
	}
	for _, line := range strings.Split(log, "\n") {
		switch {
		case strings.HasPrefix(line, wifiSaysAPUp):
			rest := strings.TrimPrefix(line, wifiSaysAPUp)
			if name, ok := strings.CutSuffix(rest, " up"); ok {
				st.AccessPoint = name
				st.Page = fmt.Sprintf("http://127.0.0.1:%d/", w.PagePort)
			} else {
				st.AccessPoint, st.Page = "", ""
			}
		case strings.HasPrefix(line, wifiSaysAnswers):
			st.Network = strings.TrimPrefix(line, wifiSaysAnswers)
		case strings.HasPrefix(line, wifiSaysJoined):
			st.Joined, st.Why = true, ""
			st.Companion = fmt.Sprintf("127.0.0.1:%d", w.CompanionPort)
			st.Web = fmt.Sprintf("http://127.0.0.1:%d/", w.WebPort)
		case strings.HasPrefix(line, wifiSaysRefused):
			st.Joined, st.Companion, st.Web = false, "", ""
			st.Why = "the bench's access point found no password in this board's " +
				"build or settings that the board's proof matches, so it refused " +
				"the board as a real one would"
		}
	}
	return st
}

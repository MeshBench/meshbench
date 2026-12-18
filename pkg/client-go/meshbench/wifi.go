package meshbench

import (
	"context"
	"fmt"
)

// WiFi is what one board's own Wi-Fi is doing, and where it is reached.
type WiFi struct {
	Node string `json:"node"`
	// State is off, access_point, joining, joined or refused.
	State string `json:"state"`
	// AccessPoint is the network the board runs itself, and Page the
	// address its web page opens at on this computer while it does.
	AccessPoint string `json:"access_point"`
	Page        string `json:"page"`
	// Network is the name the bench's access point answered to, and
	// Companion the address an app connects to once the board has joined.
	Network   string `json:"network"`
	Companion string `json:"companion"`
	// Web reaches the board's port 80 while it is joined.
	Web string `json:"web"`
	// Access is whether the board's own connections go out, and
	// ThisComputer the address it reaches this computer at when they do.
	Access       bool   `json:"access"`
	ThisComputer string `json:"this_computer"`
	// Why is what the bench's access point refused.
	Why string `json:"why"`
}

// WiFiState is what the board's Wi-Fi is doing.
func (b Device) WiFiState(ctx context.Context) (WiFi, error) {
	var out struct {
		Boards []WiFi `json:"boards"`
	}
	if err := b.n.w.CallInto(ctx, "wifi.state", map[string]any{"node": b.n.name}, &out); err != nil {
		return WiFi{}, err
	}
	if len(out.Boards) == 0 {
		return WiFi{}, fmt.Errorf("meshbench: %s has no Wi-Fi the workbench reaches", b.n.name)
	}
	return out.Boards[0], nil
}

// SetWiFiAccess lets the board's own Wi-Fi connections out through this
// computer, or closes them. A running board restarts to take the change,
// keeping its settings; the answer says whether it did.
func (b Device) SetWiFiAccess(ctx context.Context, on bool) (restarted bool, err error) {
	var out struct {
		Restarted bool `json:"restarted"`
	}
	err = b.n.w.CallInto(ctx, "wifi.set", map[string]any{"node": b.n.name, "access": on}, &out)
	return out.Restarted, err
}

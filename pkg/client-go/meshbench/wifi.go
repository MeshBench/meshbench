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

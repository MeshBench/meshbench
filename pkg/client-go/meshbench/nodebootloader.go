package meshbench

import "context"

// Bootloader is what an emulated nRF52 board holds beneath its application.
type Bootloader struct {
	Node       string `json:"node"`
	Bootloader string `json:"bootloader"`
	SoftDevice string `json:"softdevice"`
	// From is "maker", "update" (an update installed it) or "none".
	From string `json:"from"`
	// Fits is false when the pinned build needs another SoftDevice and so
	// boots on its own.
	Fits bool `json:"fits"`
	// Protocol is the update protocol the bootloader takes over the air:
	// "legacy" (adafruit-nrfutil's packages), "secure" (Nordic Secure DFU)
	// or empty when the image says neither.
	Protocol string `json:"protocol"`
	Note     string `json:"note"`
}

// Bootloader says which bootloader and SoftDevice the board holds, and where
// they came from. A board keeps them when its application changes.
func (n Node) Bootloader(ctx context.Context) (Bootloader, error) {
	var out Bootloader
	return out, n.w.CallInto(ctx, "node.bootloader", map[string]any{"node": n.name}, &out)
}

// RestoreBootloader restarts the node with the maker's bootloader and
// SoftDevice back, as reflashing the factory image does. What the firmware
// stored is kept.
func (n Node) RestoreBootloader(ctx context.Context) error {
	return n.w.Do(ctx, "node.bootloader_restore", map[string]any{"node": n.name})
}

// UseBootloader restarts the node with its build behind the bootloader in the
// file at path, a .zip update package or a .hex with the SoftDevice in it, for
// a firmware that does not run behind the maker's. An empty path takes a
// chosen one away. The choice belongs to the build.
func (n Node) UseBootloader(ctx context.Context, path string) error {
	return n.w.Do(ctx, "node.bootloader_use", map[string]any{"node": n.name, "path": path})
}

package meshbench

import (
	"context"
	"fmt"
)

// BluetoothConnection is the workbench's Bluetooth link to one board.
type BluetoothConnection struct {
	Node string `json:"node"`
	// State is connecting, pairing, pin, open, failed or closed.
	State string `json:"state"`
	// Why is the reason it failed.
	Why     string `json:"why"`
	Address string `json:"address"`
	Paired  bool   `json:"paired"`
	// Update is ready where the board takes UpdateOverBluetooth, bootloader
	// where it booted without the bootloader that would, unknown where
	// MeshBench has none for it, and empty for a board that never will.
	Update string `json:"update"`
	// Sent and Total are how far an update has got, in bytes of the image.
	Sent  int `json:"sent"`
	Total int `json:"total"`
}

// ConnectBluetooth connects to the board's Bluetooth as a phone would and
// pairs with pin - the PIN on its screen - unless pin is empty. It answers
// once the connection is started; BluetoothState follows it to open, after
// which the board's companion is reachable wherever the bench serves it.
func (b Device) ConnectBluetooth(ctx context.Context, pin string) (BluetoothConnection, error) {
	params := map[string]any{"node": b.n.name}
	if pin != "" {
		params["pin"] = pin
	}
	var c BluetoothConnection
	return c, b.n.w.CallInto(ctx, "bluetooth.connect", params, &c)
}

// PairBluetooth connects as ConnectBluetooth does, for a board that draws a new
// PIN for each pairing: State becomes pin once the board shows it, and
// TypeBluetoothPIN hands it over.
func (b Device) PairBluetooth(ctx context.Context) (BluetoothConnection, error) {
	var c BluetoothConnection
	return c, b.n.w.CallInto(ctx, "bluetooth.connect", map[string]any{"node": b.n.name, "ask": true}, &c)
}

// TypeBluetoothPIN gives a board that is waiting the PIN it shows.
func (b Device) TypeBluetoothPIN(ctx context.Context, pin string) error {
	return b.n.w.Do(ctx, "bluetooth.pin", map[string]any{"node": b.n.name, "pin": pin})
}

// BluetoothState is what the board's Bluetooth connection is doing.
func (b Device) BluetoothState(ctx context.Context) (BluetoothConnection, error) {
	var out struct {
		Connections []BluetoothConnection `json:"connections"`
	}
	if err := b.n.w.CallInto(ctx, "bluetooth.state", map[string]any{"node": b.n.name}, &out); err != nil {
		return BluetoothConnection{}, err
	}
	if len(out.Connections) == 0 {
		return BluetoothConnection{}, fmt.Errorf("meshbench: %s has no Bluetooth connection", b.n.name)
	}
	return out.Connections[0], nil
}

// DisconnectBluetooth ends the board's Bluetooth connection.
func (b Device) DisconnectBluetooth(ctx context.Context) error {
	return b.n.w.Do(ctx, "bluetooth.disconnect", map[string]any{"node": b.n.name})
}

// UpdateOverBluetooth updates an nRF52 board's MeshCore from an update package
// - the .zip published beside each nRF52 build - as a phone's DFU app does. It
// answers once the update is started; BluetoothState follows Sent to Total
// and State to updated, or failed with Why.
func (b Device) UpdateOverBluetooth(ctx context.Context, path string) (BluetoothConnection, error) {
	var c BluetoothConnection
	return c, b.n.w.CallInto(ctx, "bluetooth.update", map[string]any{"node": b.n.name, "path": path}, &c)
}

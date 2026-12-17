package meshbench

import (
	"context"
	"fmt"
)

// BluetoothConnection is the workbench's Bluetooth link to one board.
type BluetoothConnection struct {
	Node string `json:"node"`
	// State is connecting, pairing, open, failed or closed.
	State string `json:"state"`
	// Why is the reason it failed.
	Why     string `json:"why"`
	Address string `json:"address"`
	Paired  bool   `json:"paired"`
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

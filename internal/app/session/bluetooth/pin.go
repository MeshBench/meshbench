package bluetooth

import (
	"context"
	"errors"
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	ble "github.com/MeshBench/meshbench/internal/firmware/emulated/bluetooth"
)

// passkeyFor is how a connection comes by its PIN: the one it was given, the
// one somebody will read off the board once it shows it, or none, which is a
// connection that does not pair.
func (c *connection) passkeyFor(pin uint32, havePIN, ask bool, say func(string)) ble.Passkey {
	switch {
	case havePIN:
		return ble.KnownPasskey(pin)
	case ask:
		return func(ctx context.Context) (uint32, error) { return c.waitForPIN(ctx, say) }
	}
	return nil
}

// waitForPIN holds the pairing until the PIN is typed, or the board stops
// waiting for it.
func (c *connection) waitForPIN(ctx context.Context, say func(string)) (uint32, error) {
	c.set(statePIN, "")
	say(fmt.Sprintf("%s: type the PIN it shows", c.node))
	select {
	case pin := <-c.typed:
		c.set(statePairing, "")
		return pin, nil
	case <-ctx.Done():
		return 0, errors.New("no PIN was typed")
	}
}

// typePIN hands over the PIN, if the board is waiting for one.
func (c *connection) typePIN(pin uint32) error {
	c.mu.Lock()
	waiting := c.state == statePIN
	c.mu.Unlock()
	if waiting {
		select {
		case c.typed <- pin:
			return nil
		default:
		}
	}
	return fmt.Errorf("%s is not waiting for a PIN; bluetooth.connect it with ask first", c.node)
}

func (cs *connections) registerPIN(st *state.Store) {
	st.Handle("bluetooth.pin", func(_ *state.World, p any) (any, error) {
		name, _ := session.StringField(p, "node")
		if name == "" {
			return nil, fmt.Errorf("bluetooth.pin needs a node")
		}
		pin, given, err := pinField(p)
		if err != nil {
			return nil, err
		}
		if !given {
			return nil, fmt.Errorf("bluetooth.pin needs the six-digit pin the board shows")
		}
		cs.mu.Lock()
		c, ok := cs.links[name]
		cs.mu.Unlock()
		if !ok {
			return nil, fmt.Errorf("%s has no Bluetooth connection", name)
		}
		if err := c.typePIN(pin); err != nil {
			return nil, err
		}
		return c.view(), nil
	})
}

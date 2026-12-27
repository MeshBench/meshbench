package bluetooth

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	ble "github.com/MeshBench/meshbench/internal/firmware/emulated/bluetooth"
	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// What a connection is doing, in the words bluetooth.state answers with.
const (
	stateConnecting = "connecting"
	statePairing    = "pairing"
	statePIN        = "pin"
	stateUnknown    = "unknown"
	stateOpen       = "open"
	stateFailed     = "failed"
	stateClosed     = "closed"
)

// advertWait is how long a connect waits for the board to advertise, in the
// run's time. A board advertises soon after booting, and the first connect is
// often asked for straight after Play.
const advertWait = time.Minute

// connection is the workbench's Bluetooth link to one board.
type connection struct {
	node string
	eng  *engine.Engine

	mu      sync.Mutex
	state   string
	why     string
	address string
	paired  bool
	// typed takes the PIN somebody reads off the board while it waits for it.
	typed   chan uint32
	central *ble.Central
	// sent and total are how far an update has got, in bytes of the image.
	sent, total int
	// bare is an update that leaves the board with no firmware to run.
	bare bool
	// first is when the first of it was sent, which the time left is judged
	// from: reaching the bootloader is a different wait.
	first     time.Time
	firstSent int
}

func (c *connection) set(state, why string) {
	c.mu.Lock()
	c.state, c.why = state, why
	c.mu.Unlock()
}

// closed says whether somebody has disconnected it.
func (c *connection) closed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state == stateClosed
}

// active says whether the connection is still trying or still up.
func (c *connection) active() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state == stateConnecting || c.state == statePairing || c.state == statePIN || c.state == stateOpen ||
		c.state == stateUpdating
}

// timeLeft is how long the rest will take at the pace so far, once there is
// enough of a pace to go by: a few seconds and a few kilobytes.
func timeLeft(sent, rest int, took time.Duration) (time.Duration, bool) {
	if sent < 4096 || took < 5*time.Second || rest <= 0 {
		return 0, false
	}
	return time.Duration(float64(took) * float64(rest) / float64(sent)), true
}

func (c *connection) view() map[string]any {
	c.mu.Lock()
	defer c.mu.Unlock()
	v := map[string]any{"node": c.node, "state": c.state, "why": c.why,
		"address": c.address, "paired": c.paired}
	if c.total > 0 {
		v["sent"], v["total"] = c.sent, c.total
		if left, ok := timeLeft(c.sent-c.firstSent, c.total-c.sent, time.Since(c.first)); ok && c.state == stateUpdating {
			v["left_s"] = int(left.Seconds())
		}
	}
	if c.bare && c.state == stateUpdated {
		v["needs_firmware"] = true
	}
	return v
}

// run connects, pairs, and opens the board's serial
// service as the node's companion stream, so that every way the bench
// serves a companion - TCP, a serial port, USB, the companion tab - reaches
// this one over Bluetooth.
func (c *connection) run(air ble.Radio, passkey ble.Passkey, say func(string)) {
	central, err := c.dial(air)
	if err == nil && passkey != nil {
		c.set(statePairing, "")
		err = central.Secure(passkey)
		if errors.Is(err, ble.ErrSecureOnly) {
			central.Link.Close()
			if central, err = c.dial(air); err == nil {
				err = central.SecureConnections(passkey)
			}
		}
		if err == nil {
			c.mu.Lock()
			c.paired = true
			c.mu.Unlock()
		}
	}
	if err != nil {
		c.fail(central, err, say)
		return
	}
	if _, err := central.ATT.ExchangeMTU(ble.MTU); err != nil {
		c.fail(central, err, say)
		return
	}
	serial, err := ble.OpenSerialService(central.ATT)
	if err != nil {
		c.fail(central, err, say)
		return
	}
	c.eng.SetCompanionStream(c.node, serial)
	c.set(stateOpen, "")
	say(fmt.Sprintf("%s: connected over Bluetooth; its companion is reachable wherever the bench serves it", c.node))
	<-central.Link.Done()
	c.eng.SetCompanionStream(c.node, nil)
	if errors.Is(central.Link.Err(), ble.ErrClosed) {
		c.set(stateClosed, "")
		return
	}
	c.set(stateFailed, central.Link.Err().Error())
	say(fmt.Sprintf("%s: Bluetooth connection lost: %v", c.node, central.Link.Err()))
}

// dial waits for the board to advertise and connects to it.
func (c *connection) dial(air ble.Radio) (*ble.Central, error) {
	ctx, stop := patience(c.eng, advertWait, c.closed)
	defer stop()
	central, err := air.Dial(ctx)
	if err != nil {
		return nil, err
	}
	adv := central.Advert().Address
	c.mu.Lock()
	c.central = central
	c.address = fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X", adv[5], adv[4], adv[3], adv[2], adv[1], adv[0])
	c.mu.Unlock()
	return central, nil
}

func (c *connection) fail(central *ble.Central, err error, say func(string)) {
	if central != nil {
		central.Link.Close()
	}
	if c.closed() {
		return
	}
	c.set(stateFailed, err.Error())
	say(fmt.Sprintf("%s: Bluetooth: %v", c.node, err))
}

// close ends the connection, if it got as far as one.
func (c *connection) close() {
	c.mu.Lock()
	central := c.central
	c.mu.Unlock()
	if central != nil {
		central.Link.Close()
	}
	c.set(stateClosed, "")
}

// sayer reports from the connection's goroutine, after the verb that started
// it has answered.
func sayer(st *state.Store) func(string) {
	return func(msg string) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = st.Do(ctx, "ui.said", msg)
	}
}

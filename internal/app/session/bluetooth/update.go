package bluetooth

import (
	"errors"
	"fmt"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	ble "github.com/MeshBench/meshbench/internal/firmware/emulated/bluetooth"
	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// What an update is doing, in the words bluetooth.state answers with.
const (
	stateUpdating = "updating"
	stateUpdated  = "updated"
)

// jumpWait is how long an application gets to restart into its bootloader
// and drop the link on its way.
const jumpWait = 30 * time.Second

// startUpdate checks a bluetooth.update before anything is typed to the board,
// and starts it.
func (cs *connections) startUpdate(eng *engine.Engine, name, path string, say func(string)) (*connection, error) {
	n, found := eng.NodeByName(name)
	if !found || n.Firmware == nil {
		return nil, fmt.Errorf("%s is not running", name)
	}
	switch updateReadiness(n) {
	case "":
		return nil, fmt.Errorf("%s is not an nRF52 board, and only those update over Bluetooth: "+
			"an ESP32 board updates over Wi-Fi, from the web page start ota opens", name)
	case "unknown":
		return nil, fmt.Errorf("%s has no bootloader MeshBench can fetch for a %s yet, and without one "+
			"nothing on the board takes an update over Bluetooth", name, n.Spec().Firmware.Board)
	case "bootloader":
		return nil, fmt.Errorf("%s booted without its bootloader, which is what takes an update over "+
			"Bluetooth: fetch the %s bootloader in Resources (resource.fetch), then restart the node", name, n.Spec().Firmware.Board)
	}
	air, _ := airOf(n).(*ble.Air) // updateReadiness answered for an nRF52's air
	pkg, err := ble.ReadDFUPackage(path)
	if err != nil {
		return nil, err
	}
	cs.mu.Lock()
	defer cs.mu.Unlock()
	if old, ok := cs.links[name]; ok && old.active() && old.eng == eng {
		return nil, fmt.Errorf("%s is already connected over Bluetooth, or being updated; "+
			"bluetooth.disconnect it first", name)
	}
	c := &connection{node: name, eng: eng, state: stateUpdating, total: pkg.Size()}
	cs.links[name] = c
	go c.update(air, n.Firmware.Bridge.TypeLine, pkg, say)
	return c, nil
}

// update tells the application to offer its DFU service, connects to it,
// sends it into its bootloader, connects to that and sends the image.
func (c *connection) update(air *ble.Air, typeLine func(string) error, pkg ble.DFUPackage, say func(string)) {
	if err := typeLine("start ota"); err != nil {
		c.set(stateFailed, err.Error())
		return
	}
	app, err := c.dfuOn(air)
	if err != nil {
		c.failUpdate(err, say)
		return
	}
	app.dfu.Jump()
	select {
	case <-app.central.Link.Done():
	case <-time.After(jumpWait):
		app.central.Link.Close()
		c.failUpdate(errors.New("the application did not restart into its bootloader"), say)
		return
	}
	done := 0
	for i, part := range pkg.Parts {
		if i > 0 {
			say(fmt.Sprintf("%s: %s sent; sending the %s to the bootloader it restarted into",
				c.node, pkg.Parts[i-1].Name(), part.Name()))
		}
		if err := c.sendPart(air, part, done); err != nil {
			c.failUpdate(fmt.Errorf("the %s: %w", part.Name(), err), say)
			return
		}
		done += len(part.Image)
	}
	c.set(stateUpdated, "")
	say(fmt.Sprintf("%s: updated over Bluetooth; it is restarting into what it now holds", c.node))
}

// sendPart connects to the bootloader and takes it through one part. A part
// that replaces the bootloader leaves the board restarting into the new one,
// which is what the next part, if any, is sent to: a new bootloader that does
// not offer the legacy DFU service is refused by name when it is dialled.
func (c *connection) sendPart(air *ble.Air, part ble.DFUPart, before int) error {
	boot, err := c.dfuOn(air)
	if err != nil {
		return fmt.Errorf("the bootloader: %w", err)
	}
	err = boot.dfu.Send(part, func(sent, _ int) {
		c.mu.Lock()
		c.sent = before + sent
		c.mu.Unlock()
	})
	if err != nil {
		boot.central.Link.Close()
		return err
	}
	// What the board restarts into need not advertise, so nothing may end
	// the link from the board's side once it has gone.
	select {
	case <-boot.central.Link.Done():
	case <-time.After(jumpWait):
		boot.central.Link.Close()
	}
	return nil
}

// dfuLink is one connection with its DFU service open.
type dfuLink struct {
	central *ble.Central
	dfu     *ble.DFU
}

// dfuOn connects to whatever the board is advertising and opens its DFU
// service, pairing first where the service asks for it. A board without a
// screen pairs with no PIN.
func (c *connection) dfuOn(air *ble.Air) (dfuLink, error) {
	central, err := air.Dial(advertWait)
	if err != nil {
		return dfuLink{}, err
	}
	c.mu.Lock()
	c.central = central
	c.mu.Unlock()
	dfu, err := ble.OpenDFU(central.ATT)
	if errors.Is(err, ble.ErrNeedsPairing) {
		if err = central.Secure(0); err == nil {
			dfu, err = ble.OpenDFU(central.ATT)
		}
	}
	if err != nil {
		central.Link.Close()
		return dfuLink{}, err
	}
	return dfuLink{central: central, dfu: dfu}, nil
}

func (c *connection) failUpdate(err error, say func(string)) {
	c.set(stateFailed, err.Error())
	say(fmt.Sprintf("%s: update over Bluetooth failed: %v", c.node, err))
}

// registerUpdate adds bluetooth.update.
func (cs *connections) registerUpdate(st *state.Store, live func() *engine.Engine, say func(string)) {
	st.Handle("bluetooth.update", func(w *state.World, p any) (any, error) {
		m, _ := p.(map[string]any)
		name, _ := m["node"].(string)
		path, _ := m["path"].(string)
		if name == "" || path == "" {
			return nil, fmt.Errorf("bluetooth.update needs a node and the path of an update package (.zip)")
		}
		c, err := cs.startUpdate(live(), name, path, say)
		if err != nil {
			return nil, err
		}
		w.Say(fmt.Sprintf("%s: updating over Bluetooth", name))
		return c.view(), nil
	})
}

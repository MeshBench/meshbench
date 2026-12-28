package bluetooth

import (
	"errors"
	"fmt"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
	ble "github.com/MeshBench/meshbench/internal/firmware/emulated/bluetooth"
	"github.com/MeshBench/meshbench/internal/sim/engine"
)

// What an update is doing, in the words bluetooth.state answers with.
const (
	stateUpdating = "updating"
	stateUpdated  = "updated"
)

// copyWait is how long a bootloader that has taken a new bootloader may take
// to copy it into place and start it: the MBR copies a word at a time, which
// an emulated board takes minutes over.
const copyWait = 10 * time.Minute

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
	board, _ := n.Firmware.Backend.(updateMode)
	if board == nil {
		return nil, fmt.Errorf("%s cannot be put into its bootloader from the bench", name)
	}
	pkg, err := ble.ReadDFUPackage(path)
	if err != nil {
		return nil, err
	}
	if err := packageFits(name, pkg, board.UpdateProtocol()); err != nil {
		return nil, err
	}
	cs.mu.Lock()
	defer cs.mu.Unlock()
	if old, ok := cs.links[name]; ok && old.active() && old.eng == eng {
		return nil, fmt.Errorf("%s is already connected over Bluetooth, or being updated; "+
			"bluetooth.disconnect it first", name)
	}
	c := &connection{node: name, eng: eng, state: stateUpdating, total: pkg.Size(), bare: pkg.LeavesNoApplication()}
	cs.links[name] = c
	go c.update(air, board.EnterUpdateMode, pkg, say)
	return c, nil
}

// update puts the board into its bootloader's update mode, as its DFU
// button does, and sends each part of the package to the bootloader it finds.
func (c *connection) update(air *ble.Air, enter func() error, pkg ble.DFUPackage, say func(string)) {
	if err := enter(); err != nil {
		c.failUpdate(err, say)
		return
	}
	done := 0
	for i, part := range pkg.Parts {
		if i > 0 {
			say(fmt.Sprintf("%s: %s sent; sending the %s to the bootloader it restarted into",
				c.node, pkg.Parts[i-1].Name(), part.Name()))
		}
		if err := c.sendPart(air, part, done, i > 0, pkg.Secure); err != nil {
			c.failUpdate(fmt.Errorf("the %s: %w", part.Name(), err), say)
			return
		}
		done += len(part.Image)
	}
	c.set(stateUpdated, "")
	if c.bare {
		say(fmt.Sprintf("%s: the new bootloader is on, and the board has no firmware until one is put back", c.node))
		return
	}
	say(fmt.Sprintf("%s: updated over Bluetooth; it is restarting into what it now holds", c.node))
}

// sendPart connects to the bootloader and takes it through one part. A part
// that replaces the bootloader leaves the board restarting into the new one,
// which is what the next part, if any, is sent to: a new bootloader that does
// not offer the legacy DFU service is refused by name when it is dialled.
func (c *connection) sendPart(air *ble.Air, part ble.DFUPart, before int, after, secure bool) error {
	// After a part that replaced the bootloader, the old one copies the new
	// into place before it starts, which an emulated board takes minutes over.
	wait := advertWait
	if after {
		wait = copyWait
	}
	boot, err := c.dfuOn(air, wait, secure)
	if err != nil {
		return fmt.Errorf("reaching the bootloader: %w", err)
	}
	err = boot.dfu.Send(part, func(sent, _ int) {
		c.mu.Lock()
		c.sent = before + sent
		if c.first.IsZero() {
			c.first, c.firstSent = time.Now(), c.sent
		}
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

// dfuSender takes a bootloader through one part of a package, in whichever
// protocol it speaks.
type dfuSender interface {
	Send(ble.DFUPart, func(sent, total int)) error
}

// dfuLink is one connection with its DFU service open.
type dfuLink struct {
	central *ble.Central
	dfu     dfuSender
}

// dfuOn connects to whatever the board is advertising and opens its DFU
// service, pairing first where the service asks for it. A board without a
// screen pairs with no PIN.
func (c *connection) dfuOn(air *ble.Air, wait time.Duration, secure bool) (dfuLink, error) {
	ctx, stop := patience(c.eng, wait, c.closed)
	defer stop()
	central, err := air.Dial(ctx)
	if err != nil {
		return dfuLink{}, err
	}
	c.mu.Lock()
	c.central = central
	c.mu.Unlock()
	dfu, err := openSender(central.ATT, secure)
	if errors.Is(err, ble.ErrNeedsPairing) {
		if err = central.Secure(ble.KnownPasskey(0)); err == nil {
			dfu, err = openSender(central.ATT, secure)
		}
	}
	if err != nil {
		central.Link.Close()
		return dfuLink{}, err
	}
	return dfuLink{central: central, dfu: dfu}, nil
}

// openSender opens the DFU service of the protocol the package was made for,
// naming the mismatch when the bootloader speaks the other one: a part that
// replaced the bootloader can leave one that does.
func openSender(att *ble.ATT, secure bool) (dfuSender, error) {
	if secure {
		d, err := ble.OpenSecureDFU(att)
		if errors.Is(err, ble.ErrNoDFUService) {
			return nil, fmt.Errorf("%w; the package is a Secure DFU one, which only a secure bootloader takes", err)
		}
		return d, err
	}
	d, err := ble.OpenDFU(att)
	if errors.Is(err, ble.ErrNoDFUService) {
		return nil, fmt.Errorf("%w; the package is a legacy one, which only a bootloader speaking legacy DFU takes", err)
	}
	return d, err
}

// updateMode is a board MeshBench can put into its bootloader's update mode.
type updateMode interface {
	UpdateProtocol() emulated.DFUProtocol
	EnterUpdateMode() error
}

// packageFits refuses a package made for the other protocol than the board's
// bootloader speaks, before anything is sent.
func packageFits(name string, pkg ble.DFUPackage, speaks emulated.DFUProtocol) error {
	switch {
	case speaks == "":
		return fmt.Errorf("%s's bootloader offers no update over the air that MeshBench speaks", name)
	case pkg.Secure && speaks != emulated.DFUSecure:
		return fmt.Errorf("this is a Nordic Secure DFU package, and %s's bootloader takes legacy DFU packages "+
			"(adafruit-nrfutil's) only", name)
	case !pkg.Secure && speaks != emulated.DFULegacy:
		return fmt.Errorf("this is a legacy DFU package, and %s's bootloader takes Nordic Secure DFU packages "+
			"(signed, nrfutil's) only", name)
	}
	return nil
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

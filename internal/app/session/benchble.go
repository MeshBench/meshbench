// Serving a node over this computer's own Bluetooth adapter.
//
// The node is served over TCP as usual and internal/app/benchble connects to
// that port and advertises MeshCore's companion service, so a phone finds the
// simulated node the way it finds a radio. The peripheral holds no simulation
// state, and it stops when the port closes, so dropping the endpoint drops it
// too.
//
// What a phone reaches is the node's companion, whichever transport the node
// itself has: a native node's serial port, or an emulated board's own
// companion carried by the workbench.
package session

import (
	"fmt"
	"net"

	"github.com/MeshBench/meshbench/internal/app/benchble"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	ble "github.com/MeshBench/meshbench/internal/firmware/emulated/bluetooth"
)

// serveBLE serves a node over TCP and puts a Bluetooth peripheral in front of
// it.
func (s *Sim) serveBLE(name, local string) (state.Endpoint, string, error) {
	if err := s.companionReachable(name); err != nil {
		return state.Endpoint{}, "", err
	}
	ep, moved, err := s.serve(name, "tcp")
	if err != nil {
		return state.Endpoint{}, "", err
	}
	l, ok := s.servedLink(name)
	if !ok {
		return state.Endpoint{}, "", fmt.Errorf("%s was served and is not now", name)
	}
	_, port, err := net.SplitHostPort(l.Addr)
	if err != nil {
		return state.Endpoint{}, "", err
	}
	if local == "" {
		local = "MSIM-" + firmware.SafeNodeName(name)
	}
	p, err := benchble.Serve(local, "127.0.0.1:"+port)
	if err != nil {
		s.stopServing(name)
		return state.Endpoint{}, "", err
	}
	gen := s.setBLE(name, p)
	go func() {
		<-p.Done()
		s.clearBLE(name, gen)
	}()
	ep.Kind, ep.Addr, ep.Addrs = "ble", p.Local, nil
	return ep, moved, nil
}

// companionReachable refuses a board whose companion is on its own Bluetooth
// while the workbench has not connected to it: its serial port carries only
// a console, so a phone would reach nothing.
func (s *Sim) companionReachable(name string) error {
	if s.eng == nil {
		return nil
	}
	n, ok := s.eng.NodeByName(name)
	if !ok || n.Firmware == nil {
		return nil
	}
	bt, ok := n.Firmware.Backend.(interface{ BluetoothRadio() ble.Radio })
	if !ok || bt.BluetoothRadio() == nil || s.eng.HasCompanionStream(name) {
		return nil
	}
	return fmt.Errorf("%s's companion is on its own Bluetooth, and the workbench is not connected to it: "+
		"connect to it first (Connect over Bluetooth, with the PIN its screen shows; bluetooth.connect), "+
		"then serve it to a phone", name)
}

// bleRun is one peripheral advertising a node.
type bleRun struct {
	p   *benchble.Peripheral
	gen uint64
}

// setBLE records the peripheral a node is served through, and returns the
// number that names this run.
func (s *Sim) setBLE(name string, p *benchble.Peripheral) uint64 {
	s.servedMu.Lock()
	defer s.servedMu.Unlock()
	if s.bleNames == nil {
		s.bleNames = map[string]bleRun{}
	}
	s.bleGen++
	s.bleNames[name] = bleRun{p: p, gen: s.bleGen}
	return s.bleGen
}

// clearBLE forgets that a node is served over BLE: whatever run it is with gen
// zero, as a re-serve or a drop does, or only run gen, as a peripheral that
// has exited does, so it cannot clear a newer run's name.
func (s *Sim) clearBLE(name string, gen uint64) {
	s.servedMu.Lock()
	defer s.servedMu.Unlock()
	if r, ok := s.bleNames[name]; ok && (gen == 0 || r.gen == gen) {
		delete(s.bleNames, name)
	}
}

// bleName is the name a node is advertised under, if it is.
func (s *Sim) bleName(name string) (string, bool) {
	s.servedMu.Lock()
	defer s.servedMu.Unlock()
	r, ok := s.bleNames[name]
	if !ok {
		return "", false
	}
	return r.p.Local, true
}

// asBLE is an endpoint as a client sees it when the node is in front of a
// Bluetooth peripheral: reached by the advertised name, and attached when a
// phone is - the TCP port underneath is the peripheral's, not a client's.
func (s *Sim) asBLE(ep state.Endpoint) state.Endpoint {
	s.servedMu.Lock()
	r, ok := s.bleNames[ep.Node]
	s.servedMu.Unlock()
	if ok {
		ep.Kind, ep.Addr, ep.Addrs, ep.Attached = "ble", r.p.Local, nil, r.p.Subscribed()
	}
	return ep
}

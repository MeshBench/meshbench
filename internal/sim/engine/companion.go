package engine

import (
	"fmt"
	"io"

	"github.com/MeshBench/meshbench/internal/mesh/companion"
)

// nodeSerial is one node's UART, as the companion transports need it.
//
// A thin adapter and nothing more. MeshCore's own framing — '>' or '<' then a
// little-endian length — is already in these bytes; the transports move them
// unaltered, which is the entire fix for a companion link that no real client
// could parse.
type nodeSerial struct {
	eng     *Engine
	node    *Node
	release func()
}

func (s *nodeSerial) Write(b []byte) error {
	if s.node.Firmware == nil {
		return fmt.Errorf("engine: %s runs no firmware", s.node.specRef().Name)
	}
	// A client outside the simulation writes when it likes, on the wall
	// clock, so the step this lands before is the host's choice. Counted so
	// the run can say it.
	s.eng.externalInputs.Add(1)
	return s.eng.CompanionStream(s.node).Type(b)
}

// ExternalInputs is how many writes have reached a served companion from a
// client outside the simulation since the engine was built.
func (e *Engine) ExternalInputs() int64 { return e.externalInputs.Load() }

func (s *nodeSerial) Attach(w io.Writer) {
	if s.node.Firmware == nil {
		return
	}
	if s.release != nil {
		s.release()
	}
	// Exclusive, like a USB cable: the workbench console re-attaches itself
	// every frame, and without a claim it would take the port back from the
	// client on the next one.
	s.release = s.eng.CompanionStream(s.node).Claim(w)
}

func (s *nodeSerial) Detach() {
	if s.release != nil {
		s.release()
		s.release = nil
	}
}

// CompanionLink is a live connection to one node's companion interface.
type CompanionLink struct {
	Node string
	// Kind is "tcp" or "serial", and Addr is the port or device path — what a
	// client is actually pointed at.
	Kind string
	Addr string

	closer io.Closer
}

// Attached reports whether a client currently holds the link.
func (c *CompanionLink) Attached() bool {
	if a, ok := c.closer.(interface{ Attached() bool }); ok {
		return a.Attached()
	}
	return false
}

func (c *CompanionLink) Close() error {
	if c.closer == nil {
		return nil
	}
	return c.closer.Close()
}

// ServeCompanionTCP exposes a node's companion interface on a TCP port.
func (e *Engine) ServeCompanionTCP(name, addr string) (*CompanionLink, error) {
	n, err := e.companionNode(name)
	if err != nil {
		return nil, err
	}
	l, err := companion.ListenTCP(addr, &nodeSerial{eng: e, node: n})
	if err != nil {
		return nil, err
	}
	return &CompanionLink{Node: name, Kind: "tcp", Addr: l.Addr(), closer: l}, nil
}

// ServeCompanionSerial exposes a node as a virtual serial device.
//
// The transport that makes client software believe: a real character device the
// operating system hands out, so anything that opens a serial port attaches
// without knowing it is talking to a simulation.
func (e *Engine) ServeCompanionSerial(name string) (*CompanionLink, error) {
	n, err := e.companionNode(name)
	if err != nil {
		return nil, err
	}
	l, err := companion.OpenSerial(&nodeSerial{eng: e, node: n})
	if err != nil {
		return nil, err
	}
	return &CompanionLink{Node: name, Kind: "serial", Addr: l.Path(), closer: l}, nil
}

func (e *Engine) companionNode(name string) (*Node, error) {
	n, ok := e.NodeByName(name)
	if !ok {
		return nil, fmt.Errorf("engine: no node %q", name)
	}
	if n.Firmware == nil {
		return nil, fmt.Errorf("engine: %s runs no firmware, so it has no companion "+
			"interface to expose; start firmware first", name)
	}
	return n, nil
}

// LinkForTest is a served link with nobody, or somebody, on it.
//
// The closer is unexported and the real ones are a listener and a pty, which
// is more apparatus than a test about the rule for taking a port needs. The
// rule turns on Attached alone, so this is exactly the part a test wants to
// set. Exported because the rule lives in the session and this package does
// not see its tests.
func LinkForTest(node string, attached bool) *CompanionLink {
	return &CompanionLink{Node: node, Kind: "tcp", Addr: "127.0.0.1:1",
		closer: fakeHolder(attached)}
}

// fakeHolder stands in for a listener, answering only whether a client holds
// it.
type fakeHolder bool

func (f fakeHolder) Attached() bool { return bool(f) }
func (fakeHolder) Close() error     { return nil }

// CompanionStream is the byte stream a node's companion speaks, in
// MeshCore's serial framing: written with Type, read by whoever Claims it.
// The firmware's serial port is one; a Bluetooth companion's serial service
// is another.
type CompanionStream interface {
	Type(b []byte) error
	Claim(w io.Writer) func()
}

// SetCompanionStream carries a node's companion over cs from now on, or back
// over its serial port when cs is nil. A Bluetooth companion has no
// companion on its serial port, only a console, so until somebody connects
// to it there is nothing for a client to reach.
func (e *Engine) SetCompanionStream(name string, cs CompanionStream) {
	e.streamsMu.Lock()
	defer e.streamsMu.Unlock()
	if cs == nil {
		delete(e.streams, name)
		return
	}
	if e.streams == nil {
		e.streams = map[string]CompanionStream{}
	}
	e.streams[name] = cs
}

// CompanionStream is where a running node's companion is reached.
func (e *Engine) CompanionStream(n *Node) CompanionStream {
	e.streamsMu.Lock()
	cs, ok := e.streams[n.specRef().Name]
	e.streamsMu.Unlock()
	if ok {
		return cs
	}
	return n.Firmware.Bridge
}

// HasCompanionStream says whether a node's companion has been moved off its
// serial port, to a Bluetooth link somebody opened.
func (e *Engine) HasCompanionStream(name string) bool {
	e.streamsMu.Lock()
	defer e.streamsMu.Unlock()
	_, ok := e.streams[name]
	return ok
}

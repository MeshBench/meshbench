// Package benchble puts a node on this computer's own Bluetooth adapter as a
// peripheral offering MeshCore's companion service, so an unmodified phone
// app finds it and connects the way it would to a radio.
//
// It holds no simulation state. It is a client of the node's TCP companion
// port like any other, so the rule that a real client pins the clock to real
// time stays the session's, and it ends when that port closes. Each platform
// supplies the same three calls - airOpen, airNotify, airClose - from the
// system's own Bluetooth stack: BlueZ over D-Bus on Linux, WinRT on Windows,
// CoreBluetooth on macOS. None needs a driver or a dongle.
package benchble

import (
	"context"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/MeshBench/meshbench/internal/diag"
)

// The UUIDs are MeshCore's own, as its firmware advertises them and the
// companion apps look for them.
const (
	serviceUUID = "6e400001-b5a3-f393-e0a9-e50e24dcca9e"
	// rxUUID is written by the phone; txUUID notifies it.
	rxUUID = "6e400002-b5a3-f393-e0a9-e50e24dcca9e"
	txUUID = "6e400003-b5a3-f393-e0a9-e50e24dcca9e"
)

// One node at a time: an adapter advertises one peripheral to a phone, and
// Windows cannot take a service back once it is offered.
var (
	mu      sync.Mutex
	current *Peripheral
	// subscribed is whether a phone is taking the node's output, as the
	// system's stack reports it.
	subscribed atomic.Bool
)

// Peripheral is one node being advertised.
type Peripheral struct {
	// Node is the node's own name. Windows advertises the computer's name
	// instead of one of ours, so Local alone does not say whose this is.
	Node string
	// Local is the name a phone sees it under.
	Local string
	conn  net.Conn
	done  chan struct{}
}

// Serve advertises node under local, carrying its companion over the TCP
// port at addr, until that port closes.
func Serve(node, local, addr string) (*Peripheral, error) {
	mu.Lock()
	defer mu.Unlock()
	if current != nil {
		return nil, fmt.Errorf("this computer's Bluetooth already carries %s, and it carries one node at a time: stop serving %s first", current.Node, current.Node)
	}
	d := net.Dialer{Timeout: 5 * time.Second}
	conn, err := d.DialContext(context.Background(), "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("reaching the node's port: %w", err)
	}
	if err := airOpen(local); err != nil {
		_ = conn.Close()
		return nil, err
	}
	p := &Peripheral{Node: node, Local: advertisedAs(local), conn: conn, done: make(chan struct{})}
	current = p
	subscribed.Store(false)
	go p.pump()
	return p, nil
}

// Subscribed says whether a phone is connected and taking the node's output.
func (p *Peripheral) Subscribed() bool {
	select {
	case <-p.done:
		return false
	default:
		return subscribed.Load()
	}
}

// Done is closed once the peripheral has stopped advertising.
func (p *Peripheral) Done() <-chan struct{} { return p.done }

// pump carries the node's output to the phone, a frame to a notification,
// and stops advertising when the port closes.
func (p *Peripheral) pump() {
	var d deframer
	buf := make([]byte, 4096)
	for {
		n, err := p.conn.Read(buf)
		for _, f := range d.feed(buf[:n]) {
			// Output before a phone subscribes is dropped rather than kept,
			// as the TCP and USB transports do: a client that connects late
			// wants what happens next, not a replay since boot.
			if err := airNotify(f); err != nil {
				diag.Printf("bluetooth", "notify %s: %v", p.Local, err)
			}
		}
		if err != nil {
			break
		}
	}
	if err := airClose(); err != nil {
		diag.Printf("bluetooth", "stop advertising %s: %v", p.Local, err)
	}
	mu.Lock()
	current = nil
	mu.Unlock()
	close(p.done)
}

// deliver hands what the phone wrote to the node being served, framed for its
// port. A write with no node behind it has nowhere to go.
func deliver(frame []byte) {
	mu.Lock()
	p := current
	mu.Unlock()
	if p != nil {
		_, _ = p.conn.Write(frameIn(frame))
	}
}

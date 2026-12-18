package usbip

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"sort"
	"sync"
	"time"
)

// Server offers devices to a USB/IP client on this computer.
//
// Loopback only: an attached device is a serial line into a node, and a
// USB/IP port open to the network would hand that line to anyone who can
// reach it. One device per bus id, numbered 1-1, 1-2 and so on, in the order
// they were added; a client attaches one by that id.
type Server struct {
	ln   net.Listener
	mu   sync.Mutex
	devs map[string]*Device
	next int
	// busy is the bus ids a client has imported: one host at a time, as a
	// cable is plugged into one computer.
	busy map[string]net.Conn
	// frame is how long the node's writes are gathered before they go out,
	// usbFrame but for a test on a loaded machine, which widens it: what such
	// a test checks is the gathering, not the length.
	frame time.Duration
}

// Listen starts a server on addr, which should be a loopback address.
func Listen(addr string) (*Server, error) {
	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("usbip: %w", err)
	}
	s := &Server{ln: ln, devs: map[string]*Device{}, busy: map[string]net.Conn{}, frame: usbFrame}
	go s.accept()
	return s, nil
}

// Addr is where the server listens.
func (s *Server) Addr() string { return s.ln.Addr().String() }

// Close stops the server and drops every attached host.
func (s *Server) Close() error {
	s.mu.Lock()
	for _, c := range s.busy {
		_ = c.Close()
	}
	s.mu.Unlock()
	return s.ln.Close()
}

// Add offers d and returns its bus id.
func (s *Server) Add(d *Device) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	id := fmt.Sprintf("1-%d", s.next)
	d.wake = make(chan struct{}, 1)
	s.devs[id] = d
	return id
}

// Remove withdraws a device; a host that had it attached sees it unplugged.
func (s *Server) Remove(id string) {
	s.mu.Lock()
	d := s.devs[id]
	delete(s.devs, id)
	c := s.busy[id]
	delete(s.busy, id)
	s.mu.Unlock()
	if d != nil {
		d.mu.Lock()
		d.closed = true
		d.mu.Unlock()
	}
	if c != nil {
		_ = c.Close()
	}
}

// Attached reports whether a host has imported the device.
func (s *Server) Attached(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.busy[id] != nil
}

func (s *Server) accept() {
	for {
		c, err := s.ln.Accept()
		if err != nil {
			return
		}
		go s.serve(c)
	}
}

func (s *Server) serve(c net.Conn) {
	defer func() { _ = c.Close() }()
	var op [8]byte
	if _, err := io.ReadFull(c, op[:]); err != nil {
		return
	}
	switch binary.BigEndian.Uint16(op[2:]) {
	case opReqDevlist:
		_, _ = c.Write(s.devlist())
	case opReqImport:
		var bus [32]byte
		if _, err := io.ReadFull(c, bus[:]); err != nil {
			return
		}
		id := cstring(bus[:])
		d, n := s.claim(id, c)
		rep := make([]byte, 8, 8+deviceRecordBytes+interfaceBytes)
		binary.BigEndian.PutUint16(rep[0:], version)
		binary.BigEndian.PutUint16(rep[2:], opRepImport)
		if d == nil {
			binary.BigEndian.PutUint32(rep[4:], 1)
			_, _ = c.Write(rep)
			return
		}
		_, _ = c.Write(append(rep, deviceRecord(id, 1, uint32(n), d, false)...))
		(&session{c: c, d: d, frame: s.frame}).run()
		s.mu.Lock()
		if s.busy[id] == c {
			delete(s.busy, id)
		}
		s.mu.Unlock()
	}
}

// claim takes a device for one host, refusing one already taken.
func (s *Server) claim(id string, c net.Conn) (*Device, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.devs[id]
	if d == nil || s.busy[id] != nil {
		return nil, 0
	}
	s.busy[id] = c
	var n int
	_, _ = fmt.Sscanf(id, "1-%d", &n)
	return d, n
}

func (s *Server) devlist() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := make([]string, 0, len(s.devs))
	for id := range s.devs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	b := make([]byte, 12, 12+len(ids)*(deviceRecordBytes+2*interfaceBytes))
	binary.BigEndian.PutUint16(b[0:], version)
	binary.BigEndian.PutUint16(b[2:], opRepDevlist)
	binary.BigEndian.PutUint32(b[8:], uint32(len(ids)))
	for _, id := range ids {
		var n int
		_, _ = fmt.Sscanf(id, "1-%d", &n)
		b = append(b, deviceRecord(id, 1, uint32(n), s.devs[id], true)...)
	}
	return b
}

func cstring(b []byte) string {
	for i, c := range b {
		if c == 0 {
			return string(b[:i])
		}
	}
	return string(b)
}

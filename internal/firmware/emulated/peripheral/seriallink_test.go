package peripheral

import (
	"bytes"
	"context"
	"net"
	"sync"
	"testing"
	"time"
)

type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

// A socket that appears late, as one does when several emulators start at once
// on a busy machine, is still connected to, and a write made while it is
// missing lands once it is there.
func TestASerialPortThatAppearsLateIsStillReached(t *testing.T) {
	if testing.Short() {
		t.Skip("waits past the old ten-second window")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close() // nothing listens until the "emulator" starts

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	link := DialSerial(ctx, addr, &lockedBuffer{})
	defer func() { _ = link.Close() }()

	got := make(chan []byte, 1)
	go func() {
		// Past the ten seconds the link used to give up after.
		time.Sleep(11 * time.Second)
		l, err := net.Listen("tcp", addr)
		if err != nil {
			got <- nil
			return
		}
		defer func() { _ = l.Close() }()
		c, err := l.Accept()
		if err != nil {
			got <- nil
			return
		}
		defer func() { _ = c.Close() }()
		buf := make([]byte, 16)
		n, _ := c.Read(buf)
		got <- buf[:n]
	}()

	if _, err := link.Write([]byte("ver\r\n")); err != nil {
		t.Fatalf("write before the port existed: %v", err)
	}
	select {
	case b := <-got:
		if string(b) != "ver\r\n" {
			t.Fatalf("node read %q, want %q", b, "ver\r\n")
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the late port never received the write")
	}
}

// A port that never appears still fails, after the patience runs out.
func TestASerialPortThatNeverAppearsFails(t *testing.T) {
	old := serialPatience
	serialPatience = 200 * time.Millisecond
	defer func() { serialPatience = old }()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	link := DialSerial(context.Background(), addr, &lockedBuffer{})
	defer func() { _ = link.Close() }()
	if _, err := link.Write([]byte("ver\r\n")); err == nil {
		t.Fatal("wrote to a port that never existed")
	}
}

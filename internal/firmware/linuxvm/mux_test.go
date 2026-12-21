package linuxvm

import (
	"bytes"
	"io"
	"sync"
	"testing"
)

type sink struct {
	mu     sync.Mutex
	b      bytes.Buffer
	closed bool
}

func (s *sink) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *sink) Close() error                { s.mu.Lock(); defer s.mu.Unlock(); s.closed = true; return nil }

// Control messages and a bridge's bytes share one stream and arrive apart, a
// stream longer than one frame arrives whole, and an empty frame closes.
func TestMuxSeparatesChannels(t *testing.T) {
	var wire bytes.Buffer
	m := NewMux(&wire)
	big := bytes.Repeat([]byte("x"), maxFrame+5)
	if err := m.Control([]byte(`{"op":"ping"}`)); err != nil {
		t.Fatal(err)
	}
	if err := m.Send(3, big); err != nil {
		t.Fatal(err)
	}
	if err := m.Close(3); err != nil {
		t.Fatal(err)
	}
	in := NewMux(io.Discard)
	s := &sink{}
	in.Route(3, s)
	var control []string
	_ = in.Run(&wire, func(p []byte) { control = append(control, string(p)) })
	if len(control) != 1 || control[0] != `{"op":"ping"}` {
		t.Fatalf("control carried %q", control)
	}
	if !bytes.Equal(s.b.Bytes(), big) || !s.closed {
		t.Fatalf("channel 3 carried %d bytes of %d, closed %v", s.b.Len(), len(big), s.closed)
	}
}

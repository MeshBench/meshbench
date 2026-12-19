package main

import "testing"

// A reloaded page asks for the drawing back; it must be the last one kept.
func TestTheBridgeKeepsTheLastDrawing(t *testing.T) {
	bb := &Breadboard{}
	if bb.Drawing() != "" {
		t.Fatal("a drawing before any was kept")
	}
	bb.KeepDrawing(`{"nodes":[1]}`)
	bb.KeepDrawing(`{"nodes":[1,2]}`)
	if got := bb.Drawing(); got != `{"nodes":[1,2]}` {
		t.Fatalf("got %s", got)
	}
}

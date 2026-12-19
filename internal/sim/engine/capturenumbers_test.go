package engine

import (
	"bytes"
	"strings"
	"testing"
)

type nopCloser struct{ *bytes.Buffer }

func (nopCloser) Close() error { return nil }

// The same node carries the same number in every capture of a bench, whatever
// order they first transmit in, and the file names them.
func TestCaptureNumbersFollowTheBenchNotTheAir(t *testing.T) {
	names := []string{"Ana", "R1", "R2", "Bo"}
	var buf bytes.Buffer
	c, err := newCaptureOn(nopCloser{&buf}, names)
	if err != nil {
		t.Fatal(err)
	}
	// Bo speaks first; it is still 4.
	if got := c.nodeID("Bo"); got != 4 {
		t.Fatalf("Bo is %d, want 4", got)
	}
	if got := c.nodeID("Ana"); got != 1 {
		t.Fatalf("Ana is %d, want 1", got)
	}
	// One added after the capture began takes the next free number.
	if got := c.nodeID("Late"); got != 5 {
		t.Fatalf("a node added later is %d, want 5", got)
	}
	if !strings.Contains(buf.String(), "4 Bo") || !strings.Contains(buf.String(), "1 Ana") {
		t.Fatalf("the file does not carry the number table")
	}
	if buf.Len()%4 != 0 {
		t.Fatalf("the section header is not padded to four bytes: %d", buf.Len())
	}
}

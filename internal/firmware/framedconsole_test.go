package firmware

import (
	"bytes"
	"testing"
)

// A command line goes to a node the way its console takes one.
//
// MeshCore's text console gets the line and a line ending. A console that has
// shown a binary log record takes only frames, and gets the line as a
// CMD_RUN_CLI_COMMAND frame: typed as text there, it was dropped unread.
func TestACommandLineIsTypedTheWayTheConsoleTakesIt(t *testing.T) {
	var in bytes.Buffer
	b := &Bridge{node: "Text", consoleIn: &in}
	if _, err := b.ConsoleSink().Write([]byte("MeshCore v1.19.0\r\n")); err != nil {
		t.Fatal(err)
	}
	if err := b.TypeLine("advert"); err != nil {
		t.Fatal(err)
	}
	if got := in.String(); got != "advert\r\n" || b.Framed() {
		t.Fatalf("a text console was sent %q (framed %v)", got, b.Framed())
	}

	in.Reset()
	b = &Bridge{node: "Framed", consoleIn: &in}
	if _, err := b.ConsoleSink().Write([]byte{0xFF, 0x00, 0x00, 0x12, 0x34, 0x7c, 0x00}); err != nil {
		t.Fatal(err)
	}
	if err := b.TypeLine("advert"); err != nil {
		t.Fatal(err)
	}
	want := append([]byte{'<', 7, 0, 66}, "advert"...)
	if got := in.Bytes(); !bytes.Equal(got, want) {
		t.Fatalf("a console of log records was sent % x, want % x", got, want)
	}
}

// A Linux program reads its commands as from a terminal, where Enter is a
// newline alone. Sent a carriage return as well, a MeshCore repeater built for
// Linux answered every command and then said "Unknown command".
func TestALinuxProgramIsSentANewlineAlone(t *testing.T) {
	var in bytes.Buffer
	b := &Bridge{node: "Linux", consoleIn: &in, terminal: true}
	if err := b.TypeLine("advert"); err != nil {
		t.Fatal(err)
	}
	if got := in.String(); got != "advert\n" {
		t.Fatalf("sent %q", got)
	}
}

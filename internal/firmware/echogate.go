package firmware

import (
	"bytes"
	"time"

	"github.com/MeshBench/meshbench/internal/mesh/companion"
	"github.com/MeshBench/meshbench/internal/mesh/proto"
)

// Typing at a board that has not started listening yet.
//
// A node's settings are typed the moment it starts, and an ESP32's serial port
// holds what arrives until the firmware reads it. MeshCore's reads it when it
// gets there. A firmware that takes the port over by interrupt may not get
// there: past the port's threshold the unread bytes hold the interrupt up,
// nothing is attached yet to answer it, and the processor does nothing else
// for good. ZephCore on a Heltec V3 spends some twenty seconds starting and
// hung on its own name.
//
// So the first few characters go alone, too few to raise that interrupt, and
// the rest waits for the board to echo them, which is how a person at a
// terminal knows somebody is there.
//
// A USB port is the other way about. It holds no interrupt up, and firmware
// opening one discards the notice that anything had arrived, so a few
// characters typed early sit there unread until another comes. There the line
// is typed on, slowly, until the board answers.
const (
	echoProbe = 8
	// echoPatience is how long a board that never echoes is waited for. It is
	// then typed at regardless, because a console may simply not echo.
	echoPatience = 3 * time.Minute
	// echoNudge is how often a USB console is typed one more character.
	echoNudge = 5 * time.Second
)

// echoGate holds typed lines until the board is listening. The bridge's lock
// covers it; a nil gate holds nothing.
type echoGate struct {
	probe []byte
	heard []byte
	first []byte // what is left of the line the probe began
	lines []string
	timer *time.Timer
	nudge time.Duration // how often to type one more character, zero for never
}

// holdUntilEcho makes the bridge wait for an echo before it types freely,
// typing one more character each nudge if that is not zero.
func (b *Bridge) holdUntilEcho(nudge time.Duration) {
	b.mu.Lock()
	b.gate = &echoGate{nudge: nudge}
	b.mu.Unlock()
}

// typeOneMore types the next character of a line nobody has echoed, and comes
// back to do it again. The end of the line is left for the echo.
func (b *Bridge) typeOneMore(g *echoGate) {
	b.mu.Lock()
	if b.gate != g || b.closed || b.framed || len(g.first) <= len("\r\n") {
		b.mu.Unlock()
		return
	}
	next := g.first[:1]
	g.probe, g.first = append(g.probe, next...), g.first[1:]
	b.mu.Unlock()
	_ = b.Type(next)
	time.AfterFunc(g.nudge, func() { b.typeOneMore(g) })
}

// held queues a line if the board is not listening yet, and reports whether
// it did. The bytes it hands back are to be typed now.
func (b *Bridge) held(cmd string) (now []byte, held bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	g := b.gate
	if g == nil || b.framed {
		return nil, false
	}
	if g.probe != nil {
		g.lines = append(g.lines, cmd)
		return nil, true
	}
	n := min(echoProbe, len(cmd))
	g.probe, g.first = []byte(cmd[:n]), []byte(cmd[n:]+"\r\n")
	g.timer = time.AfterFunc(echoPatience, b.openGate)
	if g.nudge > 0 {
		time.AfterFunc(g.nudge, func() { b.typeOneMore(g) })
	}
	return []byte(cmd[:n]), true
}

// noteEcho looks for the probe in what the board says. Called with the
// bridge's lock held, on every write.
func (b *Bridge) noteEcho(p []byte) {
	g := b.gate
	if g == nil || g.probe == nil {
		return
	}
	g.heard = append(g.heard, p...)
	if len(g.probe) > 0 && !b.framed && !bytes.Contains(g.heard, g.probe) {
		if n := len(g.heard) - len(g.probe); n > 0 {
			g.heard = append(g.heard[:0], g.heard[n:]...)
		}
		return
	}
	// Typing waits for the board to take the bytes, and this is the goroutine
	// that reads what it says.
	go b.openGate()
}

// openGate types everything held, in order, and holds nothing from then on.
func (b *Bridge) openGate() {
	b.mu.Lock()
	g, framed := b.gate, b.framed
	if g == nil || g.probe == nil || b.closed {
		b.mu.Unlock()
		return
	}
	g.timer.Stop()
	var out []byte
	if framed {
		// It takes frames, so what the probe began was never a line to it.
		out = frameLine(string(g.probe) + string(bytes.TrimRight(g.first, "\r\n")))
	} else {
		out = g.first
	}
	for _, cmd := range g.lines {
		if framed {
			out = append(out, frameLine(cmd)...)
		} else {
			out = append(out, cmd+"\r\n"...)
		}
	}
	b.gate = nil
	b.mu.Unlock()
	_ = b.Type(out)
}

func frameLine(cmd string) []byte {
	return companion.Frame(append([]byte{byte(proto.CmdRunCLICommand)}, cmd...))
}

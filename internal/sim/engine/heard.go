package engine

// heardKept is how many of a receiver's frames are kept: a scope's width.
const heardKept = 24

// Heard is one frame at a receiver: when, from whom, its signal-to-noise
// ratio there, and whether the receiver decoded it.
type Heard struct {
	AtMs    uint32
	From    string
	SNRdB   float64
	Decoded bool
	Class   Class
}

// keepHeard adds a reception or a miss to its receiver's recent frames.
// Called with e.mu held.
func (e *Engine) keepHeard(who string, ev Event) {
	h := append(e.heard[who], Heard{AtMs: ev.AtMs, From: ev.From, SNRdB: ev.SNRdB, Decoded: ev.Kind == "rx", Class: EventClass(ev)})
	if len(h) > heardKept {
		h = h[len(h)-heardKept:]
	}
	e.heard[who] = h
}

// NodeHeard is a receiver's last frames, oldest first.
func (e *Engine) NodeHeard(name string) []Heard {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]Heard(nil), e.heard[name]...)
}

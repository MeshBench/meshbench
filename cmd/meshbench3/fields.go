package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/session"
)

// maxFields is how many networks may be open at once. Each is a whole
// session with its own engine and links, and a large imported network holds
// a good deal of memory, so the line is drawn before the machine draws it.
const maxFields = 4

// parked is a Field that is open but not in front. Its session runs on,
// playing if it was, and what the window knew about it waits here until its
// tab is clicked.
type parked struct {
	l            *live
	name, nameOf string
	dirty        bool
	jseq         int64
}

// FieldTab is a Field behind the one in front, as its tab shows it.
type FieldTab struct {
	Index   int    `json:"index"`
	Order   int    `json:"order"`
	Project string `json:"project"`
	Name    string `json:"name"`
	Nodes   int    `json:"nodes"`
	Dirty   bool   `json:"dirty"`
	Playing bool   `json:"playing"`
}

// others is the parked Fields for the view. Called with b.mu held.
func (b *Bridge) others() []FieldTab {
	out := make([]FieldTab, 0, len(b.parked))
	for i, p := range b.parked {
		t := FieldTab{Index: i, Order: p.l.id, Name: p.name, Dirty: p.dirty}
		if s := p.l.st.Snapshot(); s != nil {
			t.Project, t.Nodes, t.Playing = s.Project, len(s.Nodes), s.Playing
		}
		out = append(out, t)
	}
	return out
}

// frontOrder is where the Field in front sits among the tabs. Called with
// b.mu held, so it reads the session without the lock cur takes.
func (b *Bridge) frontOrder() int {
	b.smu.RLock()
	defer b.smu.RUnlock()
	if b.sess == nil {
		return 0
	}
	return b.sess.id
}

// park moves the Field in front behind, keeping what the window knew about
// it, and lets go of the control socket so the next Field in front can take
// it: scripts always reach the network somebody is looking at.
func (b *Bridge) park() {
	b.smu.Lock()
	l := b.sess
	b.sess = nil
	b.smu.Unlock()
	if l == nil {
		return
	}
	if l.srv != nil {
		_ = l.srv.Close()
		l.srv = nil
	}
	b.mu.Lock()
	b.parked = append(b.parked, parked{l: l, name: b.name, nameOf: b.nameOf, dirty: b.dirty, jseq: b.jseq})
	b.mu.Unlock()
}

// front brings a parked Field forward, with its flags and the socket.
func (b *Bridge) front(p parked) {
	if b.serve && b.socket != "off" {
		if srv, err := session.ServeControlAt(p.l.ctx, p.l.st, b.socket); err != nil {
			fmt.Fprintln(os.Stderr, "control socket:", err)
		} else {
			p.l.srv = srv
		}
	}
	b.smu.Lock()
	b.sess = p.l
	b.smu.Unlock()
	b.mu.Lock()
	b.name, b.nameOf = p.name, p.nameOf
	b.dirty, b.jseq, b.lastSeq = p.dirty, p.jseq, 0
	b.mu.Unlock()
}

// room says whether another Field may be opened, and why not if not.
func (b *Bridge) room() (bool, string) {
	b.mu.Lock()
	n := len(b.parked)
	b.mu.Unlock()
	if b.cur() != nil {
		n++
	}
	if n >= maxFields {
		return false, fmt.Sprintf("%d networks are open, which is as many as run at once; close one first", maxFields)
	}
	return true, ""
}

// OpenBeside opens a network as a Field of its own, leaving the one in front
// open behind it rather than replacing it, so nothing has to be saved first.
func (b *Bridge) OpenBeside(name string) Result {
	if b.cur() == nil {
		return b.Open(name)
	}
	if ok, why := b.room(); !ok {
		return Result{Said: why}
	}
	b.park()
	r := b.Open(name)
	if !r.OK {
		b.unpark()
	}
	return r
}

// unpark undoes the park just made: whatever a failed open left in front is
// closed, and the network that was in front comes back. Bringing forward the
// first one parked instead, as closing the front does, left somebody in a
// network they had not been working in.
func (b *Bridge) unpark() {
	b.Close()
	b.mu.Lock()
	var last *parked
	if n := len(b.parked); n > 0 {
		p := b.parked[n-1]
		b.parked = b.parked[:n-1]
		last = &p
	}
	b.mu.Unlock()
	if last != nil {
		b.front(*last)
		b.refresh(true)
	}
}

// NewBeside starts an empty network as a Field of its own, beside the rest.
func (b *Bridge) NewBeside() Result {
	if b.cur() == nil {
		return b.New()
	}
	if ok, why := b.room(); !ok {
		return Result{Said: why}
	}
	b.park()
	r := b.New()
	if !r.OK {
		b.unpark()
	}
	return r
}

// SwitchField brings the parked Field at index i to the front, and parks the
// one that was there.
func (b *Bridge) SwitchField(i int) Result {
	b.mu.Lock()
	if i < 0 || i >= len(b.parked) {
		b.mu.Unlock()
		return Result{Said: "no such network open"}
	}
	p := b.parked[i]
	b.parked = append(b.parked[:i], b.parked[i+1:]...)
	b.mu.Unlock()
	b.park()
	b.front(p)
	b.refresh(true)
	return Result{OK: true}
}

// AskField is Ask put to any open network, found by its place among the tabs,
// so the Firmware page can change one that is behind without bringing it to
// the front.
func (b *Bridge) AskField(order int, verb string, params map[string]any) Result {
	if b.cur() != nil && b.frontOrder() == order {
		return b.Ask(verb, params)
	}
	if !asks[verb] {
		return Result{Said: verb + " is not one of the settings this screen reads"}
	}
	b.mu.Lock()
	var l *live
	for i := range b.parked {
		if b.parked[i].l.id == order {
			l = b.parked[i].l
		}
	}
	b.mu.Unlock()
	if l == nil {
		return Result{Said: "that network is no longer open"}
	}
	return b.on(l, verb, params)
}

// CloseParked stops a Field that is not in front and lets its session go.
func (b *Bridge) CloseParked(i int) Result {
	b.mu.Lock()
	if i < 0 || i >= len(b.parked) {
		b.mu.Unlock()
		return Result{Said: "no such network open"}
	}
	p := b.parked[i]
	b.parked = append(b.parked[:i], b.parked[i+1:]...)
	b.mu.Unlock()
	p.l.stop()
	return Result{OK: true, Said: "Closed; every node on it has stopped"}
}

// CloseFront closes the Field in front, stopping its firmware, and brings
// the next one open behind it forward.
func (b *Bridge) CloseFront() Result {
	b.closeFront()
	return Result{OK: true, Said: "Closed; every node on it has stopped"}
}

func (b *Bridge) closeFront() {
	b.Close()
	b.mu.Lock()
	var next *parked
	if len(b.parked) > 0 {
		p := b.parked[0]
		b.parked = b.parked[1:]
		next = &p
	}
	b.mu.Unlock()
	if next != nil {
		b.front(*next)
		b.refresh(true)
	}
}

// closeAll stops every Field, parked ones too: none may outlive the window.
func (b *Bridge) closeAll() {
	b.mu.Lock()
	ps := b.parked
	b.parked = nil
	b.mu.Unlock()
	for _, p := range ps {
		p.l.stop()
	}
	b.Close()
}

// unsavedParked names the parked Fields with changes a save would keep.
func (b *Bridge) unsavedParked() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []string
	for _, t := range b.others() {
		if !t.Dirty {
			continue
		}
		name := t.Name
		if name == "" {
			name = strings.TrimSuffix(strings.TrimPrefix(t.Project, "fixture-"), ".json")
		}
		if name == "" {
			name = "an unnamed network"
		}
		out = append(out, name)
	}
	return out
}

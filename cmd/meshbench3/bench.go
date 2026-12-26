package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// live is one running session: the store, the simulator that owns its
// firmware, and what was started beside it. A bench that is closed has none.
type live struct {
	// id is the order the bench was opened in, which keeps its tab in its
	// place when another is brought to the front.
	id     int
	st     *state.Store
	sm     *session.Sim
	ctx    context.Context
	cancel context.CancelFunc
	srv    io.Closer
	log    io.Closer
}

// stop ends a session: its socket, its firmware, its store and its log.
func (l *live) stop() {
	if l.srv != nil {
		_ = l.srv.Close()
	}
	l.sm.Close()
	l.st.Close()
	l.cancel()
	if l.log != nil {
		_ = l.log.Close()
	}
}

// NewField boots the Field's session, and keeps the means to boot another
// when it is closed and something is opened again. Scripts reach whichever
// session is open at socket.
func NewField(ctx context.Context, boot func() (*state.Store, *session.Sim), socket string) *Bridge {
	b := &Bridge{ctx: ctx, boot: boot, socket: socket, serve: true}
	b.shell = &shell{b: b}
	st, sm := boot()
	b.catalogue(st)
	b.attach(st, sm)
	return b
}

// cur is the session the bench is showing, or nil once it is closed.
func (b *Bridge) cur() *live {
	b.smu.RLock()
	defer b.smu.RUnlock()
	return b.sess
}

// attach makes a booted session this bench's. The store's loop runs under a
// context of its own, so closing the bench can stop it without stopping the
// application.
func (b *Bridge) attach(st *state.Store, sm *session.Sim) {
	ctx, cancel := context.WithCancel(b.ctx)
	b.opened++
	l := &live{id: b.opened, st: st, sm: sm, ctx: ctx, cancel: cancel}
	// Before Run, while nothing else touches the store: the log has to be
	// writing before anything goes wrong, which is the moment it is for.
	if _, f, err := session.OpenLog(st, sm); err != nil {
		fmt.Fprintln(os.Stderr, "session log:", err)
	} else {
		l.log = f
	}
	if b.shell != nil {
		b.shell.register(st)
		// The classic app's window verbs, translated to this window's.
		sm.SetUI(&classicUI{b: b})
	}
	go st.Run(ctx)
	if b.serve && b.socket != "off" {
		if srv, err := session.ServeControlAt(ctx, st, b.socket); err != nil {
			// A window with no socket is still usable; say so and go on.
			fmt.Fprintln(os.Stderr, "control socket:", err)
		} else {
			l.srv = srv
		}
	}
	b.smu.Lock()
	b.sess = l
	b.smu.Unlock()
	b.mu.Lock()
	b.lastSeq, b.dirty, b.staleLinks, b.jseq = 0, false, false, -1
	b.mu.Unlock()
}

// ensure boots a session for a closed bench, so opening a network into it
// works the same whether or not one was there.
func (b *Bridge) ensure() *live {
	b.bootMu.Lock()
	defer b.bootMu.Unlock()
	if l := b.cur(); l != nil {
		return l
	}
	if b.boot == nil {
		return nil
	}
	st, sm := b.boot()
	b.attach(st, sm)
	return b.cur()
}

// Close stops every node on this bench and lets its session go. The firmware
// comes down first: the simulator hands its engine back on the store's
// goroutine, which has to still be running to take it.
func (b *Bridge) Close() Result {
	b.bootMu.Lock()
	defer b.bootMu.Unlock()
	b.smu.Lock()
	l := b.sess
	b.sess = nil
	b.smu.Unlock()
	if l == nil {
		return Result{OK: true}
	}
	l.stop()
	b.mu.Lock()
	b.view, b.dirty, b.name = View{Closed: true}, false, ""
	b.mu.Unlock()
	return Result{OK: true, Said: "Closed; every node on it has stopped"}
}

// frontID tells the session in front from any other, so the page can tell one
// session's warnings from another's.
func (b *Bridge) frontID() int {
	if l := b.cur(); l != nil {
		return l.id
	}
	return 0
}

// warn puts a warning on the session in front, where it waits to be read. An
// event sent before the page is listening is an event nobody gets.
func (b *Bridge) warn(text string) {
	if l := b.cur(); l != nil {
		_, _ = l.st.Do(b.ctx, "warnings.raise", map[string]any{"text": text})
	}
}

// dirtying are the verbs that change what a save would write. A read of the
// same verb, with no params, changes nothing and is not counted.
var dirtying = map[string]bool{
	"nodes.place": true, "nodes.duplicate": true, "nodes.delete": true, "nodes.delete_many": true, "nodes.move": true,
	"nodes.keep": true, "nodes.undelete": true, "node.rename": true, "nodes.regions": true, "nodes.antenna": true, "nodes.allow_flood": true,
	"link.pin": true, "link.unpin": true, "node.set_firmware": true, "node.set_firmware_only": true,
	"node.set_board": true, "node.aim": true, "radio.preset": true, "import.commit": true,
	"boundary.prune": true, "boundary.accept": true, "boundary.load": true, "boundary.remove": true,
	"schedule.add": true, "schedule.clear": true, "schedule.remove": true, "assert.add": true, "assert.remove": true, "sim.seed": true, "study.margin": true, "rf.excess_loss": true, "validate.calibrate": true,
}

// moving are the verbs after which the measured links no longer describe the
// network: a node elsewhere, an antenna turned, a radio changed.
var moving = map[string]bool{
	"nodes.move": true, "nodes.antenna": true, "node.aim": true, "node.set_board": true,
	"radio.preset": true, "rf.excess_loss": true, "validate.calibrate": true,
}

// noteChange keeps the unsaved and stale-links flags in step with one
// command the session carried out; had is whether it was given anything,
// since a verb asked with nothing only reads.
func (b *Bridge) noteChange(verb string, had bool) {
	switch verb {
	case "project.open", "project.new":
		b.dirty, b.staleLinks = false, false
		return
	case "project.save":
		b.dirty = false
		return
	// Each measures the links again itself.
	case "edit.undo", "edit.redo":
		b.dirty, b.staleLinks = true, false
		return
	case "links.recompute":
		b.staleLinks = false
		return
	}
	// Two take no parameters, and are changes all the same.
	if !had && verb != "nodes.undelete" && verb != "schedule.clear" {
		return
	}
	if dirtying[verb] {
		b.dirty = true
	}
	if moving[verb] {
		b.staleLinks = true
	}
}

// catchUp reads what the session has done since last asked, from its own
// journal rather than from what this window sent, so a change made by a
// script on the socket marks the network unsaved too.
func (b *Bridge) catchUp() {
	l := b.cur()
	if l == nil {
		return
	}
	ctx, cancel := context.WithTimeout(b.ctx, 5*time.Second)
	defer cancel()
	v, err := l.st.Do(ctx, "session.journal", nil)
	if err != nil {
		return
	}
	var j struct {
		Entries []state.JournalEntry `json:"entries"`
	}
	raw, _ := json.Marshal(v)
	if json.Unmarshal(raw, &j) != nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, e := range j.Entries {
		if b.jseq >= 0 && e.Seq <= uint64(b.jseq) {
			continue
		}
		b.jseq = int64(e.Seq)
		if e.Err == "" {
			b.noteChange(e.Verb, e.Params)
		}
	}
}

// Dirty reports whether this bench has changes a save would keep.
func (b *Bridge) Dirty() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.dirty
}

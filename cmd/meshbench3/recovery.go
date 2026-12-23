package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// What nobody has saved, kept on disk while this window runs, so that a crash
// or a power cut costs seconds of work rather than all of it. Each window
// keeps its own folder, named for its process: a folder whose process has gone
// is one that never got to tidy up, which is what makes it worth offering.

const (
	recoverEvery = 5 * time.Second
	networkFile  = "network.json"
	boardFile    = "board.json"
	noteFile     = "note.json"
)

// Recovered is what an earlier window left behind.
type Recovered struct {
	Network string `json:"network"` // what the network was called, empty when none was kept
	Board   string `json:"board"`   // the bench's drawing, for the page to lay out
	When    string `json:"when"`
}

type recovery struct {
	dir   string // this window's own folder
	from  string // the folder being offered, empty when there is none
	board string // the drawing last written
	saved bool   // the network is on disk
	seq   int64  // the session's history when it was written
}

func recoveryRoot() (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "meshbench", "recovery"), err
}

// newRecovery picks this window's folder and finds the newest one left by a
// window that has gone. Older ones are dropped: only the last is offered.
func newRecovery() *recovery {
	root, err := recoveryRoot()
	if err != nil {
		return nil
	}
	r := &recovery{dir: filepath.Join(root, strconv.Itoa(os.Getpid()))}
	var newest time.Time
	entries, _ := os.ReadDir(root)
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || (pid != os.Getpid() && processAlive(pid)) {
			continue
		}
		dir := filepath.Join(root, e.Name())
		st, err := os.Stat(filepath.Join(dir, noteFile))
		if err != nil || !st.ModTime().After(newest) {
			_ = os.RemoveAll(dir)
			continue
		}
		if r.from != "" {
			_ = os.RemoveAll(r.from)
		}
		newest, r.from = st.ModTime(), dir
	}
	if r.from == r.dir {
		// This process was given a dead one's number: move it out of the way.
		r.from = filepath.Join(root, "0")
		_ = os.RemoveAll(r.from)
		if os.Rename(r.dir, r.from) != nil {
			r.from = ""
		}
	}
	return r
}

// keep writes what is unsaved, every few seconds, until the window goes.
func (r *recovery) keep(ctx context.Context, b *Bridge, bb *Breadboard) {
	t := time.NewTicker(recoverEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			r.write(b, bb)
		}
	}
}

func (r *recovery) write(b *Bridge, bb *Breadboard) {
	b.mu.Lock()
	dirty, seq := b.dirty, b.jseq
	b.mu.Unlock()
	drawing := bb.Drawing()
	if !dirty && r.saved {
		_ = os.Remove(filepath.Join(r.dir, networkFile))
		r.saved = false
	}
	stale := dirty && (!r.saved || seq != r.seq)
	if !stale && drawing == r.board {
		return
	}
	if os.MkdirAll(r.dir, 0o755) != nil {
		return
	}
	if stale {
		l := b.cur()
		if l == nil {
			return
		}
		ctx, cancel := context.WithTimeout(b.ctx, recoverEvery)
		defer cancel()
		_, err := l.st.Do(ctx, "project.copy", map[string]any{"path": filepath.Join(r.dir, networkFile)})
		r.saved, r.seq = err == nil, seq
	}
	if drawing != r.board && os.WriteFile(filepath.Join(r.dir, boardFile), []byte(drawing), 0o644) == nil {
		r.board = drawing
	}
	name := ""
	if r.saved {
		name = b.networkName()
	}
	note, _ := json.Marshal(name)
	_ = os.WriteFile(filepath.Join(r.dir, noteFile), note, 0o644)
}

// close tidies this window's own folder away: it ended as it should.
func (r *recovery) close() {
	if r != nil {
		_ = os.RemoveAll(r.dir)
	}
}

// Recovered answers what the last window left unsaved, if it never closed.
func (b *Bridge) Recovered() Recovered {
	r := b.recovery
	if r == nil || r.from == "" {
		return Recovered{}
	}
	note := filepath.Join(r.from, noteFile)
	raw, err := os.ReadFile(note)
	st, serr := os.Stat(note)
	if err != nil || serr != nil {
		return Recovered{}
	}
	out := Recovered{When: st.ModTime().Format("15:04 on Monday")}
	if _, err := os.Stat(filepath.Join(r.from, networkFile)); err == nil {
		_ = json.Unmarshal(raw, &out.Network)
	}
	if board, err := os.ReadFile(filepath.Join(r.from, boardFile)); err == nil {
		var d struct {
			Nodes []json.RawMessage `json:"nodes"`
		}
		if json.Unmarshal(board, &d) == nil && len(d.Nodes) > 0 {
			out.Board = string(board)
		}
	}
	return out
}

// Recover opens the network that was left unsaved, still unsaved and with no
// name of its own, or lets it go. Either way it is not offered again.
func (b *Bridge) Recover(take bool) Result {
	r := b.recovery
	if r == nil || r.from == "" {
		return Result{Said: "nothing was left unsaved"}
	}
	was := b.Recovered()
	// The network named on the command line is still opening behind the window,
	// and would land on top of this one.
	if b.settled != nil {
		<-b.settled
	}
	out := Result{OK: true}
	if take && was.Network != "" {
		// Opened under the name it had, which is what its tab then says.
		kept := filepath.Join(r.from, networkFile)
		if named := filepath.Join(r.from, filepath.Base(was.Network)+".json"); os.Rename(kept, named) == nil {
			kept = named
		}
		if out = b.Open(kept); !out.OK {
			_ = os.Rename(kept, filepath.Join(r.from, networkFile)) // still offered next time
			return out
		}
		// The journal's own entry for the open marks it clean when it is
		// read, so it is read first.
		b.catchUp()
		b.mu.Lock()
		b.name, b.dirty = "", true
		b.mu.Unlock()
		out.Said = "Brought back " + was.Network + ". It is still not saved."
	}
	_ = os.RemoveAll(r.from)
	r.from = ""
	return out
}

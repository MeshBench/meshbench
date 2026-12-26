package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	words "github.com/MeshBench/meshbench/internal/diag/plain"
)

// A board is saved as the board itself - its parts, their builds, every
// pair's strength and the instruments wired to them - rather than as a
// network file. The session underneath names its nodes with boardPrefix and
// places them on a made-up grid, so a network file written from it would
// open as neither the Field's network nor this board.
func boardsDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "meshbench", "boards"), nil
}

// SaveBoard writes the board under a name, as the page describes it.
func (bb *Breadboard) SaveBoard(name, board string) Result {
	name = strings.TrimSpace(name)
	if name == "" || strings.ContainsAny(name, `/\`) || strings.HasPrefix(name, ".") {
		return Result{Said: "A board is named, not given a path", Missing: []string{"name"}}
	}
	if !json.Valid([]byte(board)) {
		return Result{Said: "the board to save was not readable"}
	}
	dir, err := boardsDir()
	if err == nil {
		err = os.MkdirAll(dir, 0o755)
	}
	if err == nil {
		err = os.WriteFile(filepath.Join(dir, name+".json"), []byte(board), 0o644)
	}
	if err != nil {
		return Result{Said: "Could not save " + name + ": " + err.Error()}
	}
	return Result{OK: true, Said: "Saved " + name, Value: name}
}

// Boards lists the saved boards, by name.
func (bb *Breadboard) Boards() []string {
	dir, err := boardsDir()
	if err != nil {
		return nil
	}
	es, _ := os.ReadDir(dir)
	var out []string
	for _, e := range es {
		if n, ok := strings.CutSuffix(e.Name(), ".json"); ok && !e.IsDir() {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out
}

// LoadBoard reads a saved board back, for the page to lay out and sync.
func (bb *Breadboard) LoadBoard(name string) Result {
	dir, err := boardsDir()
	if err != nil || strings.ContainsAny(name, `/\`) {
		return Result{Said: "no board called " + name}
	}
	raw, err := os.ReadFile(filepath.Join(dir, name+".json"))
	if err != nil {
		return Result{Said: "Could not open " + name + ": " + err.Error()}
	}
	return Result{OK: true, Said: "Opened " + name, Value: string(raw)}
}

// Save and Open shadow the Field's, which would write or read a network file
// through the board's session: see SaveBoard for why a board is not one.
func (bb *Breadboard) Save(string) Result {
	return Result{Said: "A board is saved with SaveBoard, as a board"}
}

// Open is refused for the same reason; a saved board opens with LoadBoard.
func (bb *Breadboard) Open(string) Result {
	return Result{Said: "Networks open on the Field; a saved board opens with LoadBoard"}
}

// WriteText writes what the page made - a comparison's CSV - to the path the
// person chose in the save dialog.
func (bb *Breadboard) WriteText(path, body string) Result {
	return bb.writeFile(path, []byte(body))
}

// writeFile is the one place a file the page made lands on disk.
func (bb *Breadboard) writeFile(path string, body []byte) Result {
	if !filepath.IsAbs(path) {
		return Result{Said: "A file is saved to a full path, not " + path, Missing: []string{"path"}}
	}
	if err := os.WriteFile(path, body, 0o644); err != nil {
		return Result{Said: "Could not save it: " + words.NotWritten(path, err).Error()}
	}
	return Result{OK: true, Said: "Saved " + filepath.Base(path), Value: path}
}

// WriteImage writes a picture the page drew - a recorder's chart, as a PNG in
// base64 - to the path the person chose.
func (bb *Breadboard) WriteImage(path, b64 string) Result {
	png, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(b64, "data:image/png;base64,"))
	if err != nil {
		return Result{Said: "That picture did not arrive whole: " + err.Error()}
	}
	return bb.writeFile(path, png)
}

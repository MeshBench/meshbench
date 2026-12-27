package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Somebody who upgrades types the command they already know. It opened the
// window they had just replaced.
func TestTheWindowBesideThisBinaryIsFoundThroughALink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("making a link needs a privilege there")
	}
	app, path := t.TempDir(), t.TempDir()
	self, link := filepath.Join(app, "meshbench"), filepath.Join(path, "meshbench")
	if err := os.WriteFile(self, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(self, link); err != nil {
		t.Fatal(err)
	}
	find := func() string { return windowBeside(func() (string, error) { return link, nil }) }
	if got := find(); got != "" {
		t.Errorf("found %s where there is no window", got)
	}
	window := filepath.Join(app, "meshbench3")
	if err := os.WriteFile(window, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	want, err := filepath.EvalSymlinks(window)
	if err != nil {
		t.Fatal(err)
	}
	if got := find(); got != want {
		t.Errorf("found %q, want %s", got, want)
	}
}

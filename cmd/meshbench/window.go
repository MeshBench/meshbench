package main

import (
	"os"
	"path/filepath"
	"runtime"
)

// windowBeside is the MeshBench 3 window installed with this binary, or
// nothing where it was built on its own. Links are followed first: what is on
// PATH is usually one, and the window is beside what it points at.
func windowBeside(executable func() (string, error)) string {
	self, err := executable()
	if err != nil {
		return ""
	}
	if real, err := filepath.EvalSymlinks(self); err == nil {
		self = real
	}
	name := "meshbench3"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	window := filepath.Join(filepath.Dir(self), name)
	if info, err := os.Stat(window); err != nil || info.IsDir() {
		return ""
	}
	return window
}

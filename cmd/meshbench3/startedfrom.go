package main

import (
	"os"
	"path/filepath"
)

// startedFrom is a path given on the command line, read from where the person
// typed it.
//
// An AppImage changes directory before this program starts, so WebKit's helper
// programs are found, and leaves the first one in OWD. Without this, opening
// ./plan.json from an AppImage looked inside the AppImage for it.
func startedFrom(path string) string {
	owd := os.Getenv("OWD")
	if path == "" || owd == "" || os.Getenv("APPDIR") == "" || filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(owd, path)
}

// fixtureFrom is the same for the network to open, which may also be the name
// of one that comes with MeshBench: that is only a file's path when there is
// such a file.
func fixtureFrom(name string) string {
	if p := startedFrom(name); p != name {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return name
}

// socketFrom is the same for the control socket, whose flag also takes two
// words that are no path.
func socketFrom(addr string) string {
	if addr == "tcp" || addr == "off" {
		return addr
	}
	return startedFrom(addr)
}

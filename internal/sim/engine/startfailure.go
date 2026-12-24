package engine

import (
	"fmt"
	"regexp"
)

// startFailure is a start that left some of the nodes asked for down. The
// first reason stands for the rest: a mesh whose nodes share a build usually
// fails for one.
type startFailure struct {
	up, down int
	first    error
}

func (f startFailure) Error() string {
	why := inWords(f.first)
	if f.up+f.down == 1 {
		return why
	}
	return fmt.Sprintf("%d of %d nodes did not start. The first: %s", f.down, f.up+f.down, why)
}

func (f startFailure) Unwrap() error { return f.first }

// The layers a start goes through each put their own name in front: "start X:
// firmware: start X (emulated): firmware: ". The reason is what follows.
var layers = regexp.MustCompile(`(^|: )(?:(?:firmware|engine): |start [^:]+: )+`)

func inWords(err error) string { return layers.ReplaceAllString(err.Error(), "$1") }

//go:build linux

package main

import (
	"testing"
	"time"
)

// A MeshBench that was killed on a Mac left its Linux machine running, with
// half a gigabyte of memory and nothing to stop it.
func TestTheMachineEndsOnlyOnceItsHostHasGone(t *testing.T) {
	now := time.Now()
	for _, c := range []struct {
		name  string
		heard bool
		ended time.Time
		want  bool
	}{
		{"no host yet", false, now.Add(-time.Minute), false},
		{"a host a moment ago", true, now.Add(-time.Second), false},
		{"a host long gone", true, now.Add(-time.Minute), true},
	} {
		if got := abandoned(c.heard, c.ended, now); got != c.want {
			t.Errorf("%s: abandoned = %v, want %v", c.name, got, c.want)
		}
	}
}

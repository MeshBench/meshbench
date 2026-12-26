package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAPathInTheUsersFolderStartsWithATilde(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip(err)
	}
	if got, want := fromHome(filepath.Join(home, "a", "b")), filepath.Join("~", "a", "b"); got != want {
		t.Errorf("shown as %q, not %q", got, want)
	}
	if got := fromHome(home + "-other"); got != home+"-other" {
		t.Errorf("another folder was taken for the user's: %q", got)
	}
}

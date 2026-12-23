package main

import (
	"os"
	"path/filepath"
	"testing"
)

// An AppImage told to open ./plan.json looked for it inside itself.
func TestAnAppImageReadsPathsFromWhereItWasStarted(t *testing.T) {
	dir := t.TempDir()
	plan := filepath.Join(dir, "plan.json")
	if err := os.WriteFile(plan, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OWD", dir)
	t.Setenv("APPDIR", "/tmp/.mount")
	for in, want := range map[string]string{
		"plan.json":                plan,
		"fixture-fife-strict.json": "fixture-fife-strict.json",
		plan:                       plan,
		"":                         "",
	} {
		if got := fixtureFrom(in); got != want {
			t.Errorf("-fixture %q opens %q, want %q", in, got, want)
		}
	}
	if got := socketFrom("mb.sock"); got != filepath.Join(dir, "mb.sock") {
		t.Errorf("the socket went to %q", got)
	}
	if got := socketFrom("tcp"); got != "tcp" {
		t.Errorf("tcp became %q", got)
	}
	t.Setenv("APPDIR", "")
	if got := fixtureFrom("plan.json"); got != "plan.json" {
		t.Errorf("outside an AppImage it opens %q", got)
	}
}

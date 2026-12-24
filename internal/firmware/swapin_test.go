package firmware

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Windows refuses to replace a running program and allows it to be renamed. A
// build being watched was never taken again there while a node was running it,
// which is when somebody is watching one.
func TestARunningBuildIsMovedAsideForTheNewOne(t *testing.T) {
	dir := t.TempDir()
	dst, tmp := filepath.Join(dir, "meshcore-simple_repeater-x"), filepath.Join(dir, "new")
	for p, s := range map[string]string{dst: "old", tmp: "new"} {
		if err := os.WriteFile(p, []byte(s), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	rename = func(from, to string) error {
		if _, err := os.Stat(to); err == nil {
			return errors.New("Access is denied.")
		}
		return os.Rename(from, to)
	}
	t.Cleanup(func() { rename = os.Rename })
	if err := SwapIn(tmp, dst); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dst); string(b) != "new" {
		t.Fatalf("the build in place is still %q", b)
	}
	if left, _ := os.ReadDir(dir); len(left) != 1 {
		t.Errorf("%d files left behind, wanted the build alone", len(left))
	}
}

func TestACopySetAsideIsNotListedAndIsSweptLater(t *testing.T) {
	cache := t.TempDir()
	dir := filepath.Join(cache, BoardDir, "Heltec_v3")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	aside := filepath.Join(dir, asidePrefix+"123")
	if err := os.WriteFile(aside, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got := ListInstalled(cache); len(got) != 0 {
		t.Errorf("a copy set aside is listed as a build: %+v", got)
	}
	sweepAside(dir)
	if _, err := os.Stat(aside); err == nil {
		t.Error("it was not swept")
	}
}

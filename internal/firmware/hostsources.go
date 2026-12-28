package firmware

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// source is one file to compile. A required one is ours, and has to; any
// other is left out when it will not, because on every checkout several are
// board drivers with nothing to say on a computer.
type source struct {
	path     string
	flags    []string
	c        bool
	required bool
}

// sources is everything to compile, in one order on every computer.
func (b hostBuild) sources() ([]source, error) {
	var out []source
	add := func(s source, patterns ...string) error {
		var found []string
		for _, p := range patterns {
			m, err := filepath.Glob(p)
			if err != nil {
				return err
			}
			found = append(found, m...)
		}
		sort.Strings(found)
		for _, f := range found {
			// Test programs carry a main of their own, and Crypto's random
			// source wants entropy where a run has to be repeatable.
			if strings.HasSuffix(f, "_test.cpp") || filepath.Base(f) == "RNG.cpp" {
				continue
			}
			s.path = f
			out = append(out, s)
		}
		return nil
	}
	at := func(root string, rel ...string) string {
		return filepath.Join(append([]string{globSafe(root)}, rel...)...)
	}
	chip := at(b.native, "vendor", "virtual-sx1262", "src", "*.cpp")
	err := errors.Join(
		add(source{}, at(b.src, "src", "*.cpp"), at(b.src, "src", "*", "*.cpp"),
			at(b.src, "src", "helpers", "radiolib", "*.cpp"), at(b.src, "examples", b.role, "*.cpp")),
		add(source{}, at(b.radiolib, "*.cpp"), at(b.radiolib, "modules", "SX126x", "*.cpp"),
			at(b.radiolib, "protocols", "PhysicalLayer", "*.cpp"), at(b.radiolib, "utils", "*.cpp")),
		add(source{required: true}, at(b.native, "variants", "host", "*.cpp"), chip),
		// The bridge alone includes windows.h, which owns INPUT and OUTPUT.
		add(source{required: true, flags: []string{"-DMESHCORE_HOST_BRIDGE=1"}}, at(b.native, "bridge", "main.cpp")),
		add(source{}, at(b.crypto, "*.cpp")),
		add(source{c: true}, at(b.src, "lib", "ed25519", "*.c")),
	)
	return out, err
}

// globSafe is a folder's path as a pattern that matches only itself.
func globSafe(dir string) string {
	if runtime.GOOS != "windows" { // where a backslash separates, and escapes nothing
		dir = strings.ReplaceAll(dir, `\`, `\\`)
	}
	return strings.NewReplacer(`[`, `[[]`, `*`, `[*]`, `?`, `[?]`).Replace(dir)
}

// roleFlags reads the flags one role needs in every file, and none when it
// has no such file.
func roleFlags(path string) ([]string, error) {
	f, err := os.Open(path) //nolint:gosec // inside the pinned build sources
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if l := strings.TrimSpace(sc.Text()); l != "" && !strings.HasPrefix(l, "#") {
			out = append(out, l)
		}
	}
	return out, sc.Err()
}

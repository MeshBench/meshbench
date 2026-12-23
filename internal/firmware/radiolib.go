package firmware

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// RadioLib is vendored in meshcore-native at one version, and a checkout can
// pin another: upstream MeshCore pins a commit by git URL, a fork may pin a
// newer release. Built against the vendored copy, a driver that calls members
// the copy lacks fails inside the host variant with nothing to say why. So the
// build gets the version the checkout itself asks for, fetched once and kept.

var (
	radiolibVersionPin = regexp.MustCompile(`jgromes/RadioLib\s*@\s*\^?([0-9][0-9A-Za-z.\-]*)`)
	radiolibGitPin     = regexp.MustCompile(`jgromes/RadioLib(?:\.git)?#([0-9A-Za-z._\-]+)`)
	safeRef            = regexp.MustCompile(`^[0-9A-Za-z._\-]+$`)
)

// RadioLibPin is the RadioLib a checkout's platformio.ini asks for: a release
// tag or a git ref, with commented lines skipped. Empty when it names none.
func RadioLibPin(platformioINI io.Reader) string {
	sc := bufio.NewScanner(platformioINI)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		if m := radiolibGitPin.FindStringSubmatch(line); m != nil {
			return m[1]
		}
		if m := radiolibVersionPin.FindStringSubmatch(line); m != nil {
			return m[1]
		}
	}
	return ""
}

// FindRadioLib returns a RadioLib checkout at the version src pins, fetching
// it into the cache the first time, or "" when src pins nothing and the
// vendored copy should be used. MESHCORE_RADIOLIB overrides it.
func FindRadioLib(ctx context.Context, src string, log io.Writer) (string, error) {
	if p := os.Getenv("MESHCORE_RADIOLIB"); p != "" {
		return p, nil
	}
	f, err := os.Open(filepath.Join(src, "platformio.ini"))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil // no platformio.ini, so no pin to honour
	}
	if err != nil {
		// Unreadable is not the same as absent: building on the vendored
		// copy here would hide why the driver does not compile.
		return "", fmt.Errorf("reading the checkout's RadioLib pin: %w", err)
	}
	pin := RadioLibPin(f)
	_ = f.Close()
	if pin == "" {
		return "", nil
	}
	if !safeRef.MatchString(pin) {
		return "", fmt.Errorf("platformio.ini pins RadioLib at %q, which is not a ref this can fetch", pin)
	}
	home, _ := os.UserHomeDir()
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = filepath.Join(home, ".cache")
	}
	dir := filepath.Join(cache, "meshbench", "deps", "RadioLib-"+pin)
	if _, err := os.Stat(filepath.Join(dir, "src", "RadioLib.h")); err == nil {
		return dir, nil
	}
	if log != nil {
		_, _ = fmt.Fprintf(log, "fetching RadioLib %s, which this checkout pins, once\n", pin)
	}
	_ = os.RemoveAll(dir) // a half-finished fetch from an interrupted run
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	// init and fetch rather than clone --branch, because a pin may be a commit
	// and clone only takes branches and tags.
	for _, args := range [][]string{
		{"init", "-q"},
		{"fetch", "-q", "--depth", "1", "https://github.com/jgromes/RadioLib", pin},
		{"checkout", "-q", "FETCH_HEAD"},
	} {
		//nolint:gosec // G204: fixed git subcommands; the ref is checked against safeRef above.
		cmd := HideConsole(exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...))
		if log != nil {
			cmd.Stderr = log
		}
		if err := cmd.Run(); err != nil {
			_ = os.RemoveAll(dir)
			return "", fmt.Errorf("could not fetch RadioLib %s: %w\n\n"+
				"Check it out yourself and set MESHCORE_RADIOLIB to it", pin, err)
		}
	}
	return dir, nil
}

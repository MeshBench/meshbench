// Building a MeshCore checkout into something a node can run.
//
// This lived in cmd/meshbench, which meant `meshbench dev` could build a
// checkout and nothing else could - so a script comparing a stock build
// against a locally changed one had to shell out to another copy of this
// binary. It is a firmware concern, so it lives with the rest of them and the
// command and the verb both call it.
//
// The whole point of MeshBench's claim to run real firmware is that MeshCore is
// compiled as it stands, with nothing of ours patched into it. A computer with
// a meshcore-native checkout uses its build.sh; any other uses the build tools
// MeshBench downloads (hostbuild.go).
package firmware

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// BuildOptions is one build of one role.
type BuildOptions struct {
	// Source is the top of a MeshCore checkout - the directory holding src/
	// and examples/.
	Source string
	// Role is the application, named as upstream names its example directory:
	// simple_repeater, companion_radio, simple_room_server.
	Role string
	// Label is what to call the result. Empty takes the checkout's git ref,
	// which is what somebody comparing branches wants without asking.
	Label string
	// Log receives the toolchain's own output. Nil discards it - a verb
	// driving this has nowhere to put a compiler's stderr, and swallowing it
	// is better than writing it to the workbench's.
	Log io.Writer
	// Zig is the compiler to build with where there is no meshcore-native
	// checkout. Empty is this computer not having one.
	Zig string
}

// ErrNoBuildTools is a computer with neither a meshcore-native checkout nor
// the build tools.
var ErrNoBuildTools = errors.New("building firmware needs the build tools, which are not on this computer: " +
	"get them from the Resources page")

// Built is what came out.
type Built struct {
	Label string
	Role  string
	Path  string
	Bytes int64
}

// Build compiles a checkout and puts the result in the cache.
//
// The whole sequence, because the parts are useless separately: find the build
// script, find the Crypto library and the RadioLib MeshCore pins, run it, and import what came
// out under a name somebody can pin a node to.
func Build(ctx context.Context, o BuildOptions) (Built, error) {
	src, err := filepath.Abs(o.Source)
	if err != nil {
		return Built{}, err
	}
	if o.Role == "" {
		o.Role = "simple_repeater"
	}
	// Checked before anything is fetched or compiled, because the usual
	// mistake is pointing at src/ or at examples/ rather than at the top, and
	// finding that out after a git clone and a toolchain hunt is a poor way to
	// learn it.
	if _, err := os.Stat(filepath.Join(src, "examples", o.Role)); err != nil {
		return Built{}, fmt.Errorf(
			"%s does not look like a MeshCore checkout: no examples/%s\n\n"+
				"Point at the top of the tree, the directory holding src/ and examples/",
			src, o.Role)
	}
	label := o.Label
	if label == "" {
		label = "local-" + gitRef(ctx, src)
	}
	// Import copies what was built, so the folder it was built into goes.
	out, err := os.MkdirTemp("", "meshbench-build-")
	if err != nil {
		return Built{}, err
	}
	defer func() { _ = os.RemoveAll(out) }()
	bin, err := buildHere(ctx, src, out, o)
	if err != nil {
		return Built{}, err
	}
	in, err := Import(DefaultCacheDir(), bin, label, o.Role, "")
	if err != nil {
		return Built{}, err
	}
	return Built{Label: label, Role: o.Role, Path: in.Path, Bytes: in.Bytes}, nil
}

// buildHere builds with whichever of the two this computer has.
func buildHere(ctx context.Context, src, out string, o BuildOptions) (string, error) {
	if script := FindBuildScript(); script != "" {
		return buildNative(ctx, script, src, o.Role, out, o.Log)
	}
	if o.Zig == "" {
		return "", ErrNoBuildTools
	}
	return buildWithZig(ctx, o.Zig, src, o.Role, out, o.Log)
}

// buildNative runs meshcore-native's build.sh into out and returns what it
// produced.
func buildNative(ctx context.Context, script, src, role, out string, log io.Writer) (string, error) {
	crypto, err := FindCrypto(ctx, log)
	if err != nil {
		return "", err
	}
	radiolib, err := FindRadioLib(ctx, src, log)
	if err != nil {
		return "", err
	}
	cmd := HideConsole(exec.CommandContext(ctx, "bash", script, role, out))
	cmd.Env = append(os.Environ(), "MESHCORE="+src, "CRYPTO="+crypto)
	if radiolib != "" {
		// A build.sh from before RADIOLIB existed ignores it and uses its
		// vendored copy, as it always did.
		cmd.Env = append(cmd.Env, "RADIOLIB="+radiolib)
	}
	if log != nil {
		cmd.Stderr, cmd.Stdout = log, log
	}
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("build failed: %w", err)
	}
	bin := filepath.Join(out, NativeBinaryName(role))
	if _, err := os.Stat(bin); err != nil {
		return "", fmt.Errorf("the build produced no %s", filepath.Base(bin))
	}
	return bin, nil
}

// FindBuildScript locates meshcore-native's build.sh: where MESHCORE_NATIVE
// says, beside the binary, or in the usual checkout. Empty is a computer with
// none, which is any computer nobody develops MeshBench on.
func FindBuildScript() string {
	var candidates []string
	if p := os.Getenv("MESHCORE_NATIVE"); p != "" {
		candidates = append(candidates, filepath.Join(p, "build.sh"))
	}
	if self, err := os.Executable(); err == nil {
		candidates = append(candidates,
			filepath.Join(filepath.Dir(self), "meshcore-native", "build.sh"))
	}
	home, _ := os.UserHomeDir()
	candidates = append(candidates,
		filepath.Join(home, "msim", "meshcore-native", "build.sh"),
		filepath.Join(home, "src", "meshcore-native", "build.sh"))
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

// FindCrypto locates the Crypto library MeshCore builds against, fetching it
// once if it is not already here.
//
// It is one of MeshCore's own lib_deps rather than anything of ours, and
// requiring somebody to clone it by hand before their first build is exactly
// the step this exists to remove.
func FindCrypto(ctx context.Context, log io.Writer) (string, error) {
	if p := os.Getenv("MESHCORE_CRYPTO"); p != "" {
		return p, nil
	}
	home, _ := os.UserHomeDir()
	deps := filepath.Join(depsDir(), "arduinolibs")
	for _, c := range []string{
		filepath.Join(home, "msim", "arduinolibs", "libraries", "Crypto"),
		filepath.Join(home, "src", "arduinolibs", "libraries", "Crypto"),
		filepath.Join(deps, "libraries", "Crypto"),
	} {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}
	if log != nil {
		_, _ = fmt.Fprintln(log, "fetching the Crypto library MeshCore builds against, once")
	}
	if err := FetchGitHub(ctx, "rweather/arduinolibs", cryptoCommit, deps); err != nil {
		return "", fmt.Errorf("could not fetch the Crypto library MeshCore uses: %w", err)
	}
	return filepath.Join(deps, "libraries", "Crypto"), nil
}

// cryptoCommit is the Crypto library's, which has had no release since.
const cryptoCommit = "37a76b8f7516568e1c575b6dc9268da1ccaac6b6"

// depsDir is where the libraries a build is made against are kept.
func depsDir() string {
	cache, err := os.UserCacheDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		cache = filepath.Join(home, ".cache")
	}
	return filepath.Join(cache, "meshbench", "deps")
}

// GitRef names a checkout by its branch, or its short hash when it is not on
// one, reduced to characters a build label can hold.
func GitRef(dir string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return gitRef(ctx, dir)
}

func gitRef(ctx context.Context, dir string) string {
	//nolint:gosec // G204: dir is the requested checkout passed as a separate git -C argument, without a shell.
	out, err := HideConsole(exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "--abbrev-ref", "HEAD")).Output()
	ref := strings.TrimSpace(string(out))
	if err != nil || ref == "" || ref == "HEAD" {
		//nolint:gosec // G204: same local checkout query; the command and revision are fixed.
		out, err = HideConsole(exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "--short", "HEAD")).Output()
		ref = strings.TrimSpace(string(out))
		if err != nil {
			return "build"
		}
	}
	return strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '.' || r == '-' {
			return r
		}
		return '-'
	}, ref)
}

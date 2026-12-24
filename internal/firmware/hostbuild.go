package firmware

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// Building MeshCore for this computer with nothing installed.
//
// meshcore-native's build.sh does the same job on a computer that has bash,
// git and a compiler. This does it with one compiler that carries its own
// headers and libraries, so a computer that has none of those can still try a
// branch. The sources, the host variant and the flags are meshcore-native's:
// a flag changed there is changed here.

// The build sources, pinned: the host variant and the bridge, and the radio
// chip's model that repository takes as a submodule, which an archive leaves
// out.
const (
	nativeRepo   = "MeshBench/meshcore-native"
	nativeCommit = "37de0eda0647fd7f34fb414eccbf7806d6620dcf"
	chipRepo     = "MeshBench/virtual-sx1262"
	chipCommit   = "705d1a11f40402937c7b8f77f8c04d3f01e8a9f9"
)

// BuildToolsDir is the folder, in the tools directory, the compiler unpacks into.
const BuildToolsDir = "build-tools"

// hostTargets is each platform as the compiler names it. The Linux one names
// a C library too, so a build runs on computers older than the one it was
// made on.
var hostTargets = map[string]string{
	"linux/amd64":   "x86_64-linux-gnu.2.28",
	"linux/arm64":   "aarch64-linux-gnu.2.28",
	"windows/amd64": "x86_64-windows-gnu",
	"darwin/arm64":  "aarch64-macos",
	"darwin/amd64":  "x86_64-macos",
}

// hostFlags are build.sh's, which says why each is there.
var hostFlags = []string{
	"-std=c++17", "-O2", "-w", "-fpermissive",
	"-DMESHCORE_HOST_VARIANT=1", "-DNRF52_PLATFORM=1", "-DENABLE_USB_INTERFACE=1",
	"-DRADIOLIB_GODMODE=1", "-DRADIOLIB_STATIC_ONLY=1",
	"-DLORA_FREQ=869.618", "-DLORA_BW=62.5", "-DLORA_SF=8", "-DLORA_CR=5", "-DLORA_TX_POWER=22",
}

// hostBuild is one role of one checkout, on its way to a program.
type hostBuild struct {
	zig, native, crypto, radiolib string // the compiler, and where each source tree is
	src, role                     string
	out                           string // where objects and the program are written
	log                           io.Writer
}

// buildWithZig builds role from the checkout at src into out.
func buildWithZig(ctx context.Context, zig, src, role, out string, log io.Writer) (string, error) {
	if log == nil {
		log = io.Discard
	}
	native, err := nativeSources(ctx, log)
	if err != nil {
		return "", err
	}
	crypto, err := FindCrypto(ctx, log)
	if err != nil {
		return "", err
	}
	radiolib, err := FindRadioLib(ctx, src, log)
	if err != nil {
		return "", err
	}
	if radiolib == "" {
		radiolib = filepath.Join(native, "vendor", "RadioLib")
	}
	// MESHCORE_RADIOLIB may name the library's top or its src.
	if inner := filepath.Join(radiolib, "src"); isDir(inner) {
		radiolib = inner
	}
	// Found through a link on some systems, and it looks for its own library
	// beside where it really is.
	if real, err := filepath.EvalSymlinks(zig); err == nil {
		zig = real
	}
	b := hostBuild{zig: zig, native: native, crypto: crypto, radiolib: radiolib,
		src: src, role: role, out: out, log: log}
	return b.run(ctx)
}

// nativeSources is the pinned build sources, fetched the first time.
func nativeSources(ctx context.Context, log io.Writer) (string, error) {
	dir := filepath.Join(depsDir(), "meshcore-native-"+nativeCommit[:12])
	chip := filepath.Join(dir, "vendor", "virtual-sx1262")
	for _, p := range []struct{ repo, commit, dir, has string }{
		{nativeRepo, nativeCommit, dir, "bridge/main.cpp"},
		{chipRepo, chipCommit, chip, "src/VirtualSX1262.cpp"},
	} {
		if _, err := os.Stat(filepath.Join(p.dir, filepath.FromSlash(p.has))); err == nil {
			continue
		}
		_, _ = fmt.Fprintf(log, "fetching %s, once\n", p.repo)
		if err := FetchGitHub(ctx, p.repo, p.commit, p.dir); err != nil {
			return "", fmt.Errorf("could not fetch the build sources: %w", err)
		}
	}
	return dir, nil
}

func (b hostBuild) run(ctx context.Context) (string, error) {
	target, ok := hostTargets[runtime.GOOS+"/"+runtime.GOARCH]
	if !ok {
		return "", fmt.Errorf("a branch cannot be built on %s/%s yet", runtime.GOOS, runtime.GOARCH)
	}
	extra, err := roleFlags(filepath.Join(b.native, "roles.d", b.role+".flags"))
	if err != nil {
		return "", err
	}
	flags := append([]string{"-target", target}, hostFlags...)
	flags = append(append(flags, "-include", filepath.Join(b.native, "variants", "host", "HostArduino.h")), extra...)
	for _, dir := range b.includes() {
		flags = append(flags, "-I", dir)
	}
	objects, dropped, err := b.compile(ctx, target, flags)
	if err != nil {
		return "", err
	}
	bin := filepath.Join(b.out, NativeBinaryName(b.role))
	// Named from inside the folder they are in: a hundred full paths is more
	// than Windows takes on one command line.
	link := append([]string{"c++", "-target", target, "-s", "-o", filepath.Base(bin)}, objects...)
	if runtime.GOOS == "windows" {
		link = append(link, "-lws2_32", "-static")
	}
	said, err := b.zigRun(ctx, b.out, link)
	if err == nil {
		return bin, nil
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	_, _ = fmt.Fprintf(b.log, "%s\n%s does not link on this MeshCore version.\n"+
		"Sources that did not compile, with the compiler's first error:\n%s",
		strings.TrimSpace(said), b.role, strings.Join(dropped, ""))
	return "", fmt.Errorf("the parts of %s did not link: %w", b.role, err)
}

func (b hostBuild) includes() []string {
	chip := filepath.Join(b.native, "vendor", "virtual-sx1262")
	return []string{
		filepath.Join(b.native, "variants", "host"), filepath.Join(chip, "src"), filepath.Join(chip, "include"),
		filepath.Join(b.src, "src"), filepath.Join(b.src, "examples", b.role), b.crypto,
		filepath.Join(b.src, "lib", "ed25519"), b.radiolib,
	}
}

// compile makes an object of every source that compiles, several at a time,
// and answers their names and a line for each one left out.
func (b hostBuild) compile(ctx context.Context, target string, flags []string) (objects, dropped []string, err error) {
	sources, err := b.sources()
	if err != nil {
		return nil, nil, err
	}
	said := make([]string, len(sources))
	failed := make([]error, len(sources))
	var wg sync.WaitGroup
	next := make(chan int)
	// One processor is left alone: a build runs beside a simulation, and
	// beside whatever else the computer is doing.
	for range max(1, runtime.NumCPU()-1) {
		wg.Go(func() {
			for i := range next {
				said[i], failed[i] = b.compileOne(ctx, target, flags, sources[i], objectName(i))
			}
		})
	}
	for i := range sources {
		next <- i
	}
	close(next)
	wg.Wait()
	if ctx.Err() != nil {
		return nil, nil, ctx.Err()
	}
	for i, s := range sources {
		switch {
		case failed[i] == nil:
			objects = append(objects, objectName(i))
		case s.required:
			_, _ = fmt.Fprintln(b.log, said[i])
			return nil, nil, fmt.Errorf("MeshBench's own part of the build, %s, did not compile: %w", filepath.Base(s.path), failed[i])
		default:
			// Named with forward slashes everywhere, as the branch names them.
			dropped = append(dropped, filepath.ToSlash(fmt.Sprintf("  %s: %s\n", b.short(s.path), firstError(b.short(said[i])))))
		}
	}
	return objects, dropped, nil
}

func objectName(i int) string { return fmt.Sprintf("%03d.o", i) }

// compileOne runs in the checkout, so an error names a file as the branch does.
func (b hostBuild) compileOne(ctx context.Context, target string, flags []string, s source, object string) (string, error) {
	args := append([]string{"c++"}, flags...)
	if s.c {
		args = []string{"cc", "-target", target, "-std=c11", "-O2", "-w", "-I", filepath.Join(b.src, "lib", "ed25519")}
	}
	args = append(append(args, s.flags...), "-c", b.short(s.path), "-o", filepath.Join(b.out, object))
	return b.zigRun(ctx, b.src, args)
}

// short takes the checkout's own folder off the paths in a text.
func (b hostBuild) short(text string) string {
	return strings.ReplaceAll(text, b.src+string(filepath.Separator), "")
}

func (b hostBuild) zigRun(ctx context.Context, dir string, args []string) (string, error) {
	cmd := HideConsole(exec.CommandContext(ctx, b.zig, args...)) //nolint:gosec // G204: the compiler this fetched, and files it found
	cache := zigCache(b.zig)
	cmd.Env = append(os.Environ(), "ZIG_GLOBAL_CACHE_DIR="+cache, "ZIG_LOCAL_CACHE_DIR="+cache)
	cmd.Dir = dir
	var said bytes.Buffer
	cmd.Stdout, cmd.Stderr = &said, &said
	err := cmd.Run()
	return said.String(), err
}

// zigCache is where the compiler keeps its own standard library once it has
// compiled it: inside the build tools, so removing them removes that too, and
// apart from a compiler somebody installed themselves.
func zigCache(zig string) string {
	if tools := filepath.Dir(filepath.Dir(zig)); filepath.Base(tools) == BuildToolsDir {
		return filepath.Join(tools, "cache")
	}
	return filepath.Join(depsDir(), "zig-cache")
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// firstError is the compiler's first complaint in what it said.
func firstError(said string) string {
	for l := range strings.Lines(said) {
		if strings.Contains(l, "error:") {
			return strings.TrimSpace(l)
		}
	}
	return "no error recorded"
}

package firmware

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func plant(t *testing.T, root string, names ...string) {
	t.Helper()
	for _, n := range names {
		p := filepath.Join(root, filepath.FromSlash(n))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// A checkout is fetched as GitHub's archive, so a computer without git can
// build a branch, and one that is there already is replaced whole.
func TestACheckoutArrivesWithoutGit(t *testing.T) {
	var body bytes.Buffer
	z := gzip.NewWriter(&body)
	w := tar.NewWriter(z)
	_ = w.WriteHeader(&tar.Header{Name: "MeshCore-feat-x/src/Mesh.cpp", Typeflag: tar.TypeReg, Mode: 0o644, Size: 3})
	_, _ = w.Write([]byte("new"))
	_ = w.Close()
	_ = z.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/o/MeshCore/tar.gz/feat/x" {
			http.NotFound(rw, r)
			return
		}
		_, _ = rw.Write(body.Bytes())
	}))
	defer srv.Close()
	was := githubArchives
	githubArchives = srv.URL + "/"
	defer func() { githubArchives = was }()

	dir := filepath.Join(t.TempDir(), "checkout")
	plant(t, dir, "src/Gone.cpp")
	if err := FetchGitHub(context.Background(), "o/MeshCore", "nosuch", dir); !errors.Is(err, ErrNoSuchSource) {
		t.Errorf("a branch nobody made said %v", err)
	}
	if !isDir(filepath.Join(dir, "src")) {
		t.Error("a fetch that failed took the last checkout away")
	}
	if err := FetchGitHub(context.Background(), "o/MeshCore", "feat/x", dir); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "src", "Mesh.cpp")); string(b) != "new" {
		t.Errorf("the checkout holds %q", b)
	}
	if _, err := os.Stat(filepath.Join(dir, "src", "Gone.cpp")); err == nil {
		t.Error("the last checkout's file is still there")
	}
}

// What is compiled is MeshCore's shared code, the radio family a node has and
// the one role; a test program or Crypto's own random source would stop the
// link or make a run unrepeatable. A folder's own brackets are not a pattern.
func TestABuildTakesTheFilesARoleIsMadeOf(t *testing.T) {
	root := filepath.Join(t.TempDir(), "a [b]")
	plant(t, root, "mc/src/Mesh.cpp", "mc/src/helpers/BaseChatMesh.cpp", "mc/src/helpers/radiolib/RadioLibWrappers.cpp",
		"mc/src/helpers/ui/Display.cpp", "mc/examples/simple_repeater/main.cpp", "mc/examples/companion_radio/main.cpp",
		"mc/lib/ed25519/sign.c", "native/bridge/main.cpp", "native/variants/host/target.cpp", "native/variants/host/dio_test.cpp",
		"native/vendor/virtual-sx1262/src/abi.cpp", "crypto/AES128.cpp", "crypto/RNG.cpp",
		"rl/Module.cpp", "rl/modules/SX126x/SX1262.cpp", "rl/modules/SX127x/SX1276.cpp")
	at := func(n string) string { return filepath.Join(root, n) }
	b := hostBuild{native: at("native"), crypto: at("crypto"), radiolib: at("rl"), src: at("mc"), role: "simple_repeater"}
	all, err := b.sources()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range all {
		rel, _ := filepath.Rel(root, s.path)
		got = append(got, filepath.ToSlash(rel))
		if ours := strings.HasPrefix(filepath.ToSlash(rel), "native/"); s.required != ours {
			t.Errorf("%s: required is %v", rel, s.required)
		}
	}
	slices.Sort(got)
	want := []string{"crypto/AES128.cpp", "mc/examples/simple_repeater/main.cpp", "mc/lib/ed25519/sign.c",
		"mc/src/Mesh.cpp", "mc/src/helpers/BaseChatMesh.cpp", "mc/src/helpers/radiolib/RadioLibWrappers.cpp",
		"native/bridge/main.cpp", "native/variants/host/target.cpp", "native/vendor/virtual-sx1262/src/abi.cpp",
		"rl/Module.cpp", "rl/modules/SX126x/SX1262.cpp"}
	if !slices.Equal(got, want) {
		t.Errorf("compiles\n%s\nwanted\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A computer with no checkout and no compiler says what to get, in words.
func TestABuildWithNothingToBuildWithSaysWhatToGet(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("MESHCORE_NATIVE", "")
	src := t.TempDir()
	plant(t, src, "examples/simple_repeater/main.cpp")
	if _, err := Build(context.Background(), BuildOptions{Source: src}); !errors.Is(err, ErrNoBuildTools) {
		t.Errorf("said %v", err)
	}
}

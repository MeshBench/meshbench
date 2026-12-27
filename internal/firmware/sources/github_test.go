package sources

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// A fork's release, a web flasher's and a host build's are each read, and a
// pre-release is left out unless the source takes them.
func TestReleasesBecomeBuilds(t *testing.T) {
	jh := Builds(Source{ID: "jhuebert"}, []Release{
		{Tag: "v1.19.0-r2", Published: "2026-12-15T10:00:00Z", Assets: []Asset{
			{Name: "Heltec_v3_repeater-v1.19.0-r2-merged.bin", URL: "u1", Size: 9, Digest: "sha256:ab"},
			{Name: "RAK_4631_repeater-v1.19.0-r2.zip"},
		}},
		{Tag: "v1.19.0-dev.4", Pre: true, Assets: []Asset{{Name: "Heltec_v3_repeater-v1.19.0-dev.4-merged.bin"}}},
	})
	if len(jh) != 1 || jh[0].Version != "v1.19.0-r2" || jh[0].SHA256 != "ab" || jh[0].Released != "2026-12-15" || jh[0].Label() != "jhuebert-v1.19.0-r2" {
		t.Errorf("jhuebert: %+v", jh)
	}

	wm := Builds(Source{ID: "wadamesh", Pre: true}, []Release{{Tag: "beta_113", Pre: true, Assets: []Asset{
		{Name: "manifest-tdeck.json"}, {Name: "manifest-crowpanel-35.json"}, {Name: "version.json"},
		{Name: "wadamesh-tdeck-merged.bin"}, {Name: "wadamesh-tdeck.bin"}, {Name: "wadamesh-crowpanel-35-merged.bin"},
	}}})
	runs := map[string]Runs{}
	for _, b := range wm {
		runs[b.File] = b.Runs
	}
	if runs["wadamesh-tdeck-merged.bin"] != RunsEmulated || runs["wadamesh-tdeck.bin"] != RunsFlashOnly || runs["wadamesh-crowpanel-35-merged.bin"] != RunsFlashOnly || len(wm) != 3 {
		t.Errorf("wadamesh: %v", runs)
	}

	host := "meshcore-simple_repeater-" + runtime.GOOS + "-" + runtime.GOARCH
	nb := Builds(Source{ID: Native}, []Release{{Tag: "repeater-v1.19.0", Assets: []Asset{{Name: host}, {Name: "meshcore-simple_repeater-plan9-mips"}}}})
	if len(nb) != 1 || nb[0].Runs != RunsHere || nb[0].Version != "v1.19.0" || nb[0].Role != "simple_repeater" || nb[0].Label() != "repeater-v1.19.0" {
		t.Errorf("native: %+v", nb)
	}
}

// A folder's named files and its PlatformIO builds are read, and a build made
// there is dated by when it was made.
func TestAFolderOfBuildsIsRead(t *testing.T) {
	d := t.TempDir()
	env := filepath.Join(d, ".pio", "build", "Heltec_v3_repeater")
	_ = os.MkdirAll(env, 0o755)
	_ = os.WriteFile(filepath.Join(env, "firmware-merged.bin"), []byte("x"), 0o644)
	_ = os.WriteFile(filepath.Join(env, "firmware.elf"), []byte("x"), 0o644)
	_ = os.WriteFile(filepath.Join(d, "RAK_4631_repeater-v1.19.0-r2.uf2"), []byte("xy"), 0o644)
	bs, err := Folder(Source{ID: "mine", Path: d})
	if err != nil || len(bs) != 2 {
		t.Fatalf("folder: %v %+v", err, bs)
	}
	for _, b := range bs {
		if b.Runs != RunsEmulated || b.Path == "" || b.Version == "" {
			t.Errorf("folder build: %+v", b)
		}
	}
	if _, err := Folder(Source{ID: "gone", Path: filepath.Join(d, "nope")}); err == nil {
		t.Error("a folder that is not there was read")
	}
}

// An application on its own needs its build's other parts to start a board.
func TestAFoldersApplicationRunsWithItsPartsBeside(t *testing.T) {
	d := t.TempDir()
	env := filepath.Join(d, "Heltec_v3_repeater")
	_ = os.MkdirAll(env, 0o755)
	_ = os.WriteFile(filepath.Join(env, "firmware.bin"), []byte("x"), 0o644)
	runs := func() Runs {
		bs, err := Folder(Source{ID: "mine", Path: d})
		if err != nil || len(bs) != 1 {
			t.Fatalf("folder: %v %+v", err, bs)
		}
		return bs[0].Runs
	}
	if got := runs(); got != RunsFlashOnly {
		t.Errorf("alone it reads as %q", got)
	}
	_ = os.WriteFile(filepath.Join(env, "bootloader.bin"), []byte("x"), 0o644)
	_ = os.WriteFile(filepath.Join(env, "partitions.bin"), []byte("x"), 0o644)
	if got := runs(); got != RunsEmulated {
		t.Errorf("with its parts it reads as %q", got)
	}
}

// Sources are added once, by repository or folder; the listed ones stay.
func TestSourcesAreAddedOnceAndListedOnesStay(t *testing.T) {
	st := Store{Path: filepath.Join(t.TempDir(), "sources.json")}
	s, err := st.Add("https://github.com/someone/MeshCore/", "")
	if err != nil || s.Repo != "someone/MeshCore" || s.Kind != KindGitHub {
		t.Fatalf("add repo: %v %+v", err, s)
	}
	if _, err := st.Add("someone/MeshCore", ""); err == nil {
		t.Error("the same repository was added twice")
	}
	if _, err := st.Add("jhuebert/MeshCore", ""); err == nil {
		t.Error("a listed source was added again")
	}
	if f, err := st.Add(t.TempDir(), "My builds"); err != nil || f.Kind != KindFolder || f.Name != "My builds" {
		t.Errorf("add folder: %v %+v", err, f)
	}
	if _, err := st.Add("/no/such/place", ""); err == nil {
		t.Error("a folder that is not there was added")
	}
	all, _ := st.List()
	if len(all) != len(Listed)+2 {
		t.Errorf("%d sources, want %d", len(all), len(Listed)+2)
	}
	if err := st.Remove(Official); err == nil {
		t.Error("a listed source was removed")
	}
	if err := st.Remove(s.ID); err != nil {
		t.Error(err)
	}
}

// ZephCore names its files for Zephyr board targets and leaves the version to
// the release's tag.
func TestAZephyrReleaseIsReadByBoardRoleAndTag(t *testing.T) {
	got := Builds(Source{ID: "zephcore"}, []Release{{Tag: "1.19.1-zephcore", Assets: []Asset{
		{Name: "rak4631-repeater-e6da09f.uf2"},
		{Name: "rak4631-repeater-e6da09f.zip"},
		{Name: "heltec_wifi_lora32_v3-esp32s3-procpu-companion-e6da09f-merged.bin"},
		{Name: "heltec_wifi_lora32_v3-esp32s3-procpu-companion-e6da09f-update.bin"},
		{Name: "heltec_t114-companion-noscreen-e6da09f.uf2"},
		{Name: "heltec_wifi_lora32_v43-esp32s3-procpu-repeater-e6da09f-merged.bin"},
		{Name: "SoftDevice_v6_formatter.uf2"},
		{Name: "xiao_mg24-repeater-e6da09f.hex"},
	}}})
	want := []struct {
		device, role, variant string
		runs                  Runs
	}{
		{"RAK_4631", "simple_repeater", "", RunsEmulated},
		{"Heltec_v3", "companion_radio", "", RunsEmulated},
		// The application alone, for a board that already has the rest.
		{"Heltec_v3", "companion_radio", "", RunsFlashOnly},
		{"Heltec_t114", "companion_radio", "noscreen", RunsEmulated},
		// The V4.3 has another front end than the V4 MeshBench has.
		{"", "simple_repeater", "", RunsFlashOnly},
	}
	if len(got) != len(want) {
		t.Fatalf("read %d builds, want %d: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		b := got[i]
		if b.Device != w.device || b.Role != w.role || b.Variant != w.variant || b.Runs != w.runs || b.Label() != "zephcore-1.19.1" {
			t.Errorf("%s: %q %q %q %q %q, want %+v", b.File, b.Device, b.Role, b.Variant, b.Runs, b.Label(), w)
		}
	}
}

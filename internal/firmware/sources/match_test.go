package sources

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func release(tag string, names ...string) []Release {
	r := Release{Tag: tag}
	for _, n := range names {
		r.Assets = append(r.Assets, Asset{Name: n, URL: "https://maker.example/" + n})
	}
	return []Release{r}
}

// A name MeshBench does not know is a board once somebody says which, and one
// it takes for the wrong board is put right the same way.
func TestAPublishedNameIsTheBoardSomebodySays(t *testing.T) {
	rs := release("v1.19.0", "MyHandheld_companion_radio_ble-v1.19.0-merged.bin", "Heltec_v3_repeater-v1.19.0-merged.bin")
	src := Source{ID: "x"}
	if b := Builds(src, rs)[0]; b.Device != "" || b.Runs != RunsFlashOnly {
		t.Fatalf("before: %+v", b)
	}
	src.Matches = []Match{{Name: "myhandheld", Device: "LilyGo_TDeck"}, {Name: "Heltec_v3", Device: NoBoard}}
	bs := Builds(src, rs)
	if bs[0].Device != "LilyGo_TDeck" || bs[0].Runs != RunsEmulated || bs[0].LibraryRole() != "companion_radio_ble" {
		t.Errorf("matched: %+v", bs[0])
	}
	if got := bs[0].Label(); got != "x-MyHandheld-v1.19.0" {
		t.Errorf("filed as %s, which the board's own build could be as well", got)
	}
	if bs[1].Device != "" || bs[1].Runs != RunsFlashOnly {
		t.Errorf("matched to no board: %+v", bs[1])
	}
}

// A file whose name says nothing is offered for matching rather than dropped,
// and is a build once it has a board and a program.
func TestAFileThatDoesNotSayWhatItIsCanBeMatched(t *testing.T) {
	rs := release("v2.1", "handheld-v2.1-merged.bin", "bootloader.bin", "handheld-ota.bin", "RAK_4631_repeater-v2.1.zip", "RAK_4631_repeater-v2.1.uf2")
	src := Source{ID: "x"}
	bs, unread := Read(src, rs)
	if len(bs) != 1 || len(unread) != 1 || unread[0].Board != "handheld" {
		t.Fatalf("builds %+v\nunread %+v", bs, unread)
	}
	names := Names(src, bs, unread)
	if len(names) != 2 || names[1].Name != "handheld" || !names[1].Unread || names[0].Device != "RAK_4631" {
		t.Errorf("names: %+v", names)
	}
	src.Matches = []Match{{Name: "handheld", Device: "LilyGo_TDeck", Role: "companion_radio", Variant: "usb"}}
	bs, unread = Read(src, rs)
	if len(unread) != 0 || len(bs) != 2 || bs[0].Runs != RunsEmulated || bs[0].Version != "v2.1" || bs[0].LibraryRole() != "companion_radio_usb" {
		t.Errorf("once matched: %+v, unread %+v", bs, unread)
	}
	if n := Names(src, bs, unread)[0]; !n.Set || !n.Unread || n.Role != "companion_radio" {
		t.Errorf("a matched file no longer says it needs its program: %+v", n)
	}
}

func TestMatchesAreKeptWithTheirSourceAndCheckedFirst(t *testing.T) {
	st := Store{Path: filepath.Join(t.TempDir(), "sources.json")}
	for want, ms := range map[string][]Match{
		"no board called": {{Name: "a", Device: "Nothing"}},
		"twice":           {{Name: "a-b", Device: "Heltec_v3"}, {Name: "A_B", Device: NoBoard}},
		"needs the name":  {{Device: "Heltec_v3"}},
	} {
		if _, err := st.Edit("jhuebert", Edit{Matches: &ms}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%v: %v, want %q", ms, err, want)
		}
	}
	got, err := st.Edit("jhuebert", Edit{Matches: &[]Match{{Name: "mine", Device: "heltec_v3"}, {Name: "tdeck", Device: "LilyGo_TDeck"}}})
	if err != nil || len(got.Matches) != 1 || got.Matches[0].Device != "Heltec_v3" || !got.Changed {
		t.Fatalf("%+v, %v", got, err)
	}
	all, _ := st.List()
	if len(all[2].Matches) != 1 || !all[2].Changed {
		t.Errorf("read back: %+v", all[2])
	}
	if back, _ := st.Edit("jhuebert", Edit{Matches: &[]Match{}}); back.Changed {
		t.Errorf("with its matches gone it is as it came: %+v", back)
	}
}

// What a program needs is put on every build of it, that one only, and a
// bootloader of somebody's own is enough for a build that wants one.
func TestANeedGoesWithEveryBuildOfOneProgram(t *testing.T) {
	st := Store{Path: filepath.Join(t.TempDir(), "sources.json")}
	src, err := st.SetNeed("jhuebert", Need{Name: "Heltec_v3", Role: "simple_repeater", Bootloader: "/b/bootloader.bin"}, "")
	if err != nil {
		t.Fatal(err)
	}
	bs := Builds(src, release("v1.19.0", "Heltec_v3_repeater-v1.19.0-merged.bin", "Heltec_v3_room_server-v1.19.0-merged.bin"))
	if bs[0].Needs.Bootloader == "" || bs[1].Needs.Bootloader != "" {
		t.Errorf("needs: %+v and %+v", bs[0].Needs, bs[1].Needs)
	}
	if src, err = st.SetNeed("jhuebert", Need{Name: "heltec-v3", Role: "simple_repeater"}, "heltec_v4"); err != nil || len(src.Needs) != 0 || src.Matches[0].Device != "heltec_v4" {
		t.Errorf("cleared and moved: %+v, %v", src, err)
	}
	a := Asset{Name: "rak4631-1.0.zip", Board: "rak4631", Role: "simple_repeater"}
	bare := Source{ID: "x", Needs: []Need{{Name: "rak4631", Role: "simple_repeater", Bootloader: "/b/own.zip"}}}
	if b := Builds(Source{ID: "x"}, []Release{{Tag: "1.0", Assets: []Asset{a}}})[0]; b.Runs != RunsFlashOnly {
		t.Errorf("without a bootloader: %+v", b)
	}
	if b := Builds(bare, []Release{{Tag: "1.0", Assets: []Asset{a}}})[0]; b.Runs != RunsEmulated {
		t.Errorf("with one of somebody's own: %+v", b)
	}
}

// Any page that links to firmware can be a source.
func TestAPageOfPlainLinksIsRead(t *testing.T) {
	html := `<a href='files/Heltec_v3_repeater-v1.2.3-merged.bin'>Heltec</a> <a class=x href="/dl/handheld_1.4.0.bin?raw=1">Ours</a>
		<a href="https://elsewhere.example/other-1.0.bin">Elsewhere</a> <a href="manual.pdf">Manual</a>`
	bs, unread := Read(Source{ID: "x", Kind: KindPage}, readPage("https://maker.example/fw/", html))
	if len(bs) != 1 || bs[0].URL != "https://maker.example/fw/files/Heltec_v3_repeater-v1.2.3-merged.bin" || bs[0].Version != "v1.2.3" {
		t.Errorf("builds: %+v", bs)
	}
	if len(unread) != 1 || unread[0].Board != "handheld" || unread[0].Version != "1.4.0" {
		t.Errorf("unread: %+v", unread)
	}
}

func TestAFolderOffersWhatItCouldNotRead(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"mine-1.0.bin", "partitions.bin", filepath.Join("build", "my_board", "firmware.bin")} {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, n)), 0o755)
		_ = os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o644)
	}
	_, unread, err := ReadFolder(Source{ID: "f", Path: dir})
	if err != nil || len(unread) != 2 || unread[0].Board != "my_board" || unread[1].Board != "mine" {
		t.Errorf("unread %+v, %v", unread, err)
	}
}

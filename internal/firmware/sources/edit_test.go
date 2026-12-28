package sources

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func ptr[T any](v T) *T { return &v }

func TestAnySourceCanBeChangedAndAListedOnePutBack(t *testing.T) {
	st := Store{Path: filepath.Join(t.TempDir(), "sources.json")}
	was := listedAs("jhuebert")
	got, err := st.Edit("jhuebert", Edit{Where: ptr("https://github.com/someone/MeshCore/releases"), Name: ptr("Someone"), Pre: ptr(true)})
	if err != nil {
		t.Fatal(err)
	}
	if got.Repo != "someone/MeshCore" || got.Name != "Someone" || !got.Pre || !got.Changed || !got.Listed || got.ID != "jhuebert" || got.Note != was.Note {
		t.Errorf("changed to %+v", got)
	}
	all, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != len(Listed) || !reflect.DeepEqual(all[2], got) {
		t.Errorf("read back as %+v", all)
	}
	if err := st.Remove("jhuebert"); err == nil {
		t.Error("a changed listed source was removed")
	}
	if back, err := st.Reset("jhuebert"); err != nil || !reflect.DeepEqual(back, was) {
		t.Errorf("put back as %+v, %v", back, err)
	}
	if all, _ := st.List(); !reflect.DeepEqual(all[2], was) {
		t.Errorf("after putting it back: %+v", all[2])
	}
}

func TestAChangeThatWouldMixUpBuildsIsRefused(t *testing.T) {
	st := Store{Path: filepath.Join(t.TempDir(), "sources.json")}
	for _, c := range []struct {
		id   string
		e    Edit
		want string
	}{
		{Official, Edit{Where: ptr("someone/MeshCore")}, "filed as MeshCore's own"},
		{"jhuebert", Edit{Where: ptr("IoTThinks/EasySkyMesh")}, "already a source, as EasySkyMesh"},
		{"jhuebert", Edit{Where: ptr("nothing here")}, "is not a GitHub owner/name, a web page or a folder"},
		{"nobody", Edit{}, "no source called nobody"},
	} {
		if _, err := st.Edit(c.id, c.e); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.id, err, c.want)
		}
	}
	if _, err := st.Edit(Official, Edit{Where: ptr("meshcore-dev/MeshCore"), Pre: ptr(true)}); err != nil {
		t.Errorf("the official source with its own address: %v", err)
	}
}

func TestAnAddedSourceIsReadFromWhatItsAddressIs(t *testing.T) {
	st := Store{Path: filepath.Join(t.TempDir(), "sources.json")}
	for where, want := range map[string]Source{
		"someone/MeshCore":                  {ID: "someone-meshcore", Name: "someone/MeshCore", Kind: KindGitHub, Repo: "someone/MeshCore"},
		"https://example.org/firmware.html": {ID: "page-example-org", Name: "example.org", Kind: KindPage, Page: "https://example.org/firmware.html"},
		"https://example.com/firmware":      {ID: "page-example-com", Name: "example.com", Kind: KindPage, Page: "https://example.com/firmware"},
	} {
		if got, err := st.Add(where, ""); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %+v, %v", where, got, err)
		}
	}
	got, err := st.Edit("someone-meshcore", Edit{Name: ptr("Mine"), Note: ptr("my fork")})
	if err != nil || got.Name != "Mine" || got.Note != "my fork" || got.Changed {
		t.Errorf("edited to %+v, %v", got, err)
	}
	if err := st.Remove("someone-meshcore"); err != nil {
		t.Error(err)
	}
}

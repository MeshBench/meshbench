package provider

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readAs(t *testing.T, name, body string) ([]NodeRecord, error) {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return ReadPositions(p)
}

func TestReadPositionsReadsEachKindOfFile(t *testing.T) {
	for name, body := range map[string]string{
		"a.csv": "Name,Lat,Lon,Height,Kind\nHill,56.25,-3.5,12,repeater\n",
		"b.csv": "\xef\xbb\xbflongitude;latitude;name;height\n-3.5;56.25;Hill;12\n",
		"c.kml": `<kml><Document><Folder><Placemark><name>Hill</name><Point><coordinates>-3.5,56.25,300</coordinates></Point></Placemark><Placemark><name>Road</name><LineString><coordinates>1,2 3,4</coordinates></LineString></Placemark></Folder></Document></kml>`,
		"d.gpx": `<gpx><wpt lat="56.25" lon="-3.5"><ele>300</ele><name>Hill</name></wpt></gpx>`,
	} {
		got, err := readAs(t, name, body)
		if err != nil || len(got) != 1 || got[0].Name != "Hill" || got[0].Lat != 56.25 || got[0].Lon != -3.5 {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
		if strings.HasSuffix(name, ".gpx") && got[0].HeightAGLm != 0 {
			t.Error("an elevation above the sea was taken for a mast")
		}
	}
}

func TestReadPositionsSaysWhatIsWrong(t *testing.T) {
	for _, c := range []struct{ name, body, want string }{
		{"a.csv", "Hill,56.25,-3.5\n", "naming the columns"},
		{"b.csv", "name,lat,lon\nHill,north,west\n", "line 2"},
		{"c.csv", "name,lat,lon\nHill,-3.5,256.25\n", "wrong way round"},
		{"d.gpx", `<gpx><trk><trkseg/></trk></gpx>`, "waypoints"},
		{"e.docx", "x", "CSV, KML, KMZ and GPX"},
	} {
		if _, err := readAs(t, c.name, c.body); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.name, err, c.want)
		}
	}
}

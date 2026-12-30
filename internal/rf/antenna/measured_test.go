package antenna_test

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/rf/antenna"
)

// beam is a file whose pattern is easy to know: a decibel down for every 10
// degrees round, one for every 5 degrees up or down, and a null at 40 degrees.
func beam(gain string) string {
	var b strings.Builder
	b.WriteString("NAME Test beam\nFREQUENCY 868\n" + gain + "\nHORIZONTAL 360\n")
	for d := range 360 {
		off := math.Min(float64(d), float64(360-d))
		if d == 40 {
			off = 300
		}
		fmt.Fprintf(&b, "%d %.2f\n", d, off/10)
	}
	b.WriteString("VERTICAL 360\n")
	for d := range 360 {
		fmt.Fprintf(&b, "%d.0\t%.2f\n", d, math.Min(float64(d), float64(360-d))/5)
	}
	return b.String()
}

func TestAMakersFileIsReadAsItsPattern(t *testing.T) {
	m, err := antenna.ReadMSI(strings.NewReader(beam("GAIN 12.0 dBi")))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ az, el, want float64 }{
		{0, 0, 12}, {-30, 0, 9}, {40, 0, -18}, {180, 0, -6}, {0, -10, 10}, {0, 10, 10}, {10.5, 0, 10.95},
	} {
		if g := m.GainDBi(c.az, c.el); math.Abs(g-c.want) > 0.01 {
			t.Errorf("at %g round and %g up it gives %.2f dBi, want %.2f", c.az, c.el, g, c.want)
		}
	}
	if m.Name() != "Test beam" {
		t.Errorf("called %q", m.Name())
	}
}

func TestAGainIsOverADipoleUnlessItSaysOtherwise(t *testing.T) {
	for line, want := range map[string]float64{"GAIN 10": 12.15, "GAIN 10 dBd": 12.15, "GAIN 10.0dBi": 10, "gain 10 dBi": 10} {
		m, err := antenna.ReadMSI(strings.NewReader(beam(line)))
		if err != nil {
			t.Fatalf("%s: %v", line, err)
		}
		if math.Abs(m.PeakDBi()-want) > 0.001 {
			t.Errorf("%s read as %.2f dBi, want %.2f", line, m.PeakDBi(), want)
		}
	}
}

func TestAFileThatIsNotAPatternIsRefused(t *testing.T) {
	whole := beam("GAIN 10 dBi")
	for what, body := range map[string]string{
		"empty": "", "no gain": beam(""), "cut short": whole[:len(whole)-400],
		"one cut": whole[:strings.Index(whole, "VERTICAL")], "not numbers": strings.Replace(whole, "7 0.70", "7 x", 1),
	} {
		if _, err := antenna.ReadMSI(strings.NewReader(body)); err == nil {
			t.Errorf("%s was taken as a pattern", what)
		}
	}
}

func TestAMeasuredPatternIsKeptWithTheNetwork(t *testing.T) {
	m, err := antenna.ReadMSI(strings.NewReader(beam("GAIN 12 dBi")))
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(antenna.Mounted{Pattern: m, BearingDeg: 90})
	if err != nil {
		t.Fatal(err)
	}
	var back antenna.Mounted
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if g := back.GainTowardsDBi(130, 0); math.Abs(g+18) > 0.01 {
		t.Errorf("after saving, its null gives %.2f dBi, want -18", g)
	}
	if err := json.Unmarshal([]byte(`{"pattern":{"type":"measured","measured":{"horizontal_db":[1]}}}`), &back); err == nil {
		t.Error("a pattern with one point was opened")
	}
}

package study

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

func nodeAt(name string, kind scenario.Kind, lat, lon float64) scenario.Node {
	n := scenario.Node{Name: name, Kind: kind}
	n.Position.Lat, n.Position.Lon = lat, lon
	return n
}

// The shared box must hold every node with room past the outermost mast, and
// its pixel grid must follow the ground's aspect, not the degrees'.
func TestMapBoxCoversEveryNodeWithMargin(t *testing.T) {
	nodes := []scenario.Node{
		nodeAt("a", scenario.SimpleRepeater, 56.0, -4.0),
		nodeAt("b", scenario.SimpleRepeater, 56.2, -3.0),
	}
	south, north, west, east, w, h, err := mapBox(nodes, mapGridDefault)
	if err != nil {
		t.Fatal(err)
	}
	if south >= 56.0 || north <= 56.2 || west >= -4.0 || east <= -3.0 {
		t.Fatalf("box [%f %f %f %f] does not clear the nodes", south, north, west, east)
	}
	// 0.2 deg of latitude is ~22 km; 1 deg of longitude at 56N is ~62 km.
	// East-west is the long way, so the grid's long edge must be east-west.
	if w <= h {
		t.Fatalf("grid %dx%d ignores the ground's aspect", w, h)
	}
	if w != mapGridDefault {
		t.Fatalf("long edge is %d, want %d", w, mapGridDefault)
	}
}

func TestMapBoxRefusesEmptiness(t *testing.T) {
	if _, _, _, _, _, _, err := mapBox(nil, mapGridDefault); err == nil {
		t.Fatal("an empty network produced a box")
	}
}

// Companions and observers must not paint "coverage": one is somebody's
// pocket and the other never transmits.
func TestInfrastructureExcludesPocketsAndObservers(t *testing.T) {
	nodes := []scenario.Node{
		nodeAt("r", scenario.SimpleRepeater, 56, -3),
		nodeAt("a", scenario.AdvancedRepeater, 56, -3),
		nodeAt("s", scenario.RoomServer, 56, -3),
		nodeAt("c", scenario.Companion, 56, -3),
		nodeAt("o", scenario.SDRObserver, 56, -3),
	}
	got := infrastructure(nodes)
	if len(got) != 3 {
		t.Fatalf("kept %d nodes, want the 3 infrastructure kinds", len(got))
	}
	for _, n := range got {
		if n.Kind == scenario.Companion || n.Kind == scenario.SDRObserver {
			t.Fatalf("%s (%s) is not infrastructure", n.Name, n.Kind)
		}
	}
}

// The resolution knob must move the shared grid, refuse nonsense, and leave
// the default alone when unset.
func TestCoverageResolutionGovernsTheGrid(t *testing.T) {
	var s session.Sim
	if got := coverageCells(&s); got != mapGridDefault {
		t.Fatalf("unset resolution gives %d, want the default %d", got, mapGridDefault)
	}
	s.SetCoverageCells(512)
	if got := coverageCells(&s); got != 512 {
		t.Fatalf("set resolution gives %d, want 512", got)
	}
	nodes := []scenario.Node{
		nodeAt("a", scenario.SimpleRepeater, 56.0, -4.0),
		nodeAt("b", scenario.SimpleRepeater, 56.2, -3.0),
	}
	_, _, _, _, w, _, err := mapBox(nodes, coverageCells(&s))
	if err != nil {
		t.Fatal(err)
	}
	if w != 512 {
		t.Fatalf("long edge %d, want the chosen 512", w)
	}
	s.SetCoverageCells(7) // out of range: the default answers, not the nonsense
	if got := coverageCells(&s); got != mapGridDefault {
		t.Fatalf("out-of-range resolution gives %d, want the default", got)
	}
}

// The raster stopped in a straight line at the study area's border, and a
// repeater outside it drew nothing.
func TestARasterReachesRoundEveryStation(t *testing.T) {
	out := nodeAt("out", scenario.SimpleRepeater, 54.3, -4.4)
	in := nodeAt("in", scenario.SimpleRepeater, 57, -4)
	south, north, west, east := roundStations(54.6, 61, -9, 0, []scenario.Node{out, in})
	if km := (54.3 - south) * 111.32; km < reachKm-0.1 {
		t.Errorf("the picture stops %.0f km south of a repeater outside the study area", km)
	}
	if north != 61 || west != -9 || east != 0 {
		t.Errorf("the rest of the study area moved: %v %v %v", north, west, east)
	}
}

// A sharp raster runs for minutes, and nothing stopped one.
func TestGroundIsSilentOnceItsRasterIsStopped(t *testing.T) {
	stop := false
	g := untilStopped{hill{}, func() bool { return stop }}
	if _, ok := g.ElevationM(56, -4); !ok {
		t.Fatal("no ground before it was stopped")
	}
	stop = true
	if _, ok := g.ElevationM(56, -4); ok {
		t.Error("still sampling after it was stopped")
	}
}

type hill struct{}

func (hill) ElevationM(_, _ float64) (float64, bool) { return 100, true }

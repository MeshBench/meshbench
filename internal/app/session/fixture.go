// Loading a shipped network into the state layer.
//
// Through internal/fixture rather than a JSON struct of its own. The ad hoc
// parser this replaced read the six fields the map happened to need, which
// meant the boundaries, the study margin, the antennas and the radio settings
// were all absent from a file that contained every one of them - and absent
// silently, which is the part that matters.
package session

import (
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/app/fixture"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/rf/antenna"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// Loaded is everything one fixture supplies the interface.
type Loaded struct {
	nodes      []state.Node
	scene      []scenario.Node
	areas      []state.Area
	margin     float64
	sends      []state.Send
	assertions []state.Assertion
	links      []scenario.PinnedLink
	seed       uint64
	freqMHz    float64
	excessDB   *float64
	starts     *time.Time
	zone       string
}

func LoadFixture(path string) (Loaded, error) {
	f, err := fixture.Load(path)
	if err != nil {
		return Loaded{}, err
	}
	out := Loaded{
		scene:  f.Nodes,
		margin: f.MarginKm,
		nodes:  stateNodes(f.Nodes),
		links:  f.Links,
		seed:   f.Seed, freqMHz: f.FreqMHz, excessDB: f.ExcessLossDB, starts: f.Starts, zone: f.LocalTime,
	}
	for _, snd := range f.Sends {
		out.sends = append(out.sends, state.Send{
			Node: snd.Node, AtMs: snd.AtMs, EveryMs: snd.EveryMs,
			Command: snd.Command,
		})
	}
	for _, a := range f.Assertions {
		out.assertions = append(out.assertions, state.Assertion{
			Kind: a.Kind, Node: a.Node, WithinMs: a.WithinMs,
			AtLeast: a.AtLeast, AtMost: a.AtMost, MaxPct: a.MaxPct,
		})
	}
	for _, a := range f.Areas {
		out.areas = appendArea(out.areas, areaOf(a.Name, a.Boundaries))
	}
	return out, nil
}

// FixtureOf is LoadFixture the other way round: the whole study under a name,
// as a file that opens as the same one. What is added to one belongs in both.
func (s *Sim) FixtureOf(w *state.World, name string) fixture.Fixture {
	f := fixture.Fixture{
		Name: name, Saved: time.Now().UTC(), Nodes: s.nodes, Seed: w.Seed, FreqMHz: s.freqMHz,
		MarginKm: w.MarginKm, Links: w.PinnedLinks,
	}
	if s.excessSet {
		db := s.excessLossDB
		f.ExcessLossDB = &db
	}
	f.Starts, f.LocalTime = s.clock.saved()
	f.Format = fixture.FormatFor(f.Links, f.ExcessLossDB)
	for _, b := range boundariesOf(w.Areas) {
		f.Areas = append(f.Areas, fixture.Area{Name: b.Name, Boundaries: []scenario.Boundary{b}})
	}
	for _, snd := range w.Sends {
		f.Sends = append(f.Sends, fixture.Send(snd))
	}
	for _, a := range w.Assertions {
		f.Assertions = append(f.Assertions, fixture.Assertion(a))
	}
	return f
}

// appendArea adds a study area unless the same place is already in the list.
//
// The same rule boundary.accept applies, said again here because a fixture does
// not come in through that verb. Three shipped fixtures carry "Fife" twice,
// byte for byte - they were built by hand before accept learned to refuse a
// place it already had, and opening one put the duplicate straight back into
// the world past the guard. Everything that walks the areas then walked it
// twice: the boundary drawn twice on the map, "2 areas" in the session log,
// "Study areas 2" on the overview, and a Boundary panel listing the same place
// with the same ring and point counts on two rows, which reads as a fault in
// the panel.
//
// Corrected on load rather than only in the files, so a fixture somebody else
// saved before the guard existed is corrected too.
func appendArea(areas []state.Area, add state.Area) []state.Area {
	for _, a := range areas {
		if strings.EqualFold(a.Name, add.Name) {
			return areas
		}
	}
	return append(areas, add)
}

// areaOf is the one way a set of boundaries becomes a study area.
//
// One, because there were three, and two of them dropped the holes: a loch or
// an enclave came out of the GeoJSON reader, survived into the scenario, and
// then vanished on its way to the snapshot the map draws from - so a study area
// accepted by name covered water that the same area loaded from a fixture did
// not. Nothing said so; the shape was simply a little larger than the place.
func areaOf(name string, boundaries []scenario.Boundary) state.Area {
	area := state.Area{Name: name}
	for _, b := range boundaries {
		for _, ring := range b.Rings {
			area.Rings = append(area.Rings, ringOf(ring))
		}
		for _, hole := range b.Holes {
			area.Holes = append(area.Holes, ringOf(hole))
		}
	}
	return area
}

// boundariesOf is areaOf the other way round: the study areas a network was
// loaded with, as the geometry the importer and the prune filter by.
//
// Each boundary carries its area's name, which is how boundary.remove finds the
// geometry that belongs to the area being taken out.
func boundariesOf(areas []state.Area) []scenario.Boundary {
	var out []scenario.Boundary
	for _, a := range areas {
		b := scenario.Boundary{Name: a.Name}
		for _, r := range a.Rings {
			b.Rings = append(b.Rings, sceneRing(r))
		}
		for _, h := range a.Holes {
			b.Holes = append(b.Holes, sceneRing(h))
		}
		out = append(out, b)
	}
	return out
}

func sceneRing(r []state.Point) scenario.Ring {
	out := make(scenario.Ring, 0, len(r))
	for _, p := range r {
		out = append(out, scenario.LatLon{Lat: p.Lat, Lon: p.Lon})
	}
	return out
}

// ringOf converts a scenario ring to the flat form the renderer wants. The
// interface does not want scenario types in its snapshot: a snapshot the
// renderer holds for several frames must not alias anything the store can
// still write to.
func ringOf(r scenario.Ring) []state.Point {
	out := make([]state.Point, 0, len(r))
	for _, p := range r {
		out = append(out, state.Point{Lat: p.Lat, Lon: p.Lon})
	}
	return out
}

// patternSamples is how finely the antenna pattern is sampled: every ten
// degrees, which is smooth enough at the size it is drawn and cheap enough to
// keep on every node in the snapshot.
const patternSamples = 36

// patternOf samples an antenna's horizontal gain, or returns nil.
//
// At the horizon, because a map is a plan view: what a downtilt does to the
// gain towards a hilltop is a question for the budget panel, which has the
// geometry to answer it.
func patternOf(n scenario.Node) []float64 {
	if n.Antenna.Pattern == nil {
		return nil
	}
	out := make([]float64, patternSamples)
	for i := range out {
		out[i] = n.Antenna.GainTowardsDBi(float64(i)*360/patternSamples, 0)
	}
	return out
}

// antennaOf is what a node's antenna is, in the words it was chosen in, for the
// form that edits it.
//
// A pattern this package cannot describe leaves the type empty, which the panel
// says out loud. Guessing at a name would put a control on screen offering to
// change an antenna into something it never was.
func antennaOf(n scenario.Node) state.Antenna {
	if n.Antenna.Pattern == nil {
		return state.Antenna{}
	}
	shape, err := antenna.ShapeOf(n.Antenna.Pattern)
	if err != nil {
		return state.Antenna{}
	}
	return state.Antenna{
		Type:          shape.Type,
		GainDBiPeak:   shape.GainDBiPeak,
		BeamwidthDeg:  shape.BeamwidthDeg,
		FrontToBackDB: shape.FrontToBackDB,
		BearingDeg:    n.Antenna.BearingDeg,
		DowntiltDeg:   n.Antenna.DowntiltDeg,
		Polarisation:  string(n.Antenna.Polarisation),
		FeedlineDB:    n.Antenna.FeedlineDB,
	}
}

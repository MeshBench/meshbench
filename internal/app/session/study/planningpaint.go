package study

import (
	"image"
	"image/color"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/study/coverage"
)

// planningTitles say what each planning picture shows, since a picture of the
// same ground can be asked three questions.
var planningTitles = map[string]string{
	"gaps":        "Where nobody is reached",
	"redundancy":  "How many repeaters each place hears",
	"best":        "Which repeater serves each place",
	"best-server": "Which repeater serves each place",
}

var (
	unreached  = color.NRGBA{R: 0xe2, G: 0x3d, B: 0x4e, A: 130}
	hearsOne   = color.NRGBA{R: 0xff, G: 0x8a, B: 0x3d, A: 150}
	hearsTwo   = color.NRGBA{R: 0xa9, G: 0xd0, B: 0xf5, A: 130}
	hearsThree = color.NRGBA{R: 0x3f, G: 0x86, B: 0xd9, A: 150}
	// servers are told apart by colour and by the gap painted between them,
	// because a network has more repeaters than an eye has colours.
	servers = []color.NRGBA{
		{R: 0x4a, G: 0x9b, B: 0xff, A: 140}, {R: 0xff, G: 0xb1, B: 0x3d, A: 140},
		{R: 0x3f, G: 0xb6, B: 0x8b, A: 140}, {R: 0xe0, G: 0x6c, B: 0xb4, A: 140},
		{R: 0x9b, G: 0x7c, B: 0xff, A: 140}, {R: 0xd9, G: 0x6b, B: 0x43, A: 140},
		{R: 0x7f, G: 0xc8, B: 0xe8, A: 140}, {R: 0xc9, G: 0xc4, B: 0x5a, A: 140},
	}
)

// paintAnswer draws what a planning question found.
func paintAnswer(c *coverage.Combined, mode string, network int, names []string) *state.Coverage {
	img := image.NewRGBA(image.Rect(0, 0, c.Width, c.Height))
	noData := 0
	for i, cell := range c.Cells {
		if cell.NoData {
			noData++
			continue // transparent: ignorance is not a result
		}
		if col, ok := answerColour(c, mode, i); ok {
			img.Set(i%c.Width, i/c.Width, col)
		}
	}
	return &state.Coverage{Node: "the whole network", Title: planningTitles[mode], Image: img,
		South: c.South, North: c.North, West: c.West, East: c.East,
		NoDataCells: noData, Cells: len(c.Cells), Network: network, Key: answerKey(mode, names), Totals: totalsOf(c)}
}

// answerKey is what each colour means; names are the repeaters asked about, in
// the order the answer numbers them.
func answerKey(mode string, names []string) []state.CoverageKey {
	switch mode {
	case "gaps":
		return []state.CoverageKey{{Colour: unreached, Says: "Nobody is reached"}}
	case "redundancy":
		return []state.CoverageKey{{Colour: hearsOne, Says: "One repeater"},
			{Colour: hearsTwo, Says: "Two"}, {Colour: hearsThree, Says: "Three or more"}}
	}
	key := make([]state.CoverageKey, 0, len(names))
	for i, n := range names {
		key = append(key, state.CoverageKey{Colour: servers[i%len(servers)], Says: n})
	}
	return key
}

func answerColour(c *coverage.Combined, mode string, i int) (color.NRGBA, bool) {
	n := c.ServingCount[i]
	switch {
	case mode == "gaps":
		return unreached, n == 0
	case n == 0:
		return color.NRGBA{}, false
	case mode != "redundancy":
		return servers[c.BestNode[i]%len(servers)], !besideAnother(c, i)
	case n == 1:
		return hearsOne, true
	case n == 2:
		return hearsTwo, true
	}
	return hearsThree, true
}

// besideAnother is whether the cell to the right or below has another best
// repeater: the line between two areas is left unpainted.
func besideAnother(c *coverage.Combined, i int) bool {
	differs := func(j int) bool { return c.ServingCount[j] > 0 && c.BestNode[j] != c.BestNode[i] }
	return i%c.Width+1 < c.Width && differs(i+1) || i+c.Width < len(c.BestNode) && differs(i+c.Width)
}

func totalsOf(c *coverage.Combined) *state.CoverageTotals {
	gaps, known := c.GapCells()
	return &state.CoverageTotals{GapCells: gaps, KnownCells: known,
		Redundancy: c.Redundancy(), SinglePoint: c.SinglePointOfFailure()}
}

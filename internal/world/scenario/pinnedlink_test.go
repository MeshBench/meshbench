package scenario

import (
	"math"
	"strings"
	"testing"
)

func TestCheckPinnedLinks(t *testing.T) {
	nodes := []Node{{Name: "Pole"}, {Name: "West Lomond"}, {Name: "Lucklaw"}}
	for name, c := range map[string]struct {
		pins []PinnedLink
		want string
	}{
		"none":            {nil, ""},
		"good":            {[]PinnedLink{{A: "Pole", B: "West Lomond", LossDB: 142}}, ""},
		"unknown node":    {[]PinnedLink{{A: "Pole", B: "Largo", LossDB: 140}}, `"Largo"`},
		"to itself":       {[]PinnedLink{{A: "Pole", B: "Pole", LossDB: 140}}, "to itself"},
		"zero":            {[]PinnedLink{{A: "Pole", B: "Lucklaw", LossDB: 0}}, "not a path loss"},
		"negative":        {[]PinnedLink{{A: "Pole", B: "Lucklaw", LossDB: -3}}, "not a path loss"},
		"infinite":        {[]PinnedLink{{A: "Pole", B: "Lucklaw", LossDB: math.Inf(1)}}, "not a path loss"},
		"twice, reversed": {[]PinnedLink{{A: "Pole", B: "Lucklaw", LossDB: 150}, {A: "Lucklaw", B: "Pole", LossDB: 151}}, "pinned twice"},
	} {
		err := CheckPinnedLinks(nodes, c.pins)
		switch {
		case c.want == "" && err != nil:
			t.Errorf("%s: %v", name, err)
		case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
			t.Errorf("%s: got %v, want an error containing %s", name, err, c.want)
		}
	}
}

func TestPairKeyIgnoresOrder(t *testing.T) {
	if PairKey("b", "a") != PairKey("a", "b") {
		t.Fatal("the same pair keyed two ways")
	}
}

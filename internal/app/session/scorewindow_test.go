package session

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
)

func TestAStretchOfTheRunIsWhatHappenedInIt(t *testing.T) {
	var m scoreMarks
	at := func(ms uint32) []state.Score {
		// Hill is busy early and quiet late; Glen sends steadily.
		hill := min(ms, 60_000)
		return []state.Score{
			{Name: "Hill", Sent: int(hill / 1000), AirtimeMs: float64(hill) / 2, DutyCyclePct: float64(hill) / 2 / float64(max(ms, 1)) * 100},
			{Name: "Glen", Sent: int(ms / 1000), AirtimeMs: float64(ms) / 10, DutyCyclePct: 10},
		}
	}
	for ms := uint32(1000); ms <= 300_000; ms += 1000 {
		m.record(ms, at(ms))
	}
	whole, span := m.since(300_000, 0, at(300_000))
	if span != 300_000 || whole[0].Name != "Glen" && whole[0].Sent != 60 {
		t.Fatalf("the whole run: %+v over %d ms", whole, span)
	}
	late, span := m.since(300_000, 60_000, at(300_000))
	if span < 60_000 || span >= 60_000+scoreEveryMs {
		t.Fatalf("a minute was measured over %d ms", span)
	}
	if late[0].Name != "Glen" || late[0].DutyCyclePct < 9.99 || late[0].DutyCyclePct > 10.01 {
		t.Errorf("busiest lately is %+v, want Glen at 10%%", late[0])
	}
	if late[1].Sent != 0 || late[1].AirtimeMs != 0 {
		t.Errorf("Hill sent nothing lately, got %+v", late[1])
	}
	m.record(500, at(500))
	if len(m) != 1 {
		t.Errorf("%d marks kept from before the clock went back", len(m)-1)
	}
}

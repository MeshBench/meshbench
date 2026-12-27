package main

import (
	"context"
	"reflect"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/fixture"
)

// heardAt is a mesh that only notes when it was typed at.
type heardAt struct {
	now  uint32
	said map[string][]uint32
}

func (h *heardAt) NowMs() uint32 { return h.now }

func (h *heardAt) Run(_ context.Context, until uint32) error { h.now = until; return nil }

func (h *heardAt) say(node, _ string, now uint32) error {
	h.said[node] = append(h.said[node], now)
	return nil
}

// A message on a repeat went out once whenever nothing else was scheduled
// after it, so a network that passed in the window failed here.
func TestARepeatedSendKeepsRepeating(t *testing.T) {
	m := &heardAt{said: map[string][]uint32{}}
	err := runSends(context.Background(), m, []fixture.Send{
		{Node: "Ana", AtMs: 5000, EveryMs: 20000, Command: "public hello"},
		{Node: "Bo", AtMs: 7000, Command: "advert"},
	}, 60000, true)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]uint32{"Ana": {5000, 25000, 45000}, "Bo": {7000}}
	if !reflect.DeepEqual(m.said, want) {
		t.Errorf("sent at %v, want %v", m.said, want)
	}
}

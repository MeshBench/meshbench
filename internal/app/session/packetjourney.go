// Who relayed a message: the journey packet.open builds for its window, as an
// answer a script can read.
package session

import (
	"fmt"
	"sort"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

func registerPacketJourney(st *state.Store, s *Sim) {
	// On the store's goroutine, as packet.open is: the event log belongs to
	// the engine, which steps here.
	st.Handle("packet.journey", func(_ *state.World, p any) (any, error) {
		if s.eng == nil {
			return nil, ErrNoSimulation
		}
		id := uint64(0)
		if v, ok := namedNum(p, "id"); ok {
			id = uint64(v)
		}
		node := primaryString(p, "node")
		if id == 0 && node == "" {
			return nil, BadParams("packet.journey needs a packet id or the node that sent it")
		}
		if id == 0 {
			if id = s.lastSentBy(node); id == 0 {
				return nil, fmt.Errorf("%s has not sent anything that is still in the event log", node)
			}
		}
		pk := s.buildPacket(id)
		if pk == nil || len(pk.Journey) == 0 {
			return nil, fmt.Errorf("packet %d is no longer in the event log", id)
		}
		return journeyOf(pk), nil
	})
}

// lastSentBy is the newest transmission node put on the air of a message it
// started itself, so "what happened to the flood R3 just sent" does not land
// on a relay of somebody else's.
func (s *Sim) lastSentBy(node string) uint64 {
	first := map[uint64]string{}
	var last uint64
	for _, ev := range s.eng.Events() {
		if ev.Kind != "tx" {
			continue
		}
		if _, seen := first[ev.MessageID]; !seen || ev.MessageID == 0 {
			first[ev.MessageID] = ev.From
		}
		if ev.From == node && (ev.MessageID == 0 || first[ev.MessageID] == node) {
			last = ev.PacketID
		}
	}
	return last
}

// journeyOf is the answer: every transmission in time order, and the three
// lists the packet already carries.
func journeyOf(pk *state.Packet) map[string]any {
	hops := make([]map[string]any, 0, len(pk.Journey))
	for _, h := range pk.Journey {
		hops = append(hops, map[string]any{"by": h.By, "at_ms": h.AtMs, "hops": h.Hops, "packet": h.PacketID,
			"heard": nonNil(h.Heard), "missed": nonNil(h.MissedBy), "why": nonNil(h.MissWhy)})
	}
	return map[string]any{"id": pk.ID, "origin": pk.Journey[0].By, "kind": pk.PayloadType, "route": pk.RouteType,
		"transmissions": len(pk.Journey), "relayed_by": nonNil(pk.RelayedBy),
		"heard_not_relayed": nonNil(pk.HeardNotRelayed), "not_relayed_why": pk.NotRelayedWhy,
		"never_heard": nonNil(pk.NeverHeard), "not_reached": nonNil(pk.NotReached), "hops": hops}
}

// whoRelayed reads a journey three ways: who put a copy back on the air, in
// the order each first did, the origin left out; who heard a copy and sent
// none, which is where a region filter, a hop limit or a duplicate shows; and
// who missed every copy within its reach.
func whoRelayed(journey []state.PacketHop) (relayed, silent, unreached []string) {
	sent, heard, missed := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for i, h := range journey {
		if i > 0 && !sent[h.By] {
			relayed = append(relayed, h.By)
		}
		sent[h.By] = true
		for _, n := range h.Heard {
			heard[n] = true
		}
		for _, n := range h.MissedBy {
			missed[n] = true
		}
	}
	for _, n := range sortedKeys(heard) {
		if !sent[n] {
			silent = append(silent, n)
		}
	}
	for _, n := range sortedKeys(missed) {
		if !heard[n] && !sent[n] {
			unreached = append(unreached, n)
		}
	}
	return relayed, silent, unreached
}

// notReached names the nodes no copy got near. The engine logs a miss only for
// a receiver within reach, so these appear nowhere in the journey, and leaving
// them out reads as everybody having had a chance to hear it.
func notReached(journey []state.PacketHop, nodes []scenario.Node) []string {
	near := map[string]bool{}
	for _, h := range journey {
		near[h.By] = true
		for _, n := range append(append([]string{}, h.Heard...), h.MissedBy...) {
			near[n] = true
		}
	}
	var out []string
	for _, n := range nodes {
		if n.Kind != scenario.Emitter && !near[n.Name] {
			out = append(out, n.Name)
		}
	}
	sort.Strings(out)
	return out
}

func nonNil(xs []string) []string {
	if xs == nil {
		return []string{}
	}
	return xs
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

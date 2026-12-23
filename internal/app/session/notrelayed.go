// Why a node that heard a message sent no copy on.
//
// The firmware does not report it, so nothing here says what the firmware
// decided. It says what is known about the node and the message that rules a
// relay out - what kind of node it is, the route the message was sent on, the
// region it was sent to - and where none of that applies, that the firmware
// gave no reason.
package session

import (
	"fmt"
	"slices"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/mesh/packet"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// relayWaitMs is how long after hearing a message a node may still be waiting
// its turn to pass it on: a repeater draws a random delay of several times the
// message's own airtime, and waits again for a busy channel.
const relayWaitMs = 10_000

// routeDirect is the first of the two route types that follow a set path; the
// two below it flood.
const routeDirect = 2

const noReasonGiven = "its firmware does not say why"

// notRelayedWhy answers for every node that heard a message and stayed quiet.
func notRelayedWhy(pk *state.Packet, d packet.Dissection, nodes []scenario.Node, nowMs uint32) map[string]string {
	if len(pk.HeardNotRelayed) == 0 {
		return nil
	}
	last := map[string]uint32{}
	for _, h := range pk.Journey {
		for _, n := range h.Heard {
			last[n] = max(last[n], h.AtMs)
		}
	}
	out := map[string]string{}
	for _, name := range pk.HeardNotRelayed {
		i := slices.IndexFunc(nodes, func(n scenario.Node) bool { return n.Name == name })
		if i < 0 {
			continue
		}
		out[name] = ruledOut(nodes[i], d, pk.Scope)
		if out[name] == "" {
			out[name] = noReasonGiven
			if nowMs-last[name] < relayWaitMs {
				out[name] = "it heard it only just now, and may still"
			}
		}
	}
	return out
}

// ruledOut is the fact that keeps one node from relaying, or empty.
func ruledOut(n scenario.Node, d packet.Dissection, sc state.PacketScope) string {
	switch n.Kind {
	case scenario.Companion:
		return "a companion, and companions leave relaying to repeaters"
	case scenario.RoomServer:
		return "a room server, and room servers leave relaying to repeaters"
	case scenario.SDRObserver, scenario.Emitter:
		return "it only listens"
	}
	if d.RouteType >= routeDirect {
		return "it was sent along a set route, and only the nodes named in it relay"
	}
	// The wildcard is no exception: it lets a node pass on what was sent to no
	// region, and never what was sent to one it is not in.
	switch {
	case !sc.Scoped || sc.Note != "":
		return ""
	case sc.Name == "" && slices.ContainsFunc(n.Regions, func(r string) bool { return strings.HasPrefix(r, "$") }):
		// A private region's key is not made from its name, so this may be it.
		return ""
	case sc.Name == "":
		return "sent to a region that no node here has or sends to"
	}
	for _, r := range strings.Split(sc.Name, ", ") {
		if slices.ContainsFunc(n.Regions, func(has string) bool {
			return strings.TrimPrefix(has, "#") == strings.TrimPrefix(r, "#")
		}) {
			return ""
		}
	}
	if len(n.Regions) == 0 {
		return fmt.Sprintf("sent to region %s, and it is in no region", sc.Name)
	}
	return fmt.Sprintf("sent to region %s, and it is only in %s", sc.Name, strings.Join(n.Regions, ", "))
}

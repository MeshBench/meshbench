package session

import (
	"cmp"
	"context"
	"math"
	"slices"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/study/validate"
	"github.com/MeshBench/meshbench/internal/world/provider"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

const (
	// copiesAsked bounds what is fetched of a deployment: each packet brings
	// every observer's copies of it.
	copiesAsked  = 4000
	copiesWithin = 2 * time.Minute

	// enoughChances is how many transmissions a link needs behind it before
	// how many were heard says anything.
	enoughChances = 20
	// worksFrom and neverUpTo are the shares heard that count as a link that
	// works and one that does not. Between them it is marginal, and is counted
	// for neither.
	worksFrom = 0.5
	neverUpTo = 0.05

	linksListed = 12
)

// FetchListened is how much of what each node sent each observer heard. Nodes
// the network does not have are left out.
func FetchListened(ctx context.Context, url string, since time.Time, nodes []scenario.Node) ([]validate.Listened, error) {
	ctx, stop := context.WithTimeout(ctx, copiesWithin)
	defer stop()
	got, err := (&provider.CoreScope{BaseURL: url}).Copies(ctx, since, copiesAsked)
	if err != nil {
		return nil, err
	}
	named := nodeNamer(nodes)
	known := map[string]string{}
	name := func(key string) string {
		n, ok := known[key]
		if !ok {
			n = named(key)
			known[key] = n
		}
		return n
	}
	copies := make([]validate.Copy, 0, len(got))
	for _, c := range got {
		who := name(c.ObserverKey)
		if who == "" {
			who = name(c.Observer)
		}
		if who == "" {
			// Still proof that something was sent, so it keeps its own name.
			who = "\x00" + c.ObserverKey
		}
		relays := make([]string, len(c.Relays))
		for i, r := range c.Relays {
			if r != "" {
				if relays[i] = name(r); relays[i] == "" {
					relays[i] = "\x00" + r
				}
			}
		}
		copies = append(copies, validate.Copy{PacketID: c.PacketID, Observer: who, Relays: relays, At: c.At})
	}
	all := validate.Listening(copies)
	return slices.DeleteFunc(all, func(l validate.Listened) bool {
		return l.From[0] == 0 || l.To[0] == 0
	}), nil
}

// linkCheckOf compares which links really work with which the model says do.
// Nil before there is anything to compare.
func (s *Sim) linkCheckOf(links []state.Link, nodes []state.Node) *state.LinkCheck {
	if len(s.listened) == 0 || len(links) == 0 {
		return nil
	}
	index := map[string]int{}
	for i := range nodes {
		index[nodes[i].Name] = i
	}
	margins := marginsOf(links)
	out := &state.LinkCheck{}
	var works, never []float64
	for _, l := range s.listened {
		a, ok1 := index[l.From]
		b, ok2 := index[l.To]
		if !ok1 || !ok2 || l.Sent < enoughChances {
			continue
		}
		// A pair too weak to be listed is one the model says does not work.
		margin, listed := margins[[2]int{a, b}]
		if !listed {
			margin = math.Inf(-1)
		}
		said := margin >= 0
		row := state.CheckedLink{From: l.From, To: l.To, Sent: l.Sent, Heard: l.Heard, Listed: listed}
		if listed {
			row.MarginDB = margin
		}
		switch share := float64(l.Heard) / float64(l.Sent); {
		case share >= worksFrom:
			works = append(works, margin)
			out.Works++
			if said {
				out.Right++
			} else {
				out.Missed = append(out.Missed, row)
			}
		case share <= neverUpTo:
			never = append(never, margin)
			out.Never++
			if said {
				out.Invented = append(out.Invented, row)
			}
		default:
			out.Marginal++
		}
	}
	if out.Works+out.Never+out.Marginal == 0 {
		return nil
	}
	out.MissedCount, out.InventedCount = len(out.Missed), len(out.Invented)
	// The surest mistakes first: weakest of the missed, strongest of the invented.
	slices.SortFunc(out.Missed, func(x, y state.CheckedLink) int { return cmp.Compare(strength(x), strength(y)) })
	slices.SortFunc(out.Invented, func(x, y state.CheckedLink) int { return cmp.Compare(strength(y), strength(x)) })
	out.Missed = out.Missed[:min(len(out.Missed), linksListed)]
	out.Invented = out.Invented[:min(len(out.Invented), linksListed)]
	if d, ok := evenLoss(works, never); ok {
		out.EvenLossDB, out.HasEven = max(0, s.excessLossDB+d), true
	}
	return out
}

func strength(l state.CheckedLink) float64 {
	if !l.Listed {
		return math.Inf(-1)
	}
	return l.MarginDB
}

// evenLoss is the change in loss at which as many links are wrongly called
// working as wrongly called not, so the number of links comes out right.
func evenLoss(works, never []float64) (float64, bool) {
	const furthest = 40.0
	if len(works) < 10 || len(never) < 10 {
		return 0, false
	}
	at, best := 0.0, math.MaxInt
	for d := -furthest; d <= furthest; d += 0.5 {
		missed, invented := 0, 0
		for _, m := range works {
			if m < d {
				missed++
			}
		}
		for _, m := range never {
			if m >= d {
				invented++
			}
		}
		gap := missed - invented
		if gap < 0 {
			gap = -gap
		}
		if gap < best || gap == best && math.Abs(d) < math.Abs(at) {
			at, best = d, gap
		}
	}
	// At the end of the search nothing was balanced, only bounded.
	return at, math.Abs(at) < furthest
}

// marginsOf is the margin each way of every measured link.
func marginsOf(links []state.Link) map[[2]int]float64 {
	out := map[[2]int]float64{}
	for _, l := range links {
		if l.Known {
			out[[2]int{l.A, l.B}], out[[2]int{l.B, l.A}] = l.AtoB, l.BtoA
		}
	}
	return out
}

// link.chain: the line of sight along several nodes in order, each to the
// next, as one answer - so a path over three hills is read as a path.
package links

import (
	"context"
	"fmt"
	"math"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

// chainMax is as many nodes as one picture of a chain can carry.
const chainMax = 24

// chainAnswer is the last chain asked about. Hops stays nil until the worker
// has finished; failed says why it could not.
type chainAnswer struct {
	nodes  []string
	hops   []*pairResult
	failed string
}

func registerLinkChain(st *state.Store, s *session.Sim) {
	// Only ever touched on the store's goroutine.
	var last *chainAnswer
	st.Handle("link.chain", func(w *state.World, p any) (any, error) {
		m, _ := p.(map[string]any)
		names, err := session.NamesOf("link.chain", m["nodes"])
		if err != nil {
			return nil, err
		}
		if len(names) < 2 || len(names) > chainMax {
			return nil, session.BadParams("link.chain needs from 2 to %d nodes, in order; it was given %d", chainMax, len(names))
		}
		asks := make([]pairAsk, 0, len(names)-1)
		for i := 1; i < len(names); i++ {
			a, err := nodeEnd(s, names[i-1])
			if err != nil {
				return nil, session.NoSuchNode(names[i-1])
			}
			b, err := nodeEnd(s, names[i])
			if err != nil {
				return nil, session.NoSuchNode(names[i])
			}
			if a.label == b.label {
				return nil, session.BadParams("%s follows itself in the chain - a hop needs two places", a.label)
			}
			asks = append(asks, askPair(s, a, b))
		}
		ask := &chainAnswer{nodes: names}
		last = ask
		go func() {
			done := chainAnswer{nodes: names}
			for _, q := range asks {
				r, err := q.work()
				if err != nil {
					done = chainAnswer{nodes: names, failed: fmt.Sprintf("%s to %s: %v", q.a.label, q.b.label, err)}
					break
				}
				done.hops = append(done.hops, r)
			}
			_, _ = st.Do(context.Background(), "link.chain_set", &chainSet{asked: ask, done: done})
		}()
		return map[string]any{"nodes": names, "hops": len(asks),
			"note": "the hops land when the worker finishes; read them with link.chain_result"}, nil
	})

	st.HandleInternal("link.chain_set", func(_ *state.World, p any) (any, error) {
		r, ok := p.(*chainSet)
		if !ok {
			return nil, session.WrongCallback("link.chain_set")
		}
		// A chain asked about since has the place of this one.
		if last == r.asked {
			*last = r.done
		}
		return nil, nil
	})

	st.Handle("link.chain_result", func(*state.World, any) (any, error) {
		if last == nil {
			return nil, fmt.Errorf("no chain has been analysed yet: ask for one with link.chain, then read it here")
		}
		return last.describe(), nil
	})
}

type chainSet struct {
	asked *chainAnswer
	done  chainAnswer
}

// describe is the chain as a script or a drawing reads it: each hop as
// link.result answers one, how far along the chain it starts, and what stops
// the chain where something does.
func (c *chainAnswer) describe() map[string]any {
	out := map[string]any{"nodes": c.nodes, "busy": c.hops == nil && c.failed == "", "failed": c.failed}
	if c.hops == nil {
		return out
	}
	hops := make([]map[string]any, 0, len(c.hops))
	blocked, grazing, km := 0, 0, 0.0
	weakest, from, to := math.Inf(1), "", ""
	for _, h := range c.hops {
		p := h.profile
		hop := resultOf(p, h.budgets)
		hop["starts_km"] = km
		hops = append(hops, hop)
		km += p.DistanceKm
		if p.Worst.Blocked {
			blocked++
		}
		if p.Worst.Grazing {
			grazing++
		}
		if p.AtoB < weakest {
			weakest, from, to = p.AtoB, p.From, p.To
		}
		if p.BtoA < weakest {
			weakest, from, to = p.BtoA, p.To, p.From
		}
	}
	out["hops"], out["km"] = hops, km
	out["blocked"], out["grazing"] = blocked, grazing
	out["weakest"] = map[string]any{"from": from, "to": to, "margin_db": weakest}
	return out
}

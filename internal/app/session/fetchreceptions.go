package session

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/world/provider"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// FetchReceptions asks a CoreScope deployment what it heard since a time,
// with each copy's transmitter named as a node of this scenario. Validation
// and the live feed both ask it, so the two cannot disagree about what a
// deployment said.
//
// The receptions endpoint first, because where it exists it is exactly this
// question. Where it does not - a live CoreScope answers /api/receptions with
// its own HTML - the packets endpoint carries the same evidence: an observer,
// a hop count and the SNR it heard.
func FetchReceptions(ctx context.Context, url string, since time.Time, nodes []scenario.Node) ([]provider.Reception, error) {
	cs := &provider.CoreScope{BaseURL: url}
	recs, err := cs.Receptions(ctx, since)
	if err == nil && len(recs) > 0 {
		return recs, nil
	}
	pkts, perr := cs.Packets(ctx, 4000, nil)
	if perr != nil {
		if err == nil {
			err = perr
		}
		return nil, fmt.Errorf("neither endpoint answered: %w", err)
	}
	named := nodeNamer(nodes)
	var out []provider.Reception
	unresolved := 0
	for _, p := range pkts {
		if !p.HasSNR || p.At.Before(since) || p.Receiver == "" {
			continue
		}
		// The SNR belongs to whoever transmitted the copy that was heard -
		// the last relay on the path, or the origin itself when the path is
		// empty. Not the packet's origin: a message three relays deep says
		// nothing about the link between its origin and this observer, and
		// pairing those two was one half of how a calibration run matched
		// nothing.
		tx := named(p.Sender)
		if tx == "" {
			unresolved++
			continue
		}
		r := provider.Reception{
			At: p.At, Receiver: p.Receiver, Transmitter: tx,
			PacketID: p.PacketID,
			HopCount: len(p.PathHashes),
			HasSNR:   true, SNRdB: p.SNRdB,
		}
		if r.HopCount == 0 {
			r.Origin = tx
		}
		out = append(out, r)
	}
	if len(out) == 0 && unresolved > 0 {
		return nil, fmt.Errorf("%d observations carried SNR but none named a node in this "+
			"scenario: the keys they carry belong to a different network", unresolved)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%d packets carried no SNR from a named observer in that window", len(pkts))
	}
	return out, nil
}

// nodeNamer resolves a key, or the first bytes of one, to the scenario's
// node of that key.
//
// Names, not keys: CoreScope resolves paths to public keys, and an advert's
// sender is a key in its own payload. The scenario's nodes keep the real key
// they were imported with, so the map exists; it just was not being made -
// which is why 3,989 observations once matched nothing at all.
func nodeNamer(nodes []scenario.Node) func(string) string {
	byKey := map[string]string{}
	names := map[string]bool{}
	for _, n := range nodes {
		if k := strings.ToLower(n.PublicKey); k != "" {
			byKey[k] = n.Name
		}
		names[n.Name] = true
	}
	return func(key string) string {
		k := strings.ToLower(key)
		if name, ok := byKey[k]; ok {
			return name
		}
		// A prefix is enough: MeshCore paths carry the first bytes of a key,
		// and a source that resolves them may hand back either.
		for full, name := range byKey {
			if len(k) >= 8 && strings.HasPrefix(full, k) {
				return name
			}
		}
		// Some deployments resolve paths all the way to names.
		if names[key] {
			return key
		}
		return ""
	}
}

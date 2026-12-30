package provider

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/mesh/packet"
)

// CarriedFrame is a real packet at one of a network's repeaters.
type CarriedFrame struct {
	At time.Time
	// By is the public key of the repeater, in lower case.
	By string
	// Raw is the frame as By received it, or as By sent it when Sent is set.
	Raw  []byte
	Sent bool
}

// directHop is about how long a repeater holds a directed packet, with its
// time on the air.
const directHop = 1500 * time.Millisecond

type csTrafficRow struct {
	Hash         string `json:"hash"`
	RawHex       string `json:"raw_hex"`
	Observations []struct {
		Direction string          `json:"direction"`
		Time      any             `json:"timestamp"`
		Path      json.RawMessage `json:"path_json"`
		Resolved  []string        `json:"resolved_path"`
	} `json:"observations"`
}

// Traffic is what reached a network's repeaters between two instants, in time
// order. ours is their public keys in lower case. A flood is given to the
// first of them to carry it; a directed packet is one frame from each.
func (c *CoreScope) Traffic(ctx context.Context, since, until time.Time, ours map[string]bool, progress func(done, total int)) ([]CarriedFrame, error) {
	if c.BaseURL == "" {
		return nil, fmt.Errorf("provider: corescope needs a BaseURL")
	}
	q := url.Values{"order": {"asc"}, "expand": {"observations"}, "limit": {fmt.Sprint(csCopyPage)},
		"since": {since.UTC().Format(time.RFC3339)}, "until": {until.UTC().Format(time.RFC3339)}}
	var out []CarriedFrame
	for offset := 0; ; {
		q.Set("offset", fmt.Sprint(offset))
		var page struct {
			Packets []csTrafficRow `json:"packets"`
			Total   int            `json:"total"`
		}
		if err := fetchJSON(ctx, c.HTTP, c.BaseURL+"/api/packets?"+q.Encode(), c.headers(), &page); err != nil {
			return nil, err
		}
		for _, r := range page.Packets {
			for _, f := range carried(r, ours) {
				if !f.At.Before(since) && f.At.Before(until) {
					out = append(out, f)
				}
			}
		}
		offset += len(page.Packets)
		if progress != nil {
			progress(offset, max(page.Total, offset))
		}
		if len(page.Packets) < csCopyPage {
			break
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out, nil
}

// csCopyPage keeps a page small: each packet comes with every copy heard.
const csCopyPage = 250

// carried is what one packet asks of our repeaters.
func carried(r csTrafficRow, ours map[string]bool) []CarriedFrame {
	raw, err := hex.DecodeString(r.RawHex)
	if err != nil || len(raw) == 0 {
		return nil
	}
	d := packet.Dissect(raw)
	// A trace's path holds signal readings, not who carries it.
	const trace = 0x09
	if d.Truncated || d.PayloadType == trace || ownAdvert(d, ours) {
		return nil
	}
	flood := d.RouteType <= 1
	best, bestAt, bestHop := -1, time.Time{}, 0
	for i, o := range r.Observations {
		at, ok := parseTime(o.Time)
		if !ok || o.Direction == "tx" {
			continue
		}
		hop := 0
		if flood {
			if hop = firstOurs(o.Resolved, ours); hop < 0 {
				continue
			}
		} else {
			// The copy heard earliest on its way has the most of its path left.
			hop = -len(o.Resolved)
			if hop == 0 {
				continue
			}
		}
		if best < 0 || hop < bestHop || hop == bestHop && at.Before(bestAt) {
			best, bestAt, bestHop = i, at, hop
		}
	}
	if best < 0 {
		return nil
	}
	o := r.Observations[best]
	hops, ok := pathHops(o.Path)
	if !ok || len(hops) != len(o.Resolved) {
		return nil
	}
	bestAt = bestAt.Add(withinSecond(r.Hash))
	if flood {
		frame, err := packet.WithHops(raw, hops[:bestHop])
		if err != nil {
			return nil
		}
		return []CarriedFrame{{At: bestAt, By: strings.ToLower(o.Resolved[bestHop]), Raw: frame}}
	}
	var out []CarriedFrame
	for i, who := range o.Resolved {
		if !ours[strings.ToLower(who)] {
			continue
		}
		if frame, err := packet.WithHops(raw, hops[i+1:]); err == nil {
			out = append(out, CarriedFrame{At: bestAt.Add(time.Duration(i) * directHop), By: strings.ToLower(who), Raw: frame, Sent: true})
		}
	}
	return out
}

func firstOurs(relays []string, ours map[string]bool) int {
	for i, r := range relays {
		if ours[strings.ToLower(r)] {
			return i
		}
	}
	return -1
}

// ownAdvert is an advert from one of our own nodes, whose firmware sends its
// own here.
func ownAdvert(d packet.Dissection, ours map[string]bool) bool {
	const advert, key = 0x04, 32
	return d.PayloadType == advert && len(d.Payload) >= key && ours[hex.EncodeToString(d.Payload[:key])]
}

// withinSecond spreads packets over the second they are stamped with, the
// same way every time.
func withinSecond(hash string) time.Duration {
	h := fnv.New32a()
	_, _ = h.Write([]byte(hash))
	return time.Duration(h.Sum32()%1000) * time.Millisecond
}

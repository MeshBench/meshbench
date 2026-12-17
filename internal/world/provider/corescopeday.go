package provider

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/mesh/packet"
)

// Observer is one of a CoreScope deployment's listening stations.
type Observer struct {
	ID, Name string
	Packets  int
	LastSeen time.Time
}

// Observers lists the deployment's observers, busiest first.
func (c *CoreScope) Observers(ctx context.Context) ([]Observer, error) {
	if c.BaseURL == "" {
		return nil, fmt.Errorf("provider: corescope needs a BaseURL")
	}
	var payload struct {
		Observers []struct {
			ID          string `json:"id"`
			Name        string `json:"name"`
			PacketCount int    `json:"packet_count"`
			LastSeen    any    `json:"last_seen"`
		} `json:"observers"`
	}
	if err := fetchJSON(ctx, c.HTTP, c.BaseURL+"/api/observers", c.headers(), &payload); err != nil {
		return nil, err
	}
	out := make([]Observer, 0, len(payload.Observers))
	for _, o := range payload.Observers {
		if o.ID == "" {
			continue
		}
		seen, _ := parseTime(o.LastSeen)
		out = append(out, Observer{ID: o.ID, Name: o.Name, Packets: o.PacketCount, LastSeen: seen})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Packets > out[j].Packets })
	return out, nil
}

// HeardFrame is one frame as an observer heard it: when, and the bytes.
type HeardFrame struct {
	At  time.Time
	Raw []byte
}

// csHeardRow is a transmission with every observation of it. An observation
// carries its own time and path but not the bytes, so the frame each observer
// heard is the transmission's bytes with that observation's path.
type csHeardRow struct {
	RawHex       string `json:"raw_hex"`
	Observations []struct {
		ObserverID string          `json:"observer_id"`
		Direction  string          `json:"direction"`
		Time       any             `json:"timestamp"`
		Path       json.RawMessage `json:"path_json"`
	} `json:"observations"`
}

// HeardBy walks every frame one observer received between two instants, in
// the order heard: each copy it heard is its own frame, on the path it heard
// that copy by, because a repeater fed the day answers to the path. progress
// is told how many of the window's transmissions have been read, of how many.
func (c *CoreScope) HeardBy(ctx context.Context, observerID string, since, until time.Time, progress func(done, total int)) ([]HeardFrame, error) {
	if c.BaseURL == "" {
		return nil, fmt.Errorf("provider: corescope needs a BaseURL")
	}
	q := url.Values{
		"observer": {observerID}, "excludeTx": {"true"}, "order": {"asc"}, "expand": {"observations"},
		"since": {since.UTC().Format(time.RFC3339)}, "until": {until.UTC().Format(time.RFC3339)},
		"limit": {fmt.Sprint(csPacketPageLimit)},
	}
	var out []HeardFrame
	for offset := 0; ; {
		q.Set("offset", fmt.Sprint(offset))
		var page struct {
			Packets []csHeardRow `json:"packets"`
			Total   int          `json:"total"`
		}
		if err := fetchJSON(ctx, c.HTTP, c.BaseURL+"/api/packets?"+q.Encode(), c.headers(), &page); err != nil {
			return out, err
		}
		for _, r := range page.Packets {
			out = append(out, heardCopies(r, observerID, since, until)...)
		}
		offset += len(page.Packets)
		if progress != nil {
			progress(offset, max(page.Total, offset))
		}
		if len(page.Packets) < csPacketPageLimit {
			break
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out, nil
}

// heardCopies are the copies of one transmission the observer received inside
// the window. A copy whose path cannot be written back is left out rather than
// flown with another copy's path.
func heardCopies(r csHeardRow, observerID string, since, until time.Time) []HeardFrame {
	raw, err := hex.DecodeString(r.RawHex)
	if err != nil || len(raw) == 0 {
		return nil
	}
	var out []HeardFrame
	for _, o := range r.Observations {
		if !strings.EqualFold(o.ObserverID, observerID) || o.Direction == "tx" {
			continue
		}
		at, ok := parseTime(o.Time)
		if !ok || at.Before(since) || !at.Before(until) {
			continue
		}
		hops, ok := pathHops(o.Path)
		if !ok {
			continue
		}
		frame, err := packet.WithHops(raw, hops)
		if err != nil {
			continue
		}
		out = append(out, HeardFrame{At: at, Raw: frame})
	}
	return out
}

// pathHops reads an observation's path: a list of hex hashes, sent as a JSON
// array by some deployments and as a JSON-encoded string of one by others.
func pathHops(v json.RawMessage) ([][]byte, bool) {
	var list []string
	if len(v) == 0 || string(v) == "null" {
		return nil, true
	}
	if err := json.Unmarshal(v, &list); err != nil {
		var s string
		if json.Unmarshal(v, &s) != nil || json.Unmarshal([]byte(s), &list) != nil {
			return nil, false
		}
	}
	hops := make([][]byte, 0, len(list))
	for _, h := range list {
		b, err := hex.DecodeString(h)
		if err != nil {
			return nil, false
		}
		hops = append(hops, b)
	}
	return hops, true
}

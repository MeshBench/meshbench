package provider

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// beaconPage is how many nodes are asked for at once, the most a Beacon gives.
const beaconPage = 500

// ErrNoReceptions is a source that has nodes to give and no record of who
// heard what in a form that can be read here.
var ErrNoReceptions = errors.New("a Beacon gives its nodes, not what each of them heard: use a CoreScope site for that")

// Beacon reads a MeshCore Beacon instance.
//
// Beacon reports what its own receivers heard, so its node list is derived from
// traffic rather than surveyed: a node exists in Beacon because something heard
// it. That makes its positions weaker than CoreScope's.
type Beacon struct {
	BaseURL string
	Token   string
	HTTP    Doer

	// Progress, if set, is called with the count so far as each page lands.
	Progress func(fetched int)
}

func (b *Beacon) Name() string { return "beacon" }

func (b *Beacon) headers() map[string]string {
	if b.Token == "" {
		return nil
	}
	return map[string]string{"Authorization": "Bearer " + b.Token}
}

type beaconNode struct {
	Name      string   `json:"name"`
	Key       string   `json:"publicKey"`
	Latitude  *float64 `json:"lat"`
	Longitude *float64 `json:"lng"`
	Type      string   `json:"nodeTypeName"`
	Scope     string   `json:"defaultScope"`
	LastSeen  int64    `json:"lastSeen"`
}

type beaconNodes struct {
	Items   []beaconNode `json:"items"`
	HasMore bool         `json:"hasMore"`
	Next    string       `json:"nextPageCursor"`
}

// Nodes is every node the Beacon knows, a page at a time.
func (b *Beacon) Nodes(ctx context.Context) ([]NodeRecord, error) {
	if b.BaseURL == "" {
		return nil, fmt.Errorf("provider: beacon needs a BaseURL")
	}
	var out []NodeRecord
	cursor := ""
	for {
		at := fmt.Sprintf("%s/api/v1/nodes?limit=%d", b.BaseURL, beaconPage)
		if cursor != "" {
			at += "&pageCursor=" + url.QueryEscape(cursor)
		}
		var page beaconNodes
		if err := fetchJSON(ctx, b.HTTP, at, b.headers(), &page); err != nil {
			return nil, err
		}
		for _, n := range page.Items {
			out = append(out, b.record(n))
		}
		if b.Progress != nil {
			b.Progress(len(out))
		}
		// A cursor that does not move would ask for the same page for ever.
		if !page.HasMore || page.Next == "" || page.Next == cursor {
			return out, nil
		}
		cursor = page.Next
	}
}

func (b *Beacon) record(n beaconNode) NodeRecord {
	r := NodeRecord{
		Name: n.Name, PublicKey: n.Key, Kind: n.Type, Source: b.Name(),
		DefaultScope: strings.TrimPrefix(n.Scope, "#"),
	}
	if n.LastSeen > 0 {
		r.LastSeen = time.UnixMilli(n.LastSeen)
	}
	if n.Latitude != nil && n.Longitude != nil {
		r.HasPosition = true
		r.Lat, r.Lon = *n.Latitude, *n.Longitude
		// Beacon does not publish an accuracy, and its positions come from
		// advert payloads rather than a survey. Recording them as exact
		// would let them win the merge against CoreScope's surveyed ones,
		// which is precisely backwards.
		r.UncertaintyKm = defaultInferredUncertaintyKm
	}
	return r
}

// Receptions refuses: see ErrNoReceptions.
func (b *Beacon) Receptions(context.Context, time.Time) ([]Reception, error) {
	return nil, ErrNoReceptions
}

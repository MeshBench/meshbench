package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"
)

// Copy is one copy of a packet as one observer heard it: the relays it had
// crossed, in order, the last of them being who sent this copy. A relay the
// source could not name, or could only guess at, is an empty string.
type Copy struct {
	PacketID    string
	Observer    string
	ObserverKey string
	Relays      []string
	At          time.Time
}

type csCopyRow struct {
	Hash         string `json:"hash"`
	Observations []struct {
		Direction    string   `json:"direction"`
		ObserverID   string   `json:"observer_id"`
		ObserverName string   `json:"observer_name"`
		ResolvedPath []string `json:"resolved_path"`
		PathJSON     string   `json:"path_json"`
		Time         any      `json:"timestamp"`
	} `json:"observations"`
}

// certain blanks the relays whose path hash is a single byte: several nodes
// share each of those, so the name beside one is a guess.
func certain(relays []string, pathJSON string) []string {
	var hashes []string
	if json.Unmarshal([]byte(pathJSON), &hashes) != nil || len(hashes) != len(relays) {
		return relays
	}
	out := slices.Clone(relays)
	for i, h := range hashes {
		if len(h) < 4 {
			out[i] = ""
		}
	}
	return out
}

// csCopyPageLimit is smaller than a plain page, because each packet brings
// every observer's copies with it.
const csCopyPageLimit = 250

// Copies is every copy every observer reported of the newest packets, back to
// since or up to a number of packets. A CoreScope too old to list them answers
// with none.
func (c *CoreScope) Copies(ctx context.Context, since time.Time, packets int) ([]Copy, error) {
	if c.BaseURL == "" {
		return nil, fmt.Errorf("provider: corescope needs a BaseURL")
	}
	var out []Copy
	for offset := 0; offset < packets; offset += csCopyPageLimit {
		var page struct {
			Packets []csCopyRow `json:"packets"`
		}
		url := fmt.Sprintf("%s/api/packets?limit=%d&offset=%d&expand=observations",
			c.BaseURL, csCopyPageLimit, offset)
		if err := fetchJSON(ctx, c.HTTP, url, c.headers(), &page); err != nil {
			return nil, err
		}
		kept := 0
		for _, p := range page.Packets {
			for _, o := range p.Observations {
				at, ok := parseTime(o.Time)
				// An observer reports what it sends as well as what it hears.
				if !ok || at.Before(since) || o.Direction == "tx" {
					continue
				}
				kept++
				out = append(out, Copy{PacketID: p.Hash, Observer: o.ObserverName,
					ObserverKey: o.ObserverID, Relays: certain(o.ResolvedPath, o.PathJSON), At: at})
			}
		}
		if kept == 0 || len(page.Packets) < csCopyPageLimit {
			break
		}
	}
	return out, nil
}

package provider

import (
	"context"
	"strconv"
	"strings"
)

// csObserver is the part of GET /api/observers that says how loud it is there.
type csObserver struct {
	ID         string   `json:"id"`
	NoiseFloor *float64 `json:"noise_floor"`
	// Radio is frequency, bandwidth in kilohertz, spreading factor and coding
	// rate, with commas between them.
	Radio string `json:"radio"`
}

// addNoiseFloors fills in what a deployment's observers report of the noise
// where they stand. Not every deployment has any, so failing to read it is not
// failing to import.
func (c *CoreScope) addNoiseFloors(ctx context.Context, nodes []NodeRecord) {
	var payload struct {
		Observers []csObserver `json:"observers"`
	}
	if err := fetchJSON(ctx, c.HTTP, c.BaseURL+"/api/observers", c.headers(), &payload); err != nil {
		return
	}
	at := make(map[string]csObserver, len(payload.Observers))
	for _, o := range payload.Observers {
		// Zero is a radio that has not measured yet.
		if o.NoiseFloor != nil && *o.NoiseFloor < 0 {
			at[strings.ToLower(o.ID)] = o
		}
	}
	for i := range nodes {
		o, ok := at[strings.ToLower(nodes[i].PublicKey)]
		if !ok {
			continue
		}
		parts := strings.Split(o.Radio, ",")
		if len(parts) < 2 {
			continue
		}
		kHz, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		if err != nil || kHz <= 0 {
			continue
		}
		nodes[i].NoiseFloorDBm, nodes[i].NoiseBandwidthHz = *o.NoiseFloor, kHz*1000
	}
}

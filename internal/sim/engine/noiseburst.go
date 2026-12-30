package engine

import (
	"fmt"
	"math"

	"github.com/MeshBench/meshbench/internal/rf/channel"
	"github.com/MeshBench/meshbench/internal/rf/dsp"
)

// burstMs is how long an interference source that is on part of the time stays
// on for, about a telemetry packet. A project gives only its share of the time.
const burstMs = 100.0

// burstSource is one such source at one receiver.
type burstSource struct {
	node    int
	name    string
	dBm     float64
	everyMs float64 // one burst in each stretch this long
}

// noiseBurst is a source being on, in engine milliseconds.
type noiseBurst struct {
	span
	dBm  float64
	name string
}

// burstsAt is every burst a receiver gets between two instants. Each stretch
// has one, somewhere in it that the seed picks, the same for every receiver.
func (e *Engine) burstsAt(rx int, from, to uint32) []noiseBurst {
	var out []noiseBurst
	for _, b := range e.emittersAt(rx).bursts {
		pick := dsp.Philox{Seed: e.Config.Seed ^ uint64(b.node+1)*0x9E3779B97F4A7C15}
		for k := uint64(float64(from) / b.everyMs); float64(k)*b.everyMs < float64(to); k++ {
			on := (float64(k)+pick.UniformAt(k))*b.everyMs - burstMs*pick.UniformAt(k)
			s := span{max(from, uint32(on)), min(to, uint32(on+burstMs))}
			if s.to > s.from {
				out = append(out, noiseBurst{s, b.dBm, b.name})
			}
		}
	}
	return out
}

// burstHits is where bursts leave a frame too little over the noise to read.
func (e *Engine) burstHits(rx int, t transmission, rxDBm, noiseDBm, required float64) (hits []span, by string) {
	for _, b := range e.burstsAt(rx, t.startMs, t.endMs) {
		if rxDBm-addDBm(noiseDBm, e.applyImplementationLoss(b.dBm)) < required {
			hits, by = append(hits, b.span), b.name
		}
	}
	return hits, by
}

// burstSamples is each burst in a receiver's window as noise samples.
func (e *Engine) burstSamples(rx int, t transmission, on phy, gainDB float64) []channel.Transmission {
	var out []channel.Transmission
	perMs := on.bandwidthHz / 1000
	for i, b := range e.burstsAt(rx, t.startMs, t.endMs) {
		noise := make([]complex128, int(float64(b.to-b.from)*perMs))
		dsp.Philox{Seed: e.Config.Seed}.AddAWGN(noise, 1,
			t.packetID*0x9E3779B97F4A7C15+uint64(rx)<<32+uint64(i+1)<<48)
		out = append(out, channel.Transmission{Node: b.name, Samples: noise,
			GainDB:      e.applyImplementationLoss(b.dBm) + gainDB,
			StartSample: int(float64(b.from-t.startMs) * perMs)})
	}
	return out
}

// damageDetail says what destroyed a frame's symbols, and how it is counted.
func damageDetail(damaged, headerDamaged float64, cr int, burst string) (string, Class) {
	by, class := "a collision it could not capture over", ClassCollision
	if burst != "" {
		by, class = "interference from "+burst, ClassInterference
	}
	if !headerSurvives(headerDamaged) {
		return fmt.Sprintf("locked on, then %.0f of its 8 header symbols were destroyed by %s; "+
			"beyond what the header's CR 4/8 can repair", headerDamaged, by), class
	}
	return fmt.Sprintf("decoded its header, then %.0f symbol(s) were destroyed by %s; "+
		"beyond what CR 4/%d can repair", math.Ceil(damaged), by, cr+4), class
}

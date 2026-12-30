package engine

import (
	"math"
	"sync"

	"github.com/MeshBench/meshbench/internal/rf/dsp"
)

// lostLocks is the receivers that never locked a transmission, because another
// had their demodulator. A nil one records nothing.
type lostLocks struct {
	mu sync.Mutex
	at map[int]bool
}

func (l *lostLocks) add(rx int) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.at == nil {
		l.at = map[int]bool{}
	}
	l.at[rx] = true
}

func (l *lostLocks) has(rx int) bool {
	if l == nil {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.at[rx]
}

// listenedTo is the part of a transmission a receiver was in receive for, or
// false if it was sending until too little of the preamble was left to lock.
// Sending part-way through drops the packet, and the demodulator with it.
func listenedTo(rx int, t transmission, concurrent []transmission, p phy) (start, end uint32, ok bool) {
	symbolMs := 1000 * math.Pow(2, float64(p.sf)) / p.bandwidthHz
	lockBy := t.startMs + uint32(float64(p.preambleSymbols()-dsp.PreambleDetectSymbols-1)*symbolMs)
	start, end = t.startMs, t.endMs
	for _, own := range concurrent {
		if own.from != rx || own.endMs <= t.startMs || own.startMs >= t.endMs {
			continue
		}
		if own.startMs <= lockBy {
			start = max(start, own.endMs)
		} else {
			end = min(end, own.startMs)
		}
	}
	return start, end, start <= lockBy && start < end
}

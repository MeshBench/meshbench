// Package capture records what happened on the air. It observes; it never
// alters what it records.
package capture

import "slices"

// Outcome is what became of one transmission at one receiver.
//
// Five values, because a packet-level simulator collapses all of them into "did
// not arrive" and they have completely different fixes. The distinction between
// DroppedByFirmware and NotDemodulated in particular is the difference between
// "working as designed" and "your link is broken".
type Outcome string

const (
	// OutOfRange — nothing measurable arrived. Terrain or distance.
	OutOfRange Outcome = "out-of-range"
	// NotDemodulated — arrived, too weak to recover. Raise power, lower SF,
	// better antenna.
	NotDemodulated Outcome = "not-demodulated"
	// CRCFailed — demodulated but corrupt. Marginal: interference or collision.
	CRCFailed Outcome = "crc-failed"
	// DroppedByFirmware — received correctly and deliberately discarded, e.g.
	// a dedup hit. Working as designed, not a fault.
	DroppedByFirmware Outcome = "dropped-by-firmware"
	// Relayed — received and retransmitted.
	Relayed Outcome = "relayed"
	// Accepted — received and kept, but not relayed onward.
	Accepted Outcome = "accepted"
)

// Reception is one row of the ledger: what one receiver made of one packet.
//
// Rows are produced at the RF layer, so they exist for every node regardless of
// firmware build — including nodes whose firmware never knew a frame arrived.
// That is a stronger answer than the node itself could give.
type Reception struct {
	PacketID uint64
	FromNode string
	ToNode   string
	Offered  bool // did any measurable energy arrive
	RSSIdBm  float64
	SNRdB    float64
	Demod    bool // did the demodulator recover symbols
	CRCOK    bool
	Outcome  Outcome
	// FirmwareSaw is false when the frame never reached the firmware — the gap
	// between what the radio heard and what the stack acted on, which is where
	// most confusing mesh behaviour lives.
	FirmwareSaw bool
}

// Ledger accumulates receptions and answers questions about them.
//
// A run adds a row for every receiver in reach of every transmission and keeps
// them all, some hundreds of thousands an hour on a busy mesh, so a row is held
// in a third of a Reception's size: names and outcomes as numbers, flags as
// bits, in blocks that are never copied to make room for more.
type Ledger struct {
	blocks   [][]row
	names    []string
	number   map[string]uint32
	outcomes []Outcome
}

type row struct {
	packet    uint64
	rssi, snr float64
	from, to  uint32
	outcome   uint8
	flags     uint8
}

const blockRows = 4096

const (
	offered uint8 = 1 << iota
	demod
	crcOK
	firmwareSaw
)

// Record adds one reception.
func (l *Ledger) Record(r Reception) {
	n := len(l.blocks)
	if n == 0 || len(l.blocks[n-1]) == blockRows {
		l.blocks = append(l.blocks, make([]row, 0, blockRows))
		n++
	}
	l.blocks[n-1] = append(l.blocks[n-1], row{
		packet: r.PacketID, rssi: r.RSSIdBm, snr: r.SNRdB,
		from: l.numberOf(r.FromNode), to: l.numberOf(r.ToNode), outcome: l.outcomeOf(r.Outcome),
		flags: bit(r.Offered, offered) | bit(r.Demod, demod) | bit(r.CRCOK, crcOK) | bit(r.FirmwareSaw, firmwareSaw),
	})
}

func bit(on bool, b uint8) uint8 {
	if on {
		return b
	}
	return 0
}

func (l *Ledger) numberOf(name string) uint32 {
	if n, ok := l.number[name]; ok {
		return n
	}
	if l.number == nil {
		l.number = map[string]uint32{}
	}
	n := uint32(len(l.names))
	l.number[name], l.names = n, append(l.names, name)
	return n
}

func (l *Ledger) outcomeOf(o Outcome) uint8 {
	for i, have := range l.outcomes {
		if have == o {
			return uint8(i)
		}
	}
	l.outcomes = append(l.outcomes, o)
	return uint8(len(l.outcomes) - 1)
}

func (l *Ledger) reception(r row) Reception {
	return Reception{
		PacketID: r.packet, FromNode: l.names[r.from], ToNode: l.names[r.to],
		Offered: r.flags&offered != 0, RSSIdBm: r.rssi, SNRdB: r.snr,
		Demod: r.flags&demod != 0, CRCOK: r.flags&crcOK != 0,
		Outcome: l.outcomes[r.outcome], FirmwareSaw: r.flags&firmwareSaw != 0,
	}
}

// ForPacket returns every receiver's view of one transmission — the query that
// answers "who heard this, and why not".
func (l *Ledger) ForPacket(id uint64) []Reception {
	var out []Reception
	for _, b := range l.blocks {
		for _, r := range b {
			if r.packet == id {
				out = append(out, l.reception(r))
			}
		}
	}
	return out
}

// DropBefore forgets receptions of packets older than id, a whole block at a
// time.
func (l *Ledger) DropBefore(id uint64) {
	gone := 0
	for ; gone < len(l.blocks)-1; gone++ {
		if slices.ContainsFunc(l.blocks[gone], func(r row) bool { return r.packet >= id }) {
			break
		}
	}
	if gone > 0 {
		// A copy, so the blocks let go are freed and a reader's are not moved.
		l.blocks = slices.Clone(l.blocks[gone:])
	}
}

// Summary counts outcomes for one packet.
type Summary struct {
	Offered, Demodulated, Accepted, Relayed, Total int
}

// Summarise counts what became of one packet across all receivers.
func (l *Ledger) Summarise(id uint64) Summary {
	var s Summary
	for _, r := range l.ForPacket(id) {
		s.Total++
		if r.Offered {
			s.Offered++
		}
		if r.Demod {
			s.Demodulated++
		}
		switch r.Outcome {
		case Relayed:
			s.Relayed++
			s.Accepted++
		case Accepted, DroppedByFirmware:
			s.Accepted++
		}
	}
	return s
}

// Rows returns every recorded reception, in the order they were recorded.
func (l *Ledger) Rows() []Reception {
	var out []Reception
	for _, b := range l.blocks {
		for _, r := range b {
			out = append(out, l.reception(r))
		}
	}
	return out
}

// Classify derives the outcome from the physical facts plus what the firmware
// did. Kept in one place so the five states cannot drift apart across callers.
//
// The order matters: a frame that never demodulated cannot have failed CRC, and
// a frame the firmware dropped must have passed CRC first.
func Classify(offered, demod, crcOK, firmwareSaw, relayed bool) Outcome {
	switch {
	case !offered:
		return OutOfRange
	case !demod:
		return NotDemodulated
	case !crcOK:
		return CRCFailed
	case !firmwareSaw:
		// Demodulated and CRC-clean, but the stack never got it — a bug in our
		// plumbing rather than a radio outcome. Surfaced, never hidden.
		return CRCFailed
	case relayed:
		return Relayed
	default:
		return DroppedByFirmware
	}
}

package firmware

import "encoding/binary"

const (
	// capNetwork says a stats record ends with the network tail. It is found
	// from the end because what comes before it differs by emulator.
	capNetwork = 0x20
	// networkTailLen is the sync word and a byte of flags.
	networkTailLen  = 3
	networkInvertIQ = 0x01
	// networkFraming says the next three bits are filled in.
	networkFraming     = 0x02
	networkImplicit    = 0x04
	networkNoCRC       = 0x08
	networkLowDataRate = 0x10
)

// Framing is how a radio is set to lay out its frames.
type Framing struct {
	// Reported is false from a node that does not say, and the rest is then
	// nothing to go by.
	Reported    bool
	Implicit    bool // no header
	NoCRC       bool // no payload CRC
	LowDataRate bool // low data rate optimisation is on
}

// decodeNetwork reads the network tail of a stats record: the sync word as the
// chip's registers hold it, whether IQ is inverted, and the framing. The word is
// zero where the node does not say.
func decodeNetwork(buf []byte) (syncWord uint16, invertIQ bool, f Framing) {
	if len(buf) < 48+networkTailLen || buf[47]&capNetwork == 0 {
		return 0, false, f
	}
	b := buf[len(buf)-networkTailLen:]
	if b[2]&networkFraming != 0 {
		f = Framing{Reported: true, Implicit: b[2]&networkImplicit != 0,
			NoCRC: b[2]&networkNoCRC != 0, LowDataRate: b[2]&networkLowDataRate != 0}
	}
	return binary.BigEndian.Uint16(b), b[2]&networkInvertIQ != 0, f
}

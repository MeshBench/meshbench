package firmware

import "encoding/binary"

const (
	// capNetwork says a stats record ends with the network tail. It is found
	// from the end because what comes before it differs by emulator.
	capNetwork = 0x20
	// networkTailLen is the sync word and a byte of flags.
	networkTailLen  = 3
	networkInvertIQ = 0x01
)

// decodeNetwork reads the network tail of a stats record: the sync word as the
// chip's registers hold it, and whether IQ is inverted. The word is zero where
// the node does not say.
func decodeNetwork(buf []byte) (syncWord uint16, invertIQ bool) {
	if len(buf) < 48+networkTailLen || buf[47]&capNetwork == 0 {
		return 0, false
	}
	b := buf[len(buf)-networkTailLen:]
	return binary.BigEndian.Uint16(b), b[2]&networkInvertIQ != 0
}

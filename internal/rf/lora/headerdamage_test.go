package lora

import "testing"

// The header's own checksum decides whether it is read, as on the chip. Two
// lost parity symbols leave its codewords suspect and every nibble right.
func TestAHeaderIsJudgedByItsChecksum(t *testing.T) {
	p := Params{SF: 8, CR: 4, CRC: true}
	shifts, err := Encode(p, []byte("sixteen bytes ok"))
	if err != nil {
		t.Fatal(err)
	}
	shifts[4] ^= 0xFF
	shifts[5] ^= 0xFF
	if _, _, st := Decode(p, shifts); !st.HeaderOK || !st.CRCOK {
		t.Errorf("header read %v, CRC passed %v", st.HeaderOK, st.CRCOK)
	}
}

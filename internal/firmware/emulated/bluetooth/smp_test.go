package bluetooth

import (
	"bytes"
	"testing"
)

func key16(t *testing.T, s string) [16]byte {
	var k [16]byte
	copy(k[:], le(t, s))
	return k
}

// The c1 example in the Core specification, Vol 3, Part H, 2.2.3.
func TestConfirmMatchesTheSpecificationSample(t *testing.T) {
	var ia, ra [6]byte
	copy(ia[:], le(t, "A1A2A3A4A5A6"))
	copy(ra[:], le(t, "B1B2B3B4B5B6"))
	got := c1([16]byte{}, key16(t, "5783D52156AD6F0E6388274EC6702EE0"),
		le(t, "07071000000101"), le(t, "05000800000302"), 1, 0, ia, ra)
	if want := le(t, "1E1E3FEF878988EAD2A74DC5BEF13B86"); !bytes.Equal(got[:], want) {
		t.Errorf("c1 = %x, want %x", got, want)
	}
}

// The s1 example in the same section.
func TestShortTermKeyMatchesTheSpecificationSample(t *testing.T) {
	got := s1([16]byte{}, key16(t, "000F0E0D0C0B0A091122334455667788"), key16(t, "010203040506070899AABBCCDDEEFF00"))
	if want := le(t, "9A1FE1F0E8B0F49B5B4216AE796DA062"); !bytes.Equal(got[:], want) {
		t.Errorf("s1 = %x, want %x", got, want)
	}
}

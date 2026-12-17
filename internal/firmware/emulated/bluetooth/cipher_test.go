package bluetooth

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// le reads a number written most significant first, as the specification's
// sample data is, into the least-significant-first bytes the air carries.
func le(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(b)/2; i++ {
		b[i], b[len(b)-1-i] = b[len(b)-1-i], b[i]
	}
	return b
}

// The encryption sample data in the Core specification, Vol 6, Part C, 1.
func sample(t *testing.T) ([16]byte, *linkCipher) {
	var ltk [16]byte
	copy(ltk[:], le(t, "4C68384139F574D836BCF34E9DFB01BF"))
	skd := append(le(t, "ACBDCEDFE0F10213"), le(t, "0213243546576879")...)
	iv := append(le(t, "BADCAB24"), le(t, "DEAFBABE")...)
	sk := sessionKey(ltk, skd)
	return sk, newLinkCipher(sk, iv)
}

func TestSessionKeyMatchesTheSpecificationSample(t *testing.T) {
	sk, _ := sample(t)
	if want := le(t, "99AD1B5226A37E3E058E3B8E27C2C666"); !bytes.Equal(sk[:], want) {
		t.Errorf("SK = %x, want %x", sk, want)
	}
}

func TestStartEncRspSealsAsInTheSpecificationSample(t *testing.T) {
	_, c := sample(t)
	got := c.seal([]byte{0x0F, 0x01, 0x06})
	want, _ := hex.DecodeString("0F059FCDA7F448")
	if !bytes.Equal(got, want) {
		t.Errorf("sealed = %x, want %x", got, want)
	}
}

func TestOpenReversesSealAndRefusesATamperedPacket(t *testing.T) {
	_, tx := sample(t)
	sealed := tx.seal([]byte{0x02, 0x05, 1, 2, 3, 4, 5})
	// The board's side of the same link: the same key and IV, the other
	// direction bit. Flip the sealer's role to stand in for it.
	_, rx := sample(t)
	nonce := rx.nonce(0, true)
	plain := ccm(rx.block, nonce, sealed[0]&0xE3, sealed[2:], false)
	if !bytes.Equal(plain, []byte{1, 2, 3, 4, 5}) {
		t.Fatalf("opened %x", plain)
	}
	sealed[3] ^= 1
	if ccm(rx.block, nonce, sealed[0]&0xE3, sealed[2:], false) != nil {
		t.Error("a tampered packet opened")
	}
}

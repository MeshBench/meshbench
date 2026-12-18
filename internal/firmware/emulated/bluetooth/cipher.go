package bluetooth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/subtle"
	"encoding/binary"
	"errors"
)

// errMIC is a packet whose MIC does not check, which on a real link ends it.
var errMIC = errors.New("bluetooth: a packet from the board failed its MIC")

// e is the specification's security function (Core Vol 3, Part H, 2.2.1):
// AES-128 with the key and block most significant octet first. Everything
// Bluetooth carries is least significant first, so both are reversed going
// in and the result coming out.
func e(key, plain [16]byte) [16]byte {
	k, p := reverse16(key), reverse16(plain)
	block, err := aes.NewCipher(k[:])
	if err != nil {
		panic(err) // a 16-byte key cannot be refused
	}
	var out [16]byte
	block.Encrypt(out[:], p[:])
	return reverse16(out)
}

func reverse16(b [16]byte) [16]byte {
	for i := 0; i < 8; i++ {
		b[i], b[15-i] = b[15-i], b[i]
	}
	return b
}

// sessionKey is SK = e(LTK, SKD), where SKD is SKDm with SKDs above it
// (Vol 6, Part B, 5.1.3.1). skd is least significant first.
func sessionKey(ltk [16]byte, skd []byte) [16]byte {
	var d [16]byte
	copy(d[:], skd)
	return e(ltk, d)
}

// linkCipher is AES-CCM on one connection (Vol 6, Part E): a 4-octet MIC, a
// nonce of the packet counter, the direction and the IV, and the header
// with SN, NESN and MD masked out as the only additional data.
type linkCipher struct {
	block     cipher.Block
	iv        [8]byte
	sent, got uint64
}

func newLinkCipher(sk [16]byte, iv []byte) *linkCipher {
	k := reverse16(sk)
	block, err := aes.NewCipher(k[:])
	if err != nil {
		panic(err)
	}
	c := &linkCipher{block: block}
	copy(c.iv[:], iv)
	return c
}

// seal encrypts a data PDU the central sends.
func (c *linkCipher) seal(pdu []byte) []byte {
	out := ccm(c.block, c.nonce(c.sent, true), pdu[0]&0xE3, pdu[2:2+int(pdu[1])], true)
	c.sent++
	return append([]byte{pdu[0], byte(len(out))}, out...)
}

// open decrypts and checks a data PDU from the board.
func (c *linkCipher) open(header byte, payload []byte) ([]byte, error) {
	if len(payload) < 4 {
		return nil, errMIC
	}
	plain := ccm(c.block, c.nonce(c.got, false), header&0xE3, payload, false)
	if plain == nil {
		return nil, errMIC
	}
	c.got++
	return plain, nil
}

func (c *linkCipher) nonce(counter uint64, central bool) [13]byte {
	var n [13]byte
	var ctr [8]byte
	binary.LittleEndian.PutUint64(ctr[:], counter&(1<<39-1))
	copy(n[:5], ctr[:5])
	if central {
		n[4] |= 0x80
	}
	copy(n[5:], c.iv[:])
	return n
}

// ccm is RFC 3610 with M = 4 and L = 2. Sealing returns the ciphertext and
// MIC; opening takes them and returns the plaintext, or nil if the MIC is
// wrong.
func ccm(block cipher.Block, nonce [13]byte, aad byte, in []byte, seal bool) []byte {
	msg := in
	var mic []byte
	if !seal {
		msg, mic = in[:len(in)-4], in[len(in)-4:]
	}
	counter := func(i uint16) [16]byte {
		var a [16]byte
		a[0] = 0x01
		copy(a[1:14], nonce[:])
		binary.BigEndian.PutUint16(a[14:], i)
		var s [16]byte
		block.Encrypt(s[:], a[:])
		return s
	}
	out := make([]byte, len(msg))
	for i := 0; i < len(msg); i += 16 {
		s := counter(uint16(i/16 + 1))
		for j := i; j < len(msg) && j < i+16; j++ {
			out[j] = msg[j] ^ s[j-i]
		}
	}
	plain := msg
	if !seal {
		plain = out
	}
	tag := cbcMAC(block, nonce, aad, plain)
	s0 := counter(0)
	for i := 0; i < 4; i++ {
		tag[i] ^= s0[i]
	}
	if seal {
		return append(out[:len(out):len(out)], tag[:4]...)
	}
	if subtle.ConstantTimeCompare(tag[:4], mic) != 1 {
		return nil
	}
	return out
}

func cbcMAC(block cipher.Block, nonce [13]byte, aad byte, plain []byte) [16]byte {
	var x [16]byte
	x[0] = 0x49 // Adata, M = 4, L = 2
	copy(x[1:14], nonce[:])
	binary.BigEndian.PutUint16(x[14:], uint16(len(plain)))
	block.Encrypt(x[:], x[:])
	a := [16]byte{0x00, 0x01, aad}
	for i := range x {
		x[i] ^= a[i]
	}
	block.Encrypt(x[:], x[:])
	for i := 0; i < len(plain); i += 16 {
		for j := i; j < len(plain) && j < i+16; j++ {
			x[j-i] ^= plain[j]
		}
		block.Encrypt(x[:], x[:])
	}
	return x
}

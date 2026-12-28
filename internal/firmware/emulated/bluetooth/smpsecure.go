package bluetooth

import (
	"crypto/aes"
	"crypto/ecdh"
	"crypto/rand"
	"errors"
)

// ErrSecureOnly is a board that refused the older pairing as soon as it was
// asked for it, as one that pairs only by LE Secure Connections does. It usually drops the link as it says so, and wants a new one to be
// asked properly on: Central.SecureConnections, after dialling again.
var ErrSecureOnly = errors.New("bluetooth: the board pairs only with LE Secure Connections")

const (
	smpPublicKey  = 0x0C
	smpDHKeyCheck = 0x0D
	authBond      = 0x01
	authMITM      = 0x04
	authSecure    = 0x08
	passkeyBits   = 20
	authReqAt     = 3 // where the AuthReq octet is in a pairing response
)

// PairSecure pairs by LE Secure Connections with passkey entry (Core Vol 3,
// Part H, 2.3.5.6.3): an elliptic curve key agreement, then the board's PIN
// proved a bit at a time, so neither side learns it from a wrong guess. It
// returns the long-term key that encrypts the link.
func (s *smp) PairSecure(ask Passkey) ([16]byte, error) {
	var none [16]byte
	// Bonding, as a phone asks: Zephyr's host refuses a pairing that is not
	// to be remembered, and no key is asked for beyond the one this makes.
	req := []byte{smpPairingReq, 0x02, 0x00, authBond | authMITM | authSecure, 16, 0x00, 0x00}
	pres, err := s.begin(req)
	if err != nil {
		return none, err
	}
	if pres[authReqAt]&authSecure == 0 {
		return none, errors.New("bluetooth: the board does not do LE Secure Connections")
	}
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return none, err
	}
	ours := key.PublicKey().Bytes()[1:]
	s.say(append(append([]byte{smpPublicKey}, reversed(ours[:32])...), reversed(ours[32:])...))
	theirMsg, err := s.expect(smpPublicKey)
	if err != nil {
		return none, err
	}
	if len(theirMsg) < 65 {
		return none, errors.New("bluetooth: the board's public key is cut short")
	}
	theirs := append(reversed(theirMsg[1:33]), reversed(theirMsg[33:65])...)
	peer, err := ecdh.P256().NewPublicKey(append([]byte{4}, theirs...))
	if err != nil {
		return none, errors.New("bluetooth: the board's public key is not on the curve")
	}
	shared, err := key.ECDH(peer)
	if err != nil {
		return none, err
	}
	passkey, err := s.ask(ask)
	if err != nil {
		return none, err
	}
	na, nb, err := s.provePasskey(passkey, ours[:32], theirs[:32])
	if err != nil {
		return none, err
	}
	return s.checkKey(shared, na, nb, passkey, req, pres)
}

// provePasskey is the twenty rounds, one a bit: each side commits to a random
// number and that bit, then shows the number. It returns the last pair.
// Everything here is most significant octet first, as the functions are
// written; only what goes on the air is turned round.
func (s *smp) provePasskey(passkey uint32, ourX, theirX []byte) (na, nb []byte, err error) {
	for i := range passkeyBits {
		bit := 0x80 | byte(passkey>>i&1)
		na = randomBytes(16)
		s.say(append([]byte{smpPairingConfirm}, reversed(f4(ourX, theirX, na, bit))...))
		confirm, err := s.expect(smpPairingConfirm)
		if err != nil {
			return nil, nil, err
		}
		s.say(append([]byte{smpPairingRandom}, reversed(na)...))
		random, err := s.expect(smpPairingRandom)
		if err != nil {
			return nil, nil, err
		}
		nb = reversed(random[1:17])
		if string(f4(theirX, ourX, nb, bit)) != string(reversed(confirm[1:17])) {
			s.say([]byte{smpPairingFailed, 0x04})
			return nil, nil, pairingRefused(0x04)
		}
	}
	return na, nb, nil
}

// checkKey makes the keys and has each side prove it made the same ones.
func (s *smp) checkKey(shared, na, nb []byte, passkey uint32, req, pres []byte) ([16]byte, error) {
	var ltk [16]byte
	a := append([]byte{1}, reversed(centralAddress[:])...)
	b := append([]byte{boolByte(s.adv.Random)}, reversed(s.adv.Address[:])...)
	r := make([]byte, 16)
	r[13], r[14], r[15] = byte(passkey>>16), byte(passkey>>8), byte(passkey)
	// AuthReq, OOB and IO capability, as each side declared them.
	caps := func(p []byte) []byte { return []byte{p[3], p[2], p[1]} }
	mac, long := f5(shared, na, nb, a, b)
	s.say(append([]byte{smpDHKeyCheck}, reversed(f6(mac, na, nb, r, caps(req), a, b))...))
	check, err := s.expect(smpDHKeyCheck)
	if err != nil {
		return ltk, err
	}
	if string(reversed(check[1:17])) != string(f6(mac, nb, na, r, caps(pres), b, a)) {
		return ltk, errors.New("bluetooth: the board's check of the key does not match")
	}
	copy(ltk[:], reversed(long))
	return ltk, nil
}

// cmac is AES-CMAC (RFC 4493), which the functions below are all made of.
func cmac(key []byte, msg ...[]byte) []byte {
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err) // every key here is sixteen bytes
	}
	double := func(b []byte) []byte {
		out := make([]byte, 16)
		for i := range out {
			out[i] = b[i] << 1
			if i < 15 {
				out[i] |= b[i+1] >> 7
			}
		}
		if b[0]&0x80 != 0 {
			out[15] ^= 0x87
		}
		return out
	}
	var m []byte
	for _, p := range msg {
		m = append(m, p...)
	}
	l := make([]byte, 16)
	block.Encrypt(l, l)
	last := double(l)
	if len(m) == 0 || len(m)%16 != 0 {
		last = double(last)
		m = append(m, 0x80)
		for len(m)%16 != 0 {
			m = append(m, 0)
		}
	}
	x := make([]byte, 16)
	for i := 0; i < len(m); i += 16 {
		for k := range x {
			x[k] ^= m[i+k]
			if i+16 == len(m) {
				x[k] ^= last[k]
			}
		}
		block.Encrypt(x, x)
	}
	return x
}

// f4, f5 and f6 are LE Secure Connections' confirm value, key generation and
// check value functions (Core Vol 3, Part H, 2.2.6 to 2.2.8), most
// significant octet first as the specification writes them.
func f4(u, v, x []byte, z byte) []byte { return cmac(x, u, v, []byte{z}) }

func f5(w, n1, n2, a1, a2 []byte) (mac, ltk []byte) {
	salt := []byte{0x6C, 0x88, 0x83, 0x91, 0xAA, 0xF5, 0xA5, 0x38, 0x60, 0x37, 0x0B, 0xDB, 0x5A, 0x60, 0x83, 0xBE}
	t := cmac(salt, w)
	key := func(counter byte) []byte {
		return cmac(t, []byte{counter}, []byte("btle"), n1, n2, a1, a2, []byte{1, 0})
	}
	return key(0), key(1)
}

func f6(w, n1, n2, r, caps, a1, a2 []byte) []byte { return cmac(w, n1, n2, r, caps, a1, a2) }

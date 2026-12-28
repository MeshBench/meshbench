package bluetooth

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"testing"
	"time"
)

func be(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// The sample data in the Core specification, Vol 3, Part H, appendix D.
func TestSecureConnectionsMatchesTheSpecificationSamples(t *testing.T) {
	n1, n2 := be(t, "d5cb8454d177733effffb2ec712baeab"), be(t, "a6e8e7cc25a75f6e216583f7ff3dc4cf")
	a1, a2 := be(t, "0056123737bfce"), be(t, "00a713702dcfc1")
	if got := f4(be(t, "20b003d2f297be2c5e2c83a7e9f9a5b9eff49111acf4fddbcc0301480e359de6"),
		be(t, "55188b3d32f6bb9a900afcfbeed4e72a59cb9ac2f19d7cfb6b4fdd49f47fc5fd"), n1, 0); !bytes.Equal(got, be(t, "f2c916f107a9bd1cf1eda1bea974872d")) {
		t.Errorf("f4 = %x", got)
	}
	mac, ltk := f5(be(t, "ec0234a357c8ad05341010a60a397d9b99796b13b4f866f1868d34f373bfa698"), n1, n2, a1, a2)
	if !bytes.Equal(ltk, be(t, "6986791169d7cd23980522b594750a38")) || !bytes.Equal(mac, be(t, "2965f176a1084a02fd3f6a20ce636e20")) {
		t.Errorf("f5 = %x, %x", mac, ltk)
	}
	if got := f6(mac, n1, n2, be(t, "12a3343bb453bb5408da42d20c2d0fc8"), be(t, "010102"), a1, a2); !bytes.Equal(got, be(t, "e3c473989cd0e8c5d26c0b09da958f61")) {
		t.Errorf("f6 = %x", got)
	}
}

// boardLink is a board's side of pairing, answering what is queued to it.
type boardLink struct {
	Carrier
	onData func(byte, []byte)
	answer func([]byte) []byte
	got    []byte
	done   chan struct{}
}

func (l *boardLink) Done() <-chan struct{}           { return l.done }
func (l *boardLink) Err() error                      { return ErrLinkLost }
func (l *boardLink) setOnData(fn func(byte, []byte)) { l.onData = fn }
func (l *boardLink) say(p []byte)                    { l.onData(2, append([]byte{byte(len(p)), 0, cidSMP, 0}, p...)) }
func (l *boardLink) Queue(llid byte, p []byte) {
	if llid == 2 {
		l.got = nil
	}
	l.got = append(l.got, p...)
	if len(l.got) == 4+int(l.got[0]) {
		if a := l.answer(l.got[4:]); a != nil {
			l.say(a)
		}
	}
}

// A board that was not listening when it was first asked, and then asks for
// security itself, is asked again: mesh-rs's does both on every connection.
func TestABoardThatWasNotListeningIsAskedAgain(t *testing.T) {
	was := askAgainAfter
	askAgainAfter = 20 * time.Millisecond
	defer func() { askAgainAfter = was }()
	l, asked, ltk := &boardLink{done: make(chan struct{})}, 0, []byte(nil)
	answer := securePeripheral(t, 123456, &ltk)
	l.answer = func(p []byte) []byte {
		if asked++; asked == 1 {
			return []byte{smpSecurityReq, authBond | authMITM | authSecure}
		}
		return answer(p)
	}
	key, err := newSMP(newChannels(l), Advert{Address: [6]byte{1, 2, 3, 4, 5, 6}}, true).PairSecure(KnownPasskey(123456))
	if err != nil || !bytes.Equal(key[:], reversed(ltk)) {
		t.Errorf("got %x, %v; the board has %x", key, err, ltk)
	}
}

// A board that wants LE Secure Connections says so by refusing, and is gone
// by the time anybody reads why: ZephCore's companions do exactly that, and
// it was reported as the board dropping the connection.
func TestABoardThatPairsOnlySecurelyIsToldApart(t *testing.T) {
	l := &boardLink{done: make(chan struct{})}
	for i := range 20 {
		l.answer = func([]byte) []byte {
			close(l.done)
			if i%2 == 0 {
				return nil // gone before its reason went out
			}
			return []byte{smpPairingFailed, 0x03 + byte(i%4/3)*5}
		}
		l.done = make(chan struct{})
		if _, err := newSMP(newChannels(l), Advert{}, true).Pair(KnownPasskey(123456)); !errors.Is(err, ErrSecureOnly) {
			t.Fatalf("refused with %v", err)
		}
	}
}

// Both ends of the pairing reach one key with the right PIN, and the wrong
// one is called that.
func TestSecurePairingAgreesOnAKey(t *testing.T) {
	const pin = 482910
	for _, typed := range []uint32{pin, 123456} {
		var ltk []byte
		l := &boardLink{done: make(chan struct{})}
		l.answer = securePeripheral(t, pin, &ltk)
		got, err := newSMP(newChannels(l), Advert{Address: [6]byte{1, 2, 3, 4, 5, 6}}, true).PairSecure(KnownPasskey(typed))
		if typed != pin {
			if err == nil || err.Error() != pairingRefused(0x04).Error() {
				t.Errorf("a wrong PIN: %v", err)
			}
			continue
		}
		if err != nil || !bytes.Equal(got[:], reversed(ltk)) {
			t.Errorf("key %x and %x, %v", got, ltk, err)
		}
	}
}

// A board asks for security as it is connected to, which can land between our
// request and its answer. It was taken for the answer, one time in a few.
func TestABoardAskingForSecurityIsNotItsAnswer(t *testing.T) {
	l := &boardLink{done: make(chan struct{})}
	s := newSMP(newChannels(l), Advert{}, true)
	l.answer = func([]byte) []byte { return []byte{smpSecurityReq, 0x0D} }
	s.say(bondingRequest)
	l.answer = func([]byte) []byte { return []byte{smpPairingRsp, 0, 0, 0x0D, 16, 0, 1} }
	s.say(bondingRequest)
	if _, err := s.expect(smpPairingRsp); err != nil {
		t.Error(err)
	}
}

func securePeripheral(t *testing.T, pin uint32, ltk *[]byte) func([]byte) []byte {
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ours := key.PublicKey().Bytes()[1:]
	pres := []byte{smpPairingRsp, 0x00, 0x00, 0x0D, 16, 0, 1}
	var req, theirX, shared, na, nb []byte
	var later []byte
	round := 0
	bit := func() byte { return 0x80 | byte(pin>>round&1) }
	return func(p []byte) []byte {
		switch p[0] {
		case smpPairingReq:
			req = append([]byte(nil), p...)
			return pres
		case smpPublicKey:
			x, y := reversed(p[1:33]), reversed(p[33:65])
			pub, err := ecdh.P256().NewPublicKey(append(append([]byte{4}, x...), y...))
			if err != nil {
				t.Fatal(err)
			}
			shared, _ = key.ECDH(pub)
			theirX = x
			return append(append([]byte{smpPublicKey}, reversed(ours[:32])...), reversed(ours[32:])...)
		case smpPairingConfirm:
			later, nb = reversed(p[1:17]), randomBytes(16)
			return append([]byte{smpPairingConfirm}, reversed(f4(ours[:32], theirX, nb, bit()))...)
		case smpPairingRandom:
			na = reversed(p[1:17])
			if !bytes.Equal(later, f4(theirX, ours[:32], na, bit())) {
				return []byte{smpPairingFailed, 0x04}
			}
			round++
			return append([]byte{smpPairingRandom}, reversed(nb)...)
		case smpDHKeyCheck:
			a, b := append([]byte{1}, reversed(centralAddress[:])...), []byte{0, 6, 5, 4, 3, 2, 1}
			r := make([]byte, 16)
			r[13], r[14], r[15] = byte(pin>>16&0xff), byte(pin>>8&0xff), byte(pin&0xff)
			mac, long := f5(shared, na, nb, a, b)
			if !bytes.Equal(reversed(p[1:17]), f6(mac, na, nb, r, []byte{req[3], req[2], req[1]}, a, b)) {
				return []byte{smpPairingFailed, 0x0B}
			}
			*ltk = long
			return append([]byte{smpDHKeyCheck}, reversed(f6(mac, nb, na, r, []byte{pres[3], pres[2], pres[1]}, b, a))...)
		}
		return nil
	}
}

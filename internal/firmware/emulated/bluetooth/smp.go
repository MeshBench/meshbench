package bluetooth

import (
	"crypto/rand"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/MeshBench/meshbench/internal/diag"
)

// SMP opcodes (Core Vol 3, Part H, 3.3).
const (
	smpPairingReq     = 0x01
	smpPairingRsp     = 0x02
	smpPairingConfirm = 0x03
	smpPairingRandom  = 0x04
	smpPairingFailed  = 0x05
	smpMasterIdent    = 0x07
	smpSecurityReq    = 0x0B
)

// pairingTimeout is SMP's 30 s, doubled for an emulated board's pace.
const pairingTimeout = 60 * time.Second

// askAgainAfter is how long a board that asked for security itself has to
// answer the request it was sent at the same moment.
var askAgainAfter = 3 * time.Second

var errStoppedPairing = errors.New("bluetooth: the board stopped answering pairing")

// pairingRequest asks for LE legacy pairing with passkey entry: the central
// is a keyboard, MeshCore's board displays its PIN, MITM protection is
// required, and nothing is bonded or distributed - the short-term key this
// produces encrypts this connection and is forgotten with it.
var pairingRequest = []byte{smpPairingReq, 0x02, 0x00, 0x04, 16, 0x00, 0x00}

// bondingRequest is the same, bonding, with the board to hand over its key
// once the link is encrypted, as a phone's is. Bluedroid counts a link as
// protected against a man in the middle only once its pairing has left a key
// behind, and MeshCore's serial service on an ESP32 refuses anything less.
var bondingRequest = []byte{smpPairingReq, 0x02, 0x00, 0x05, 16, 0x00, 0x01}

// smp runs one pairing on the link's SMP channel.
type smp struct {
	ch   *channels
	in   chan []byte
	adv  Advert
	bond bool
	// securityAsked is closed once the board has asked for security itself.
	securityAsked chan struct{}
	askedOnce     sync.Once
}

func newSMP(ch *channels, adv Advert, bond bool) *smp {
	s := &smp{ch: ch, in: make(chan []byte, 4), adv: adv, bond: bond, securityAsked: make(chan struct{})}
	ch.handle(cidSMP, func(p []byte) {
		diag.Printf("bluetooth", "pairing: the board says % x", p)
		if len(p) == 0 || p[0] == smpSecurityReq {
			// A board may ask for security as the pairing that gives it starts,
			// and a central that is pairing passes over it (Vol 3, Part H, 2.4.6).
			s.askedOnce.Do(func() { close(s.securityAsked) })
			return
		}
		select {
		case s.in <- append([]byte(nil), p...):
		default:
		}
	})
	return s
}

// Pair pairs with the passkey the board shows - MeshCore's PIN - and returns
// the short-term key that encrypts the link.
func (s *smp) Pair(ask Passkey) ([16]byte, error) {
	var stk [16]byte
	req := pairingRequest
	if s.bond {
		req = bondingRequest
	}
	pres, err := s.begin(req)
	if errors.Is(err, ErrLinkLost) || errors.Is(err, errUnspecified) {
		// Zephyr's host gives no reason where it wants the pairing kept, and
		// can hang up on its own refusal before it is sent. Either way the
		// answer to being asked was no.
		err = ErrSecureOnly
	}
	if err != nil {
		return stk, err
	}
	passkey, err := s.ask(ask)
	if err != nil {
		return stk, err
	}
	var tk, mrand [16]byte
	tk[0], tk[1], tk[2] = byte(passkey), byte(passkey>>8), byte(passkey>>16)
	if _, err := rand.Read(mrand[:]); err != nil {
		return stk, err
	}
	confirm := func(r [16]byte) [16]byte {
		return c1(tk, r, req, pres, 1, boolByte(s.adv.Random), centralAddress, s.adv.Address)
	}
	mconfirm := confirm(mrand)
	s.say(append([]byte{smpPairingConfirm}, mconfirm[:]...))
	sconfirm, err := s.expect(smpPairingConfirm)
	if err != nil {
		return stk, err
	}
	s.say(append([]byte{smpPairingRandom}, mrand[:]...))
	srandMsg, err := s.expect(smpPairingRandom)
	if err != nil {
		return stk, err
	}
	var srand [16]byte
	copy(srand[:], srandMsg[1:])
	if got := confirm(srand); string(got[:]) != string(sconfirm[1:17]) {
		s.say([]byte{smpPairingFailed, 0x04})
		return stk, errors.New("bluetooth: the board's confirm value does not match - wrong PIN")
	}
	return s1(tk, srand, mrand), nil
}

// begin asks the board to pair and returns its answer. A board that asks for
// security itself, and does not answer what it was sent as it did, was not
// listening yet: it is asked again, as a central that is asked for security
// starts pairing (Vol 3, Part H, 2.4.6). mesh-rs's host is one.
func (s *smp) begin(req []byte) ([]byte, error) {
	s.say(req)
	select {
	case <-s.securityAsked:
	case p := <-s.in:
		return s.check(smpPairingRsp, p)
	case <-s.ch.link.Done():
		return s.expect(smpPairingRsp)
	case <-time.After(pairingTimeout):
		return nil, errStoppedPairing
	}
	select {
	case p := <-s.in:
		return s.check(smpPairingRsp, p)
	case <-s.ch.link.Done():
	case <-time.After(askAgainAfter):
		s.say(req)
	}
	return s.expect(smpPairingRsp)
}

// keys waits for the board to finish handing over its key: its Master
// Identification is the last of what a bonding asked of it.
func (s *smp) keys() error {
	if !s.bond {
		return nil
	}
	for {
		select {
		case p := <-s.in:
			if p[0] == smpMasterIdent {
				return nil
			}
		case <-s.ch.link.Done():
			return ErrLinkLost
		case <-time.After(pairingTimeout):
			return errors.New("bluetooth: the board never handed over its key")
		}
	}
}

func (s *smp) say(p []byte) {
	diag.Printf("bluetooth", "pairing: we say % x", p)
	s.ch.send(cidSMP, p)
}

func (s *smp) expect(op byte) ([]byte, error) {
	select {
	case p := <-s.in:
		return s.check(op, p)
	case <-s.ch.link.Done():
		// A board that refuses says why and hangs up at once, and what it
		// said is the answer.
		select {
		case p := <-s.in:
			return s.check(op, p)
		default:
			return nil, ErrLinkLost
		}
	case <-time.After(pairingTimeout):
		return nil, errStoppedPairing
	}
}

func (s *smp) check(op byte, p []byte) ([]byte, error) {
	if p[0] == smpPairingFailed && len(p) > 1 {
		return nil, pairingRefused(p[1])
	}
	if p[0] != op || (op != smpPairingRsp && len(p) < 17) || len(p) < 7 {
		return nil, fmt.Errorf("bluetooth: expected SMP 0x%02X, got 0x%02X", op, p[0])
	}
	return p, nil
}

// c1 is legacy pairing's confirm value function (Vol 3, Part H, 2.2.3).
// Every argument is least significant octet first, as on air.
func c1(k, r [16]byte, preq, pres []byte, iat, rat byte, ia, ra [6]byte) [16]byte {
	var p1, p2 [16]byte
	p1[0], p1[1] = iat, rat
	copy(p1[2:9], preq[:7])
	copy(p1[9:16], pres[:7])
	copy(p2[0:6], ra[:])
	copy(p2[6:12], ia[:])
	x := xor16(r, p1)
	x = e(k, x)
	return e(k, xor16(x, p2))
}

// s1 is legacy pairing's key generation function: the STK from the two
// randoms' low halves, r1's above r2's.
func s1(k, r1, r2 [16]byte) [16]byte {
	var r [16]byte
	copy(r[0:8], r2[0:8])
	copy(r[8:16], r1[0:8])
	return e(k, r)
}

func xor16(a, b [16]byte) [16]byte {
	for i := range a {
		a[i] ^= b[i]
	}
	return a
}

func boolByte(b bool) byte {
	if b {
		return 1
	}
	return 0
}

var errUnspecified = errors.New("bluetooth: the board refused pairing and gave no reason")

// pairingRefused says why a board refused pairing, in the words of the
// reasons a person can act on (Core Vol 3, Part H, 3.5.5).
func pairingRefused(reason byte) error {
	switch reason {
	case 0x03:
		return ErrSecureOnly
	case 0x08:
		return errUnspecified
	case 0x04:
		return errors.New("bluetooth: wrong PIN - it does not match the one on the board's screen")
	case 0x09:
		return errors.New("bluetooth: the board refused pairing because it was asked too often - wait a moment and connect again")
	}
	return fmt.Errorf("bluetooth: the board refused pairing (reason 0x%02X)", reason)
}

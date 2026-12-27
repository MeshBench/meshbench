package bluetooth

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

// A board that draws its PIN as it pairs is asked for one only once it has
// agreed to pair, and one that gives up waiting is not waited for.
func TestThePINIsAskedForOnceTheBoardShowsIt(t *testing.T) {
	const pin = 482910
	var ltk []byte
	agreed := false
	board := securePeripheral(t, pin, &ltk)
	l := &boardLink{done: make(chan struct{})}
	l.answer = func(p []byte) []byte {
		agreed = agreed || p[0] == smpPublicKey
		return board(p)
	}
	key, err := newSMP(newChannels(l), Advert{Address: [6]byte{1, 2, 3, 4, 5, 6}}, true).PairSecure(
		func(context.Context) (uint32, error) {
			if !agreed {
				t.Error("asked before the board had a PIN to show")
			}
			return pin, nil
		})
	if err != nil || !bytes.Equal(key[:], reversed(ltk)) {
		t.Errorf("key %x and %x, %v", key, ltk, err)
	}
}

func TestABoardThatGivesUpOnItsPINEndsTheWait(t *testing.T) {
	for _, gone := range []func(*boardLink){
		func(l *boardLink) { close(l.done) },
		func(l *boardLink) { l.say([]byte{smpPairingFailed, 0x08}) },
	} {
		var ltk []byte
		l := &boardLink{done: make(chan struct{})}
		l.answer = securePeripheral(t, 1, &ltk)
		_, err := newSMP(newChannels(l), Advert{}, true).PairSecure(func(ctx context.Context) (uint32, error) {
			gone(l)
			<-ctx.Done()
			return 0, ctx.Err()
		})
		if !errors.Is(err, errPINTooLate) {
			t.Errorf("waited on, and got %v", err)
		}
	}
}

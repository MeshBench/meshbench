package bluetooth

import (
	"context"
	"errors"
)

// Passkey gives the PIN a board shows, once the board has agreed to pair and
// so is showing one: a board may draw a new PIN for every pairing, and no one
// can know it any sooner. The context ends when the board stops waiting.
type Passkey func(ctx context.Context) (uint32, error)

// KnownPasskey is a PIN known before the pairing starts.
func KnownPasskey(pin uint32) Passkey {
	return func(context.Context) (uint32, error) { return pin, nil }
}

var errPINTooLate = errors.New("bluetooth: the board stopped waiting for its PIN - connect again")

// ask gets the PIN, and stops asking when the board gives up on it.
func (s *smp) ask(passkey Passkey) (uint32, error) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	type answer struct {
		pin uint32
		err error
	}
	answered := make(chan answer, 1)
	go func() {
		pin, err := passkey(ctx)
		answered <- answer{pin, err}
	}()
	for {
		select {
		case a := <-answered:
			return a.pin, a.err
		case p := <-s.in:
			if p[0] == smpPairingFailed {
				return 0, errPINTooLate
			}
		case <-s.ch.link.Done():
			return 0, errPINTooLate
		}
	}
}

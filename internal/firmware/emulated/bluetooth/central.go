package bluetooth

import (
	"errors"
	"time"
)

// Central is one connection from the workbench to a board, with the
// protocols above the link set up on it.
type Central struct {
	Link *Link
	ATT  *ATT
	adv  Advert
	smp  *smp
}

// Dial waits for the board's radio, then for a connectable advertisement,
// and connects to it.
func Dial(air *Air, wait time.Duration) (*Central, error) {
	adv, err := waitForAdvert(air, wait)
	if err != nil {
		return nil, err
	}
	link, err := Connect(air, adv)
	if err != nil {
		return nil, err
	}
	ch := newChannels(link)
	return &Central{Link: link, ATT: newATT(ch), adv: adv, smp: newSMP(ch, adv)}, nil
}

// Advert is the advertisement the central connected to.
func (c *Central) Advert() Advert { return c.adv }

// Secure pairs with the board's PIN and encrypts the link, which MeshCore's
// serial service and Nordic's DFU service both require before they answer.
func (c *Central) Secure(pin uint32) error {
	stk, err := c.smp.Pair(pin)
	if err != nil {
		return err
	}
	return c.Link.Encrypt(stk)
}

func waitForAdvert(air *Air, wait time.Duration) (Advert, error) {
	air.Flush()
	found := make(chan Advert, 1)
	failed := make(chan error, 1)
	go func() {
		for {
			f, err := air.Next()
			if err != nil {
				failed <- err
				return
			}
			if adv, ok := ParseAdvert(f); ok {
				found <- adv
				return
			}
		}
	}()
	select {
	case adv := <-found:
		return adv, nil
	case err := <-failed:
		return Advert{}, err
	case <-time.After(wait):
		return Advert{}, errors.New("bluetooth: the board is not advertising")
	}
}

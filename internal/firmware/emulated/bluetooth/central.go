package bluetooth

import (
	"context"
	"errors"

	"github.com/MeshBench/meshbench/internal/diag"
)

// Radio is a board's Bluetooth as the workbench reaches it: an nRF52's radio
// on the air (Air), or an ESP32's controller played at HCI (Controller).
type Radio interface {
	// Dial waits for a connectable advertisement, for as long as ctx lasts,
	// and connects to it.
	Dial(ctx context.Context) (*Central, error)
	// OffersSerial is whether the board has advertised the serial service a
	// companion is carried over, whatever its build is called.
	OffersSerial() bool
}

// Carrier is the link under L2CAP: the link layer the workbench runs as a
// central over an nRF52's radio, or the HCI connection an ESP32's host sees.
type Carrier interface {
	// Queue sends one data PDU: LLID 2 starts an L2CAP frame, 1 continues it.
	Queue(llid byte, payload []byte)
	// Encrypt encrypts the link with a key the pairing produced.
	Encrypt(key [16]byte) error
	// Done is closed when the link ends; Err says why.
	Done() <-chan struct{}
	Err() error
	// Close ends the link from the workbench's side.
	Close()
	setOnData(fn func(llid byte, payload []byte))
}

// Central is one connection from the workbench to a board, with the
// protocols above the link set up on it.
type Central struct {
	Link Carrier
	ATT  *ATT
	adv  Advert
	smp  *smp
}

func newCentral(link Carrier, adv Advert, bond bool) *Central {
	ch := newChannels(link)
	return &Central{Link: link, ATT: newATT(ch), adv: adv, smp: newSMP(ch, adv, bond)}
}

// Dial waits for the board's radio, then for a connectable advertisement,
// and connects to it.
func (a *Air) Dial(ctx context.Context) (*Central, error) {
	adv, err := waitForAdvert(ctx, a)
	if err != nil {
		return nil, err
	}
	diag.Printf("bluetooth", "dial: advert from % X (random %v): % X", adv.Address, adv.Random, adv.Data)
	link, err := Connect(a, adv)
	if err != nil {
		return nil, err
	}
	return newCentral(link, adv, false), nil
}

// Advert is the advertisement the central connected to.
func (c *Central) Advert() Advert { return c.adv }

// Secure pairs with the board's PIN and encrypts the link, which MeshCore's
// serial service and Nordic's DFU service both require before they answer.
func (c *Central) Secure(pin Passkey) error {
	stk, err := c.smp.Pair(pin)
	if err != nil {
		return err
	}
	if err := c.Link.Encrypt(stk); err != nil {
		return err
	}
	return c.smp.keys()
}

// SecureConnections pairs with the PIN by LE Secure Connections, for a board
// that answered Secure with ErrSecureOnly. The key it makes is the bond, so
// there is none for the board to hand over after.
func (c *Central) SecureConnections(pin Passkey) error {
	ltk, err := c.smp.PairSecure(pin)
	if err != nil {
		return err
	}
	return c.Link.Encrypt(ltk)
}

func waitForAdvert(ctx context.Context, air *Air) (Advert, error) {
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
	case <-ctx.Done():
		return Advert{}, errors.New("bluetooth: the board is not advertising")
	}
}

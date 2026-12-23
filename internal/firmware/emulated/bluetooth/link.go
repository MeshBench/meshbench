package bluetooth

import (
	"encoding/binary"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/MeshBench/meshbench/internal/diag"
)

// AdvertisingAccess is the access address every advertising PDU is sent on.
const AdvertisingAccess = 0x8E89BED6

// The connection this central asks for. The access address and CRC seed are
// fixed rather than drawn: one board's air carries one connection, nothing
// else shares it, and a fixed one makes a capture read the same twice. The
// address follows the Core specification's rules (Vol 6, Part B, 2.1.2).
const (
	connectionAccess = 0x71764129
	intervalUnits    = 24  // 30 ms, in 1.25 ms units
	timeoutUnits     = 500 // 5 s, in 10 ms units
	hopIncrement     = 7
)

// centralAddress is the central's own random static address.
var centralAddress = [6]byte{0x11, 0x22, 0x33, 0x44, 0x55, 0xC6}

// ErrLinkLost is what a link ends with when the board stops answering it -
// it advertised again, under any address, or sent LL_TERMINATE_IND.
var ErrLinkLost = errors.New("bluetooth: the board dropped the connection")

// errTerminated is the board ending the link itself, with LL_TERMINATE_IND.
var errTerminated = fmt.Errorf("bluetooth: the board ended the connection: %w", ErrLinkLost)

// Advert is one connectable advertisement heard from the board.
type Advert struct {
	Address [6]byte
	Random  bool
	Data    []byte
}

// Link is a central's end of a connection. It sends one data PDU per
// connection event, resending it until the board acknowledges it.
type Link struct {
	air *Air

	mu       sync.Mutex
	sn, nesn byte
	pending  []byte
	queue    [][]byte
	crypt    *linkCipher
	enc      *encryption
	onData   func(llid byte, payload []byte)
	// established is set by the board's first reply. Adverts before it
	// are the board not yet having taken the CONNECT_IND; adverts after it
	// are the board having dropped the link.
	established bool
	adv         Advert
	ignored     int
	// advertsSince counts the board's adverts since its last connection event.
	advertsSince int
	done         chan struct{}
	err          error
}

// ParseAdvert reads a connectable advertisement, ADV_IND or ADV_DIRECT_IND.
func ParseAdvert(f Frame) (Advert, bool) {
	if f.Access != AdvertisingAccess || len(f.PDU) < 8 {
		return Advert{}, false
	}
	if t := f.PDU[0] & 0x0F; t != 0 && t != 1 {
		return Advert{}, false
	}
	n := int(f.PDU[1])
	if n < 6 || len(f.PDU) < 2+n {
		return Advert{}, false
	}
	var a Advert
	copy(a.Address[:], f.PDU[2:8])
	a.Random = f.PDU[0]&0x40 != 0
	a.Data = append([]byte(nil), f.PDU[8:2+n]...)
	return a, true
}

// Connect answers an advertisement with CONNECT_IND and opens the link. The
// board takes it at its next receive window; its first reply is the
// connection's first event.
func Connect(air *Air, adv Advert) (*Link, error) {
	l := &Link{air: air, adv: adv, done: make(chan struct{})}
	if err := air.Send(AdvertisingAccess, connectInd(adv)); err != nil {
		return nil, err
	}
	l.sendNext()
	go l.run()
	return l, nil
}

func connectInd(adv Advert) []byte {
	head := byte(0x05) | 1<<6 // CONNECT_IND, our address random
	if adv.Random {
		head |= 1 << 7
	}
	p := []byte{head, 34}
	p = append(p, centralAddress[:]...)
	p = append(p, adv.Address[:]...)
	ll := make([]byte, 22)
	binary.LittleEndian.PutUint32(ll[0:], connectionAccess)
	copy(ll[4:7], []byte{0x55, 0x34, 0x12})
	ll[7] = 2 // transmit window of 2.5 ms, at no offset
	binary.LittleEndian.PutUint16(ll[10:], intervalUnits)
	binary.LittleEndian.PutUint16(ll[14:], timeoutUnits)
	copy(ll[16:21], []byte{0xFF, 0xFF, 0xFF, 0xFF, 0x1F}) // all 37 channels
	ll[21] = hopIncrement                                 // and SCA 0
	return append(p, ll...)
}

// Done is closed when the link ends; Err says why.
func (l *Link) Done() <-chan struct{} { return l.done }

// Err is why the link ended, once Done is closed.
func (l *Link) Err() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.err
}

func (l *Link) setOnData(fn func(llid byte, payload []byte)) {
	l.mu.Lock()
	l.onData = fn
	l.mu.Unlock()
}

// Queue adds a data PDU - LLID and payload - for a coming connection event.
func (l *Link) Queue(llid byte, payload []byte) {
	l.mu.Lock()
	l.queue = append(l.queue, append([]byte{llid, byte(len(payload))}, payload...))
	l.mu.Unlock()
}

func (l *Link) run() {
	for {
		f, err := l.air.Next()
		if err != nil {
			l.end(err)
			return
		}
		if f.Access == AdvertisingAccess {
			if !l.answerAdvert(f) {
				return
			}
			continue
		}
		if f.Access != connectionAccess || len(f.PDU) < 2 {
			continue
		}
		l.mu.Lock()
		if !l.established {
			diag.Printf("bluetooth", "link: the board answered the connection to % X", l.adv.Address)
		}
		l.established = true
		l.advertsSince = 0
		l.mu.Unlock()
		if err := l.receive(f.PDU); err != nil {
			if errors.Is(err, errTerminated) {
				l.acknowledge()
			}
			l.end(err)
			return
		}
		l.sendNext()
	}
}

// resendAfter is how many adverts the board sends past a CONNECT_IND before
// the central decides it was missed. A few were already on air when it went;
// resending for those queues a second CONNECT_IND in the radio model ahead of
// the connection's own packets, which then never reach the board.
const resendAfter = 12

// lostAfter is how many adverts in a row, with no connection event between
// them, say the board has let an established connection go.
const lostAfter = 3

// answerAdvert decides what an advert means to a link: before the board's
// first reply it may have missed the CONNECT_IND, which then goes again;
// after it the link is gone. It reports whether the link is still worth
// running.
func (l *Link) answerAdvert(f Frame) bool {
	adv, ok := ParseAdvert(f)
	if !ok {
		return true
	}
	l.mu.Lock()
	established := l.established
	l.mu.Unlock()
	// One board's air carries one connection, so once it is up the board
	// advertising means it has let it go - under another address too, as an
	// application that has jumped into its bootloader does. Several in a row
	// with no connection event between, because one advert already on air
	// when the board took the connection can arrive after its first answer.
	if established {
		l.mu.Lock()
		l.advertsSince++
		lost := l.advertsSince >= lostAfter
		l.mu.Unlock()
		if lost {
			diag.Printf("bluetooth", "link: the board is advertising again (% X): the connection is gone", adv.Address)
			l.end(ErrLinkLost)
			return false
		}
		return true
	}
	if adv.Address != l.adv.Address {
		return true
	}
	l.mu.Lock()
	l.ignored++
	resend := l.ignored%resendAfter == 0
	l.mu.Unlock()
	if !resend {
		return true
	}
	if err := l.air.Send(AdvertisingAccess, connectInd(adv)); err != nil {
		l.end(err)
		return false
	}
	return true
}

// receive applies the board's acknowledgement and, if its PDU is new, hands
// the payload up.

func (l *Link) receive(pdu []byte) error {
	l.mu.Lock()
	sn, nesn := pdu[0]>>3&1, pdu[0]>>2&1
	if nesn != l.sn {
		l.sn ^= 1
		l.pending = nil
	}
	fresh := sn == l.nesn
	if fresh {
		l.nesn ^= 1
	}
	crypt := l.crypt
	l.mu.Unlock()
	n := int(pdu[1])
	if !fresh || n == 0 || len(pdu) < 2+n {
		return nil
	}
	payload := pdu[2 : 2+n]
	if crypt != nil {
		var err error
		if payload, err = crypt.open(pdu[0], payload); err != nil {
			return err
		}
	}
	llid := pdu[0] & 3
	if llid == 3 {
		return l.control(payload)
	}
	if l.onData != nil {
		l.onData(llid, payload)
	}
	return nil
}

// sendNext sends the PDU for the coming event: the unacknowledged one
// again, the next queued one, or an empty one to keep the link alive.
func (l *Link) sendNext() {
	l.mu.Lock()
	if l.pending == nil && len(l.queue) > 0 {
		l.pending, l.queue = l.queue[0], l.queue[1:]
		if l.crypt != nil && l.pending[1] > 0 {
			l.pending = l.crypt.seal(l.pending)
		}
	}
	pdu := []byte{0x01, 0}
	if l.pending != nil {
		pdu = append([]byte(nil), l.pending...)
	}
	// More data: with more queued the board keeps the event open and the
	// next PDU follows its reply, as a phone sending an image does, rather
	// than one PDU waiting a whole connection interval.
	var more byte
	if len(l.queue) > 0 {
		more = 1
	}
	pdu[0] = pdu[0]&0x03 | l.nesn<<2 | l.sn<<3 | more<<4
	l.mu.Unlock()
	if err := l.air.Send(connectionAccess, pdu); err != nil {
		l.end(err)
	}
}

// acknowledge answers the board's last PDU with an empty one and nothing
// after it, as a central acknowledges LL_TERMINATE_IND. Unacknowledged, the
// board keeps resending it until the supervision timeout, and a SoftDevice
// holds the radio that long: a bootloader saving its settings as it hangs up
// has its flash operation time out, and resets without them.
func (l *Link) acknowledge() {
	l.mu.Lock()
	l.pending, l.queue = nil, nil
	l.mu.Unlock()
	l.sendNext()
}

func (l *Link) end(err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.err != nil {
		return
	}
	l.err = err
	close(l.done)
}

// ErrClosed is what a link the central closed ends with.
var ErrClosed = errors.New("bluetooth: the central closed the connection")

// Close ends the link with LL_TERMINATE_IND, remote user terminated, and
// waits briefly for the board to acknowledge it: past that the board's
// supervision timeout ends it anyway.
func (l *Link) Close() {
	l.queueControl(llTerminateInd, 0x13)
	select {
	case <-l.done:
	case <-time.After(3 * time.Second):
	}
	l.end(ErrClosed)
}

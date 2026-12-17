package bluetooth

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// UUID is a Bluetooth UUID in the order the air carries it, least
// significant octet first. A 16-bit UUID is the base UUID with it inserted.
type UUID [16]byte

// baseUUID is 00000000-0000-1000-8000-00805F9B34FB, least significant first.
var baseUUID = UUID{0xFB, 0x34, 0x9B, 0x5F, 0x80, 0x00, 0x00, 0x80, 0x00, 0x10, 0x00, 0x00}

// UUID16 is a SIG-assigned 16-bit UUID.
func UUID16(v uint16) UUID {
	u := baseUUID
	u[12], u[13] = byte(v), byte(v>>8)
	return u
}

func uuidFrom(b []byte) (UUID, bool) {
	switch len(b) {
	case 2:
		return UUID16(binary.LittleEndian.Uint16(b)), true
	case 16:
		var u UUID
		copy(u[:], b)
		return u, true
	}
	return UUID{}, false
}

func (u UUID) String() string {
	var b [16]byte
	for i := range u {
		b[i] = u[15-i]
	}
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// Service is a primary service and the handles it spans.
type Service struct {
	UUID       UUID
	Start, End uint16
}

// Characteristic is a characteristic's declaration and value handles, and
// its properties - bit 0x10 notify, 0x20 indicate, 0x04 write without
// response, 0x08 write.
type Characteristic struct {
	UUID          UUID
	Declaration   uint16
	Value         uint16
	Properties    byte
	lastInService uint16
}

// uuidClientConfig is the descriptor that turns notifications on.
var uuidClientConfig = UUID16(0x2902)

// Services discovers every primary service.
func (a *ATT) Services() ([]Service, error) {
	var out []Service
	for start := uint16(1); start != 0; {
		req := []byte{attReadByGroupReq, 0, 0, 0xFF, 0xFF, 0x00, 0x28}
		binary.LittleEndian.PutUint16(req[1:], start)
		p, err := a.request(req)
		if notFound(err) {
			break
		}
		if err != nil {
			return nil, err
		}
		size := int(p[1])
		if size < 6 {
			return nil, errors.New("bluetooth: a malformed service list")
		}
		for i := 2; i+size <= len(p); i += size {
			u, ok := uuidFrom(p[i+4 : i+size])
			if !ok {
				continue
			}
			s := Service{UUID: u, Start: binary.LittleEndian.Uint16(p[i:]), End: binary.LittleEndian.Uint16(p[i+2:])}
			out = append(out, s)
			start = s.End + 1 // wraps to 0 after the last handle
		}
	}
	return out, nil
}

// Characteristics discovers a service's characteristics.
func (a *ATT) Characteristics(s Service) ([]Characteristic, error) {
	var out []Characteristic
	for start := s.Start; start <= s.End && start != 0; {
		req := []byte{attReadByTypeReq, 0, 0, 0, 0, 0x03, 0x28}
		binary.LittleEndian.PutUint16(req[1:], start)
		binary.LittleEndian.PutUint16(req[3:], s.End)
		p, err := a.request(req)
		if notFound(err) {
			break
		}
		if err != nil {
			return nil, err
		}
		size := int(p[1])
		if size < 7 {
			return nil, errors.New("bluetooth: a malformed characteristic list")
		}
		for i := 2; i+size <= len(p); i += size {
			u, ok := uuidFrom(p[i+5 : i+size])
			if !ok {
				continue
			}
			c := Characteristic{
				UUID:        u,
				Declaration: binary.LittleEndian.Uint16(p[i:]),
				Properties:  p[i+2],
				Value:       binary.LittleEndian.Uint16(p[i+3:]),
			}
			out = append(out, c)
			start = c.Declaration + 1
		}
	}
	// A characteristic's descriptors run to the next declaration, or to the
	// end of its service.
	for i := range out {
		out[i].lastInService = s.End
		if i+1 < len(out) {
			out[i].lastInService = out[i+1].Declaration - 1
		}
	}
	return out, nil
}

// Subscribe turns on a characteristic's notifications, or its indications
// if that is all it offers, and calls fn with each value.
func (a *ATT) Subscribe(c Characteristic, fn func([]byte)) error {
	cccd, err := a.descriptor(c, uuidClientConfig)
	if err != nil {
		return err
	}
	a.OnValue(c.Value, fn)
	on := []byte{0x01, 0x00}
	if c.Properties&0x10 == 0 {
		on = []byte{0x02, 0x00}
	}
	return a.Write(cccd, on)
}

func (a *ATT) descriptor(c Characteristic, want UUID) (uint16, error) {
	for start := c.Value + 1; start <= c.lastInService && start != 0; {
		req := []byte{attFindInfoReq, 0, 0, 0, 0}
		binary.LittleEndian.PutUint16(req[1:], start)
		binary.LittleEndian.PutUint16(req[3:], c.lastInService)
		p, err := a.request(req)
		if notFound(err) {
			break
		}
		if err != nil {
			return 0, err
		}
		size := 4
		if p[1] == 2 {
			size = 18
		}
		for i := 2; i+size <= len(p); i += size {
			h := binary.LittleEndian.Uint16(p[i:])
			if u, _ := uuidFrom(p[i+2 : i+size]); u == want {
				return h, nil
			}
			start = h + 1
		}
	}
	return 0, fmt.Errorf("bluetooth: characteristic %s has no %s descriptor", c.UUID, want)
}

func notFound(err error) bool {
	var ae *AttError
	return errors.As(err, &ae) && ae.Code == 0x0A
}

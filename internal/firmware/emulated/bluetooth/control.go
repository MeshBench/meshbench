package bluetooth

import (
	"crypto/rand"
	"errors"
	"fmt"
	"github.com/MeshBench/meshbench/internal/diag"
)

// Link-layer control opcodes this central sends or answers (Core Vol 6,
// Part B, 2.4.2).
const (
	llEncReq        = 0x03
	llEncRsp        = 0x04
	llStartEncReq   = 0x05
	llStartEncRsp   = 0x06
	llUnknownRsp    = 0x07
	llFeatureReq    = 0x08
	llFeatureRsp    = 0x09
	llVersionInd    = 0x0C
	llRejectInd     = 0x0D
	llPeriphFeatReq = 0x0E
	llConnParamReq  = 0x0F
	llRejectExtInd  = 0x11
	llPingReq       = 0x12
	llPingRsp       = 0x13
	llLengthReq     = 0x14
	llLengthRsp     = 0x15
	llTerminateInd  = 0x02
)

// The one feature this central has: LE encryption.
var centralFeatures = []byte{0x01, 0, 0, 0, 0, 0, 0, 0}

// encryption is an encryption procedure the central has started and the
// board has yet to finish.
type encryption struct {
	ltk     [16]byte
	skd, iv []byte
	ready   chan error
}

// control answers the board's link-layer control PDUs. What the central
// does not do it says it does not, which is what the specification asks of
// a link layer that lacks a feature.
func (l *Link) control(p []byte) error {
	if len(p) == 0 {
		return nil
	}
	diag.Printf("bluetooth", "link: control % X", p)
	switch p[0] {
	case llVersionInd:
		// Core 5.2, company 0xFFFF: the identifier the SIG reserves for
		// testing, because nothing here is a product.
		l.queueControl(llVersionInd, 0x0B, 0xFF, 0xFF, 0x01, 0x00)
	case llFeatureReq, llPeriphFeatReq:
		l.queueControl(llFeatureRsp, centralFeatures...)
	case llLengthReq:
		l.queueControl(llLengthRsp, 27, 0, 0x48, 0x01, 27, 0, 0x48, 0x01)
	case llPingReq:
		l.queueControl(llPingRsp)
	case llConnParamReq:
		l.queueControl(llRejectExtInd, llConnParamReq, 0x1A)
	case llEncRsp:
		return l.encryptionResponse(p[1:])
	case llStartEncReq:
		return l.startEncryption()
	case llStartEncRsp:
		l.finishEncryption(nil)
	case llRejectInd, llRejectExtInd:
		l.finishEncryption(fmt.Errorf("bluetooth: the board refused encryption (error 0x%02X)", p[len(p)-1]))
	case llTerminateInd:
		return errTerminated
	case llUnknownRsp, llFeatureRsp:
	default:
		l.queueControl(llUnknownRsp, p[0])
	}
	return nil
}

func (l *Link) queueControl(op byte, rest ...byte) {
	l.Queue(3, append([]byte{op}, rest...))
}

// Encrypt starts link encryption with a key the pairing produced - the STK,
// for a pairing that bonds nothing - and returns once both directions are
// encrypted.
func (l *Link) Encrypt(key [16]byte) error {
	enc := &encryption{ltk: key, skd: make([]byte, 16), iv: make([]byte, 8), ready: make(chan error, 1)}
	if _, err := rand.Read(enc.skd[:8]); err != nil {
		return err
	}
	if _, err := rand.Read(enc.iv[:4]); err != nil {
		return err
	}
	l.mu.Lock()
	l.enc = enc
	l.mu.Unlock()
	// Rand and EDIV are zero for a short-term key.
	req := make([]byte, 22)
	copy(req[10:18], enc.skd[:8])
	copy(req[18:22], enc.iv[:4])
	l.queueControl(llEncReq, req...)
	select {
	case err := <-enc.ready:
		return err
	case <-l.done:
		return l.Err()
	}
}

// LL_ENC_RSP carries the board's halves of the session key diversifier and
// the IV.
func (l *Link) encryptionResponse(p []byte) error {
	l.mu.Lock()
	enc := l.enc
	l.mu.Unlock()
	if enc == nil || len(p) < 12 {
		return errors.New("bluetooth: an LL_ENC_RSP nobody asked for")
	}
	copy(enc.skd[8:], p[0:8])
	copy(enc.iv[4:], p[8:12])
	return nil
}

// LL_START_ENC_REQ is the last unencrypted PDU from the board. Everything
// after it, both ways, is encrypted, starting with the central's
// LL_START_ENC_RSP.
func (l *Link) startEncryption() error {
	l.mu.Lock()
	enc := l.enc
	if enc == nil {
		l.mu.Unlock()
		return errors.New("bluetooth: an LL_START_ENC_REQ nobody asked for")
	}
	l.crypt = newLinkCipher(sessionKey(enc.ltk, enc.skd), enc.iv)
	l.mu.Unlock()
	l.queueControl(llStartEncRsp)
	return nil
}

func (l *Link) finishEncryption(err error) {
	l.mu.Lock()
	enc := l.enc
	l.enc = nil
	l.mu.Unlock()
	if enc != nil {
		enc.ready <- err
	}
}

// Package plain says why a network request failed, in the words of somebody
// waiting on it.
//
// Go's own text names the request in full - method, address and the layer that
// gave up - which is long, and says little to anybody who did not write the
// client. One package, because each download had grown its own answer or none:
// a firmware build said "is it offline?" while the emulator beside it showed a
// raw address and "no such host".
package plain

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"net/url"
	"strings"
	"syscall"
)

// said is an error in plain words, with the original still underneath for
// errors.Is and for the log.
type said struct {
	words string
	err   error
}

func (s said) Error() string { return s.words }
func (s said) Unwrap() error { return s.err }

// Error is err in plain words where it is a network failure, and err itself
// where it is anything else.
func Error(err error) error {
	if err == nil {
		return nil
	}
	words := network(err)
	if words == "" {
		return err
	}
	return said{words: words, err: err}
}

// Why is Error's sentence.
func Why(err error) string { return Error(err).Error() }

func network(err error) string {
	var already said
	if errors.As(err, &already) {
		return ""
	}
	var req *url.Error
	var dns *net.DNSError
	var op *net.OpError
	var nerr net.Error
	asked := errors.As(err, &req)
	who := site(req)
	switch {
	case DiskFull(err):
		return "this computer's disk is full; make some room and try again"
	case errors.Is(err, context.Canceled):
		return "stopped"
	case asked && strings.Contains(req.Err.Error(), "unsupported protocol scheme"):
		return req.URL + " is not a web address: it starts with https://"
	case asked && refusedByProxy(req):
		return "this network's proxy will not connect to " + who + " (" + req.Err.Error() + ")"
	case errors.Is(err, io.ErrUnexpectedEOF) || strings.Contains(err.Error(), "unexpected EOF") ||
		strings.Contains(err.Error(), "connection reset"):
		return "the connection dropped part-way through; trying again usually works"
	case asked && (errors.Is(err, io.EOF) || badCertificate(err)):
		return "something other than " + who + " answered; does this network have a sign-in page?"
	case errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &nerr) && nerr.Timeout()):
		return who + " did not answer in time; the connection may be slow or down"
	case errors.As(err, &op) && op.Op == "proxyconnect":
		return "this computer could not reach this network's proxy; is it offline?"
	case errors.As(err, &dns):
		if dns.IsNotFound && !dns.IsTemporary && online() {
			return "there is no site at " + who + "; check the address"
		}
		return "this computer could not reach " + who + "; is it offline?"
	case errors.As(err, &op) && (op.Op == "dial" || op.Op == "socks connect"):
		return "this computer could not reach " + who + "; is it offline?"
	}
	return ""
}

// DiskFull is whether err is the disk having no room left, on any system.
func DiskFull(err error) bool {
	if err == nil {
		return false
	}
	t := err.Error()
	return errors.Is(err, syscall.ENOSPC) || strings.Contains(t, "no space left") ||
		strings.Contains(t, "not enough space on the disk") || strings.Contains(t, "disk quota exceeded")
}

func badCertificate(err error) bool {
	var unknown x509.UnknownAuthorityError
	var host x509.HostnameError
	var invalid x509.CertificateInvalidError
	var record tls.RecordHeaderError
	return errors.As(err, &unknown) || errors.As(err, &host) ||
		errors.As(err, &invalid) || errors.As(err, &record)
}

// online is whether this computer has an address on any network but itself,
// which is what tells a mistyped site from a cable that is out.
var online = func() bool {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return false
	}
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.IsGlobalUnicast() {
			return true
		}
	}
	return false
}

// site names who was asked: GitHub by name, whichever of its addresses it was,
// and anything else by its host.
func site(req *url.Error) string {
	if req == nil {
		return "the site"
	}
	u, err := url.Parse(req.URL)
	if err != nil || u.Host == "" {
		return "the site"
	}
	return siteOf(u)
}

// siteOf is a site as somebody would name it.
func siteOf(u *url.URL) string {
	if h := u.Hostname(); h == "github.com" || strings.HasSuffix(h, ".github.com") ||
		strings.HasSuffix(h, ".githubusercontent.com") || strings.HasSuffix(h, ".github.io") {
		return "GitHub"
	}
	// Where Nordic keeps its downloads, which nothing in the name says.
	if u.Hostname() == "nsscprodmedia.blob.core.windows.net" {
		return "Nordic's download site"
	}
	return u.Hostname()
}

package plain

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"testing"
)

func TestANetworkFailureIsSaidInPlainWords(t *testing.T) {
	get := func(at string, err error) error {
		return fmt.Errorf("provider: fetch %s: %w", at, &url.Error{Op: "Get", URL: at, Err: err})
	}
	dns := &net.DNSError{Err: "no such host", Name: "x", IsNotFound: true}
	was := online
	defer func() { online = was }()
	for _, c := range []struct {
		err    error
		online bool
		want   string
	}{
		{get("https://api.github.com/repos", dns), false, "this computer could not reach GitHub; is it offline?"},
		{get("https://nsscprodmedia.blob.core.windows.net/prod/x.zip", dns), false,
			"this computer could not reach Nordic's download site; is it offline?"},
		{get("https://mesh.example.org/api", dns), true, "there is no site at mesh.example.org; check the address"},
		{get("https://mesh.example.org/api", &net.OpError{Op: "dial", Err: errors.New("refused")}), true,
			"this computer could not reach mesh.example.org; is it offline?"},
		{get("https://objects.githubusercontent.com/x", io.ErrUnexpectedEOF), true,
			"the connection dropped part-way through; trying again usually works"},
		{get("https://github.com/x", io.EOF), true, "something other than GitHub answered; does this network have a sign-in page?"},
		{get("https://github.com/x", x509.UnknownAuthorityError{}), true, "something other than GitHub answered; does this network have a sign-in page?"},
		{get("https://github.com/x", context.DeadlineExceeded), true, "GitHub did not answer in time; the connection may be slow or down"},
		{get("nonsense/api", errors.New(`unsupported protocol scheme ""`)), true, "nonsense/api is not a web address: it starts with https://"},
		{errors.New("no node named R9"), true, "no node named R9"},
	} {
		online = func() bool { return c.online }
		got := Error(c.err)
		if got.Error() != c.want {
			t.Errorf("%v\n  said %q\n  want %q", c.err, got, c.want)
		}
		if !errors.Is(got, c.err) {
			t.Errorf("%q lost the error under it", got)
		}
		if Why(fmt.Errorf("could not fetch it: %w", got)) != "could not fetch it: "+c.want {
			t.Errorf("a sentence round it was thrown away: %q", Why(fmt.Errorf("could not fetch it: %w", got)))
		}
	}
}

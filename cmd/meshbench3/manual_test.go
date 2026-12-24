package main

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"testing"
)

// Without a network, keeping a copy of the manual says so, and not what the
// socket answered.
func TestTheManualNotCopiedSaysWhyInPlainWords(t *testing.T) {
	socket := errors.New("connectex: An attempt was made to access a socket in a way forbidden by its access permissions")
	err := fmt.Errorf("resource: could not be fetched: %w", &url.Error{Op: "Get",
		URL: "https://meshbench.github.io/docs/index.html", Err: &net.OpError{Op: "dial", Net: "tcp", Err: socket}})
	got := notKept(err)
	if got.OK || !strings.Contains(got.Said, "is it offline?") || strings.Contains(got.Said, "socket") {
		t.Errorf("the manual could not be fetched and it said %q", got.Said)
	}
}

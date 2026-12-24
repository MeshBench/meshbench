package companion

import (
	"errors"
	"fmt"
	"net"
	"runtime"
	"syscall"
)

// ErrPortTaken is a listen refused because another program has the port.
var ErrPortTaken = errors.New("the port is taken")

// freeHere refuses a port another program holds on this computer's own
// address. macOS and Windows let a listener on every address share a port with
// one on a single address, and the single address wins: a client here would
// reach the other program and never the node.
func freeHere(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || port == "0" || !net.ParseIP(host).IsUnspecified() {
		return nil //nolint:nilerr // not a port on every address, so there is nothing to clash with
	}
	for _, own := range []string{"127.0.0.1", "::1"} {
		ln, err := net.Listen("tcp", net.JoinHostPort(own, port))
		if inUse(err) {
			return listenError(err)
		}
		// Any other refusal, a computer without IPv6 say, is not a clash.
		if err == nil {
			_ = ln.Close()
		}
	}
	return nil
}

func listenError(err error) error {
	if inUse(err) {
		return fmt.Errorf("companion: %w: %w", ErrPortTaken, err)
	}
	return fmt.Errorf("companion: listen: %w", err)
}

// inUse is a listen refused for a port somebody has. Windows answers with its
// own two numbers: address in use, and access denied when the other program
// asked for the port to itself.
func inUse(err error) bool {
	var no syscall.Errno
	return errors.Is(err, syscall.EADDRINUSE) ||
		runtime.GOOS == "windows" && errors.As(err, &no) && (no == 10048 || no == 10013)
}

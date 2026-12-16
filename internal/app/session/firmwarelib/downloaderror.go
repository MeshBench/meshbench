package firmwarelib

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"

	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

// plainDownloadError is why a download stopped, in the words of somebody
// waiting on it. Go's own text names the request in full - method, URL and the
// layer that gave up - which is long and says little to anybody who did not
// write the client; the job carries this instead, and the log keeps the rest.
func plainDownloadError(err error) string {
	var limited *emulated.RateLimitedError
	var dns *net.DNSError
	var nerr net.Error
	var op *net.OpError
	switch {
	case errors.As(err, &limited):
		return limited.Error()
	case errors.Is(err, io.ErrUnexpectedEOF) || strings.Contains(err.Error(), "unexpected EOF"):
		return "the connection dropped part-way through; trying again usually works"
	case errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &nerr) && nerr.Timeout()):
		return "GitHub did not answer in time; the connection may be slow or down"
	case errors.As(err, &dns) || (errors.As(err, &op) && op.Op == "dial"):
		return "this computer could not reach GitHub; is it offline?"
	}
	return err.Error()
}

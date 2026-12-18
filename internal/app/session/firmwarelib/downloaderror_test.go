package firmwarelib

import (
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

func TestADownloadFailureIsSaidPlainly(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{fmt.Errorf("firmware: downloading x.bin: Get \"https://github.com/x\": %w", io.ErrUnexpectedEOF), "dropped part-way"},
		{fmt.Errorf("https://api.github.com/x returned 403: %w", &emulated.RateLimitedError{Until: time.Unix(0, 0)}), "allowance"},
		{fmt.Errorf("listing: %w", &net.DNSError{Err: "no such host", Name: "api.github.com"}), "offline"},
		{errors.New("checksum mismatch"), "checksum mismatch"},
	}
	for _, c := range cases {
		got := plainDownloadError(c.err)
		if !strings.Contains(got, c.want) {
			t.Errorf("%v read as %q, want it to say %q", c.err, got, c.want)
		}
		if strings.Contains(got, "https://") {
			t.Errorf("%v still names the URL: %q", c.err, got)
		}
	}
}

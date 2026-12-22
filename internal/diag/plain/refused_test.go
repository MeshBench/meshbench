package plain

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// "native catalogue returned 403 Forbidden" was the whole of what somebody was
// told when GitHub's hourly allowance ran out.
func TestARefusalSaysWhoAndWhenToAskAgain(t *testing.T) {
	reset := time.Unix(1792894182, 0)
	for _, c := range []struct {
		code   int
		header map[string]string
		want   string
	}{
		{403, map[string]string{"X-RateLimit-Remaining": "0", "X-RateLimit-Reset": "1792894182"},
			"GitHub is limiting how often this computer may ask until " + reset.Format("15:04")},
		{429, nil, "GitHub is limiting how often this computer may ask, for up to an hour"},
		{403, map[string]string{"X-RateLimit-Remaining": "41"}, "GitHub refused the request (403 Forbidden)"},
		{404, nil, "GitHub has nothing at that address (404 Not Found)"},
		{503, nil, "GitHub is having trouble of its own (503 Service Unavailable)"},
	} {
		u, _ := url.Parse("https://api.github.com/repos/x/releases")
		resp := &http.Response{StatusCode: c.code, Status: http.StatusText(c.code),
			Header: http.Header{}, Request: &http.Request{URL: u}}
		resp.Status = strings.TrimSpace(map[int]string{403: "403 ", 429: "429 ", 404: "404 ", 503: "503 "}[c.code] + http.StatusText(c.code))
		for k, v := range c.header {
			resp.Header.Set(k, v)
		}
		if got := Refused(resp); got == nil || !strings.HasPrefix(got.Error(), c.want) {
			t.Errorf("%d: %v, want %q", c.code, got, c.want)
		}
	}
	if err := Refused(&http.Response{StatusCode: 200}); err != nil {
		t.Errorf("an answer was called a refusal: %v", err)
	}
}

func TestAProxyThatTurnsUsAwayIsNamedAsTheProxy(t *testing.T) {
	err := &url.Error{Op: "Get", URL: "https://github.com/x", Err: errors.New("Forbidden")}
	if got := Why(err); got != "this network's proxy will not connect to GitHub (Forbidden)" {
		t.Errorf("said %q", got)
	}
}

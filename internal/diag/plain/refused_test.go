package plain

import (
	"errors"
	"io"
	"net"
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

// A proxy's own wording went to the screen as "fetch native catalogue: Get
// https://...: Unsupported method", with nothing to say a proxy had spoken.
func TestAProxysOwnWordingIsStillTheProxy(t *testing.T) {
	was := proxyFor
	t.Cleanup(func() { proxyFor = was })
	get := func(err error) error {
		return &url.Error{Op: "Get", URL: "https://api.github.com/x", Err: err}
	}
	proxyFor = func(*http.Request) (*url.URL, error) { return url.Parse("http://proxy:8080") }
	if got := Why(get(errors.New("Blocked by policy"))); got != "this network's proxy will not connect to GitHub (Blocked by policy)" {
		t.Errorf("said %q", got)
	}
	for _, own := range []error{io.EOF, errors.New("http: server gave HTTP response to HTTPS client")} {
		if got := Why(get(own)); strings.Contains(got, "proxy") {
			t.Errorf("%v is blamed on the proxy: %q", own, got)
		}
	}
	proxyFor = func(*http.Request) (*url.URL, error) { return nil, nil }
	if got := Why(get(errors.New("Blocked by policy"))); strings.Contains(got, "proxy") {
		t.Errorf("a proxy is blamed where there is none: %q", got)
	}
}

func TestAProxyThatIsNotThereIsNotTheSitesFault(t *testing.T) {
	dial := &net.OpError{Op: "dial", Err: errors.New("connection refused")}
	err := &url.Error{Op: "Get", URL: "https://github.com/x", Err: &net.OpError{Op: "proxyconnect", Err: dial}}
	if got := Why(err); got != "this computer could not reach this network's proxy; is it offline?" {
		t.Errorf("said %q", got)
	}
}

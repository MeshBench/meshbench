package plain

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// Refused is what a site said instead of sending what it was asked for, in
// plain words, and nil when it did send it. The status stays in the sentence:
// it is what somebody helping would ask for first.
func Refused(resp *http.Response) error {
	if resp.StatusCode == http.StatusOK {
		return nil
	}
	who := "the site"
	if resp.Request != nil && resp.Request.URL != nil {
		who = siteOf(resp.Request.URL)
	}
	words := ""
	switch code := resp.StatusCode; {
	case limited(resp):
		words = who + " is limiting how often this computer may ask" + until(resp.Header) +
			"; anything already downloaded keeps working"
	case code == http.StatusUnauthorized || code == http.StatusForbidden:
		words = fmt.Sprintf("%s refused the request (%s)", who, resp.Status)
	case code == http.StatusNotFound || code == http.StatusGone:
		words = fmt.Sprintf("%s has nothing at that address (%s)", who, resp.Status)
	case code >= http.StatusInternalServerError:
		words = fmt.Sprintf("%s is having trouble of its own (%s); try again in a few minutes", who, resp.Status)
	default:
		words = fmt.Sprintf("%s answered %s", who, resp.Status)
	}
	return said{words: words, err: fmt.Errorf("status %s", resp.Status)}
}

// limited is whether a refusal is about how often, not about what. GitHub
// answers 403 for both, and only its allowance running to nothing tells them
// apart: sixty requests an hour is a handful of downloads.
func limited(resp *http.Response) bool {
	switch resp.StatusCode {
	case http.StatusTooManyRequests:
		return true
	case http.StatusForbidden:
		return resp.Header.Get("X-RateLimit-Remaining") == "0" || resp.Header.Get("Retry-After") != ""
	}
	return false
}

// until is when it is worth asking again, where the site said.
func until(h http.Header) string {
	if at, err := strconv.ParseInt(h.Get("X-RateLimit-Reset"), 10, 64); err == nil && at > 0 {
		return " until " + time.Unix(at, 0).Format("15:04")
	}
	if secs, err := strconv.Atoi(h.Get("Retry-After")); err == nil && secs > 0 {
		return " until " + time.Now().Add(time.Duration(secs)*time.Second).Format("15:04")
	}
	return ", for up to an hour"
}

// refusedByProxy is a proxy turning a secure connection away. Go reports it
// as the bare text of the proxy's status and nothing else, so "Forbidden"
// reads as the site's answer when the site was never asked.
func refusedByProxy(req *url.Error) bool {
	for code := http.StatusBadRequest; code < 600; code++ {
		if t := http.StatusText(code); t != "" && req.Err.Error() == t {
			return true
		}
	}
	return inItsOwnWords(req)
}

// proxyFor is the proxy a request goes by, or nil.
var proxyFor = http.ProxyFromEnvironment

// inItsOwnWords is a proxy refusing with a status it worded itself, such as
// "Blocked by policy", which is bare text too. A failure of Go's own is a type
// that says more, or names its package first.
func inItsOwnWords(req *url.Error) bool {
	u, err := url.Parse(req.URL)
	if err != nil || u.Scheme != "https" || errors.Is(req.Err, io.EOF) || errors.Is(req.Err, io.ErrUnexpectedEOF) {
		return false
	}
	via, err := proxyFor(&http.Request{URL: u})
	bare := reflect.TypeOf(req.Err) == reflect.TypeOf(errors.New(""))
	said := req.Err.Error()
	return err == nil && via != nil && bare && !strings.HasPrefix(said, "http: ") &&
		!strings.HasPrefix(said, "net/http: ") && !strings.HasPrefix(said, "tls: ")
}

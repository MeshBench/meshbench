package session

import (
	"net"
	"net/url"
	"strings"
)

// WebAddress reads a site's address the way somebody types one: with or
// without https:// in front, and with the slash a browser leaves on the end.
// Anything that cannot be one is refused before a request is made of it.
func WebAddress(typed string) (string, error) {
	at := strings.TrimRight(strings.TrimSpace(typed), "/")
	if at == "" {
		return "", badParams("an address is needed, such as https://analyser.example.org")
	}
	if !strings.Contains(at, "://") {
		at = "https://" + at
	}
	u, err := url.Parse(at)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || !siteName(u.Hostname()) {
		return "", badParams("%q is not a web address; one looks like https://analyser.example.org", strings.TrimSpace(typed))
	}
	return at, nil
}

func siteName(h string) bool {
	return h == "localhost" || net.ParseIP(h) != nil ||
		(strings.Contains(h, ".") && !strings.ContainsAny(h, " \t"))
}

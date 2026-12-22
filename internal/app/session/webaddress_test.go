package session

import "testing"

func TestAnAddressIsReadAsTypedOrRefused(t *testing.T) {
	for typed, want := range map[string]string{
		"https://mesh.example.org/": "https://mesh.example.org",
		" mesh.example.org ":        "https://mesh.example.org",
		"http://10.0.0.4:8080":      "http://10.0.0.4:8080",
		"localhost:9000":            "https://localhost:9000",
		"nonsense":                  "", "": "", "ftp://mesh.example.org": "", "not a site.org": "",
	} {
		got, err := WebAddress(typed)
		if got != want || (err == nil) != (want != "") {
			t.Errorf("%q read as %q, %v; want %q", typed, got, err, want)
		}
	}
}

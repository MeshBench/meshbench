package main

import "testing"

// A network opened by its path is spoken of by its name, not by where it is.
func TestANetworkIsCalledByItsNameNotItsPath(t *testing.T) {
	for project, want := range map[string]string{
		"/home/somebody/nets/hill-country.json": "hill-country",
		"fixture-lakes":                         "lakes",
		"":                                      "this network",
	} {
		b := &Bridge{}
		b.view.Project = project
		if got := b.networkName(); got != want {
			t.Errorf("%q is called %q, want %q", project, got, want)
		}
	}
}

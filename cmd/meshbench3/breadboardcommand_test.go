package main

import "testing"

// A contact is typed by the name the board shows. The session's own name for
// it has a prefix, so "msg Bob hello" was refused with "holds no contact"
// straight after "contacts" had listed Bob.
func TestATypedCommandReachesAContactByItsShownName(t *testing.T) {
	bb := &Breadboard{nodes: map[string]BoardNode{"Bob": {}, "Hill": {}}}
	for in, want := range map[string]string{
		"msg Bob hello there":      "msg Board-Bob hello there",
		"m Bob hello":              "m Board-Bob hello",
		"login Hill password":      "login Board-Hill password",
		"req_status Hill":          "req_status Board-Hill",
		"msg 4fdfac27a1b2 hi":      "msg 4fdfac27a1b2 hi",
		"msg Nobody hi":            "msg Nobody hi",
		"public Bob is on his way": "public Bob is on his way",
		"contacts":                 "contacts",
		"":                         "",
	} {
		if got := bb.inwardCommand(in); got != want {
			t.Errorf("inwardCommand(%q) = %q, want %q", in, got, want)
		}
	}
}

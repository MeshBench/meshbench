package main

import "testing"

// With only a Breadboard open, a download asked for from Settings was refused
// with "nothing is open on this bench": it went to the map's session, and there
// was none.
func TestABreadboardAloneCanDownload(t *testing.T) {
	bb, field, _ := testBoards(t)
	if r := bb.Sync([]BoardNode{{Name: "A", Kind: "c"}}, nil); !r.OK {
		t.Fatal(r.Said)
	}
	field.spare = bb.cur
	field.Close()
	if field.cur() != nil {
		t.Fatal("a network is still open")
	}
	for verb := range machineWide {
		if field.byName[verb] == nil {
			t.Errorf("%s is not a verb", verb)
		}
	}
	// A job that is not there is refused by the session, which is the point:
	// a session was asked.
	if r := field.Do("job.cancel", map[string]string{"id": "none"}); r.Said == "nothing is open on this bench" {
		t.Error("the Breadboard's session was not asked")
	}
	if r := field.Do("nodes.select", map[string]string{"node": "A"}); r.OK {
		t.Error("a change to a network reached the Breadboard")
	}
}

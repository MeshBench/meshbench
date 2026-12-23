package state

import "testing"

// The argument rendering keeps a command legible without keeping its bulk: a
// bare string, a map as sorted key=value, and a frame or matrix as nothing.
func TestJournalArg(t *testing.T) {
	if got := journalArg("scotland-fife.json"); got != "scotland-fife.json" {
		t.Errorf("string arg = %q", got)
	}
	if got := journalArg(map[string]any{"seed": float64(42), "node": "GB7XYZ"}); got != "node=GB7XYZ seed=42" {
		t.Errorf("map arg = %q, want sorted key=value", got)
	}
	if got := journalArg(nil); got != "" {
		t.Errorf("nil arg = %q, want empty", got)
	}
	if got := journalArg([]byte{1, 2, 3}); got != "" {
		t.Errorf("a frame rendered as %q, want empty", got)
	}
	long := ""
	for i := 0; i < 300; i++ {
		long += "x"
	}
	if got := journalArg(long); len([]rune(got)) > 120 {
		t.Errorf("a long arg was not clipped: %d runes", len([]rune(got)))
	}
}

// A settings verb called to read is not history; called to change, it is.
func TestAReadIsNotHistoryButAChangeIs(t *testing.T) {
	for _, c := range []struct {
		params any
		want   bool
	}{
		{nil, true},
		{map[string]any{}, true},
		{map[string]any{"node": "West Lomond"}, true},
		{map[string]string{"node": "West Lomond"}, true},
		{map[string]any{"real": false}, false},
		{map[string]any{"node": "West Lomond", "sf": 9}, false},
		{"25", false},
	} {
		if got := onlyAsks(c.params); got != c.want {
			t.Errorf("onlyAsks(%v) = %v, want %v", c.params, got, c.want)
		}
	}
}

// A command whose only parameter is a bare number has no short form, and is
// still recorded as having parameters.
func TestABareNumberCountsAsParameters(t *testing.T) {
	for _, c := range []struct {
		p    any
		want bool
	}{{nil, false}, {map[string]any{}, false}, {"", false}, {12.5, true}, {[]any{1}, true}, {map[string]any{"a": 1}, true}} {
		if got := hasParams(c.p); got != c.want {
			t.Errorf("hasParams(%#v) = %v, want %v", c.p, got, c.want)
		}
	}
}

// The history was copied out as a script with its parameters in their short
// form, "lat=53.1 lon=-4", which no verb takes.
func TestACommandKeepsWhatWouldRunItAgain(t *testing.T) {
	if got := string(journalCall(map[string]any{"name": "Extra", "lat": 53.1})); got != `{"lat":53.1,"name":"Extra"}` {
		t.Errorf("kept %s", got)
	}
	if got := string(journalCall(12.5)); got != "12.5" {
		t.Errorf("a bare number kept as %s", got)
	}
	if journalCall(nil) != nil || journalCall(make([]int, journalCallMax)) != nil {
		t.Error("kept nothing at all, or something too big")
	}
}

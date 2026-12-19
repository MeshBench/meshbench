package main

import "testing"

func TestPartKindTakesEitherVocabulary(t *testing.T) {
	for in, want := range map[string]string{
		"": "r", "repeater": "r", "simple-repeater": "r", "simple_repeater": "r",
		"companion": "c", "companion_radio": "c", "room-server": "s", "Room_Server": "s",
		"simple_room_server": "s", "observer": "o", "sdr-observer": "o",
	} {
		if got, ok := partKind(in); !ok || got != want {
			t.Errorf("%q: %q %v, want %q", in, got, ok, want)
		}
	}
	if _, ok := partKind("toaster"); ok {
		t.Error("a toaster was accepted")
	}
}

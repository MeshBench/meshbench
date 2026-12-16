package firmware

import (
	"runtime"
	"testing"
)

func TestNewestOfficialTakesTheHighestReleasePerRole(t *testing.T) {
	img := func(role, version string) NativeImage {
		return NativeImage{Role: role, Version: version, OS: runtime.GOOS, Arch: runtime.GOARCH}
	}
	got := NewestOfficial([]NativeImage{
		img("simple_repeater", "repeater-v1.9.0"),
		img("simple_repeater", "repeater-v1.18.0"),
		img("simple_repeater", "repeater-v1.17.1"),
		img("simple_repeater", "main"),
		img("companion_radio", "companion-v1.17.1"),
		img("companion_radio", "dev"),
		{Role: "simple_room_server", Version: "room-server-v9.0.0", OS: "plan9", Arch: "mips"},
	})
	want := map[string]string{"simple_repeater": "repeater-v1.18.0", "companion_radio": "companion-v1.17.1"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: got %q, want %q", k, got[k], v)
		}
	}
}

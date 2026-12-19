package firmware

import (
	"reflect"
	"testing"
)

func TestReleaseAliases(t *testing.T) {
	for _, c := range []struct {
		role, version string
		want          []string
	}{
		{"simple_repeater", "v1.9.0", []string{"v1.9.0", "repeater-v1.9.0"}},
		{"simple_repeater", "repeater-v1.9.0", []string{"repeater-v1.9.0", "v1.9.0"}},
		{"companion_radio_usb", "v1.19.0", []string{"v1.19.0", "companion-v1.19.0"}},
		{"simple_room_server", "room-server-v1.17.1", []string{"room-server-v1.17.1", "v1.17.1"}},
		{"simple_repeater", "main", []string{"main"}},
		{"simple_repeater", "mc-dev", []string{"mc-dev"}},
	} {
		if got := ReleaseAliases(c.role, c.version); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s %s: %q, want %q", c.role, c.version, got, c.want)
		}
	}
}

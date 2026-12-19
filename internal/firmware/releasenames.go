package firmware

import (
	"regexp"
	"strings"
)

// MeshCore names one release two ways. Its tags carry the role -
// repeater-v1.19.0, companion-v1.19.0, room-server-v1.17.1 - and the native
// builds here are filed under those. The board images a flasher lists go by
// the bare version, v1.19.0. Somebody asking for one name where the other is
// filed used to be refused, and nothing said the other spelling existed.

// releaseTagPrefix is each application's prefix in MeshCore's release tags.
var releaseTagPrefix = map[string]string{
	"simple_repeater":     "repeater-",
	"companion_radio":     "companion-",
	"companion_radio_usb": "companion-",
	"companion_radio_ble": "companion-",
	"simple_room_server":  "room-server-",
}

var bareRelease = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

// ReleaseAliases is version, then the same release under its other spelling
// for role, where it has one: v1.9.0 and repeater-v1.9.0 name one release of
// a repeater. A version that is not a release - main, dev, a label somebody
// chose - has no other name.
func ReleaseAliases(role, version string) []string {
	out := []string{version}
	prefix := releaseTagPrefix[role]
	switch {
	case bareRelease.MatchString(version) && prefix != "":
		out = append(out, prefix+version)
	case prefix != "" && strings.HasPrefix(version, prefix) && bareRelease.MatchString(strings.TrimPrefix(version, prefix)):
		out = append(out, strings.TrimPrefix(version, prefix))
	default:
		// The prefix of another role's tag, stripped, still names the bare
		// release: room-server-v1.17.1 asked for a board image is v1.17.1.
		for _, p := range releaseTagPrefix {
			if rest := strings.TrimPrefix(version, p); rest != version && bareRelease.MatchString(rest) {
				out = append(out, rest)
				break
			}
		}
	}
	return out
}

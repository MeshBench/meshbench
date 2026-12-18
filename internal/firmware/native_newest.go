package firmware

import (
	"regexp"
	"strconv"
)

// officialTag is how meshcore-native names a release of one role:
// repeater-v1.18.0, companion-v1.18.0, room-server-v1.18.0. main, dev and a
// build somebody imported are not releases, so they are never the default.
var officialTag = regexp.MustCompile(`^[a-z-]+-v(\d+)\.(\d+)\.(\d+)$`)

// NewestOfficial is the newest released meshcore-native build of each role
// built for this machine, by version number: v1.18.0 over v1.9.0, which a
// string order gets backwards.
func NewestOfficial(imgs []NativeImage) map[string]string {
	out := map[string]string{}
	best := map[string][3]int{}
	for _, img := range imgs {
		if !img.ForThisMachine() {
			continue
		}
		m := officialTag.FindStringSubmatch(img.Version)
		if m == nil {
			continue
		}
		var v [3]int
		for i := range v {
			v[i], _ = strconv.Atoi(m[i+1])
		}
		if seen, ok := best[img.Role]; ok && !newer(v, seen) {
			continue
		}
		best[img.Role] = v
		out[img.Role] = img.Version
	}
	return out
}

func newer(a, b [3]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

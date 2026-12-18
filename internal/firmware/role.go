package firmware

// shortRoles is what the published release assets and the web flashers call
// MeshCore's applications, against the names every build here is keyed on.
var shortRoles = map[string]string{
	"repeater":    "simple_repeater",
	"room_server": "simple_room_server",
	"room-server": "simple_room_server",
	"companion":   "companion_radio",
}

// CanonicalRole is a role as the builds here are keyed: a short name the
// release assets use becomes the application it names, and anything else is
// returned as given.
//
// Applied wherever a role comes in - a verb's parameter, a file in the cache -
// because a short name kept as typed matched no build. A repeater pinned as
// "repeater" at v1.19.0 named a build nothing had, and said nothing until the
// run refused to start for want of the simple_repeater build sitting on disk.
func CanonicalRole(role string) string {
	if r, ok := shortRoles[role]; ok {
		return r
	}
	return role
}

// IsShortRole reports whether a role is one of the short names CanonicalRole
// turns into an application's.
func IsShortRole(role string) bool {
	_, ok := shortRoles[role]
	return ok
}

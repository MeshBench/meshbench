// Package sources lists firmware from the places that publish it - MeshCore's
// own releases, forks, web-flasher manifests, a folder of builds on this
// computer - as builds that each know their device, their role and whether
// they can run here.
package sources

// Runs is how a build can run on this computer.
type Runs string

const (
	// RunsEmulated is a whole flash image for a board MeshBench emulates.
	RunsEmulated Runs = "emulated"
	// RunsHere is a build for this computer itself.
	RunsHere Runs = "this computer"
	// RunsFlashOnly is a real build that only real hardware can run; Why says
	// what stands in the way.
	RunsFlashOnly Runs = "flash only"
)

// Build is one firmware file a source offers.
type Build struct {
	Source string `json:"source"`
	// Board is the name as published; Device is the board profile it was
	// matched to, empty when MeshBench has none.
	Board  string `json:"board"`
	Device string `json:"device"`
	// Role is the application: simple_repeater, companion_radio,
	// simple_room_server, sensor. Variant is what the name adds to it - usb or
	// ble for a companion, ota, bridge_espnow, observer.
	Role    string `json:"role"`
	Variant string `json:"variant,omitempty"`
	Version string `json:"version"`
	// Tag is the release a build for this computer came from. Those are tagged
	// one role at a time, repeater-v1.19.0, and the library files them so.
	Tag string `json:"tag,omitempty"`
	// Released is the release's date, YYYY-MM-DD, and Pre marks a
	// pre-release.
	Released string `json:"released,omitempty"`
	Pre      bool   `json:"pre,omitempty"`
	File     string `json:"file"`
	URL      string `json:"url,omitempty"`
	// Path is where the file is on this computer, for a build from a folder
	// or one already fetched.
	Path   string `json:"path,omitempty"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256,omitempty"`
	Format string `json:"format"`
	Merged bool   `json:"merged,omitempty"`
	// Bootloader is the package that has to be on the board first, for a
	// build that does not run behind the maker's bootloader.
	Bootloader *Asset `json:"bootloader,omitempty"`
	// Needs is what somebody said every build of this program has to have.
	Needs Need   `json:"-"`
	Runs  Runs   `json:"runs"`
	Why   string `json:"why,omitempty"`
	// Called is the published name, where somebody said which board it is. Two
	// names can be matched to one board, and their builds are still two.
	Called string `json:"called,omitempty"`
	// ownBoot is a build its publisher installs behind a bootloader of its own.
	ownBoot bool
	// unread is a file that did not say what program it is.
	unread bool
}

// Label is what the library knows a fetched build by and what a node pins:
// the version, with the source's name in front when it is not MeshCore's own
// or MeshCore built for this computer, so a fork's v1.19.0 is never mistaken
// for the release.
func (b Build) Label() string {
	if b.Runs == RunsHere && b.Tag != "" && b.Source == Native {
		return b.Tag
	}
	if b.Source == Official || b.Source == Native || b.Source == "" {
		if b.Called != "" {
			return b.Called + "-" + b.Version
		}
		return b.Version
	}
	if b.Called != "" {
		return b.Source + "-" + b.Called + "-" + b.Version
	}
	return b.Source + "-" + b.Version
}

// LibraryRole is the role a build is filed under: with its variant, which is
// either a different program on the same board or, for usb and ble, how the
// same program reaches its client. The transport has to stay in the name: it
// is what tells the runner to wire a board's Bluetooth, and the catalogue of
// MeshCore's own releases files them the same way.
func (b Build) LibraryRole() string {
	if b.Variant == "" {
		return b.Role
	}
	return b.Role + "_" + b.Variant
}

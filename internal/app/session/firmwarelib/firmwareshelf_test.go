package firmwarelib

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/sources"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

func hostBuild(version, tag, released string, pre bool) shelfBuild {
	b := sources.Build{Source: sources.Native, Role: "simple_repeater", Version: version, Tag: tag, Released: released, Pre: pre, Runs: sources.RunsHere}
	return shelfBuild{Build: b, device: hostDevice, label: b.Label(), fetch: map[string]any{"verb": "firmware.source.fetch"}}
}

// A build for this computer is one build whether the source or the library
// names it. Its label was the bare version, so the one already here was
// offered for download again.
func TestAHostBuildsLabelIsWhatTheLibraryFilesItAs(t *testing.T) {
	if got := hostBuild("v1.19.0", "repeater-v1.19.0", "", false).label; got != "repeater-v1.19.0" {
		t.Errorf("label %q, want repeater-v1.19.0", got)
	}
}

func TestALibraryRowNamesItsPublisherOrIsYours(t *testing.T) {
	for _, c := range []struct {
		row       state.FirmwareRow
		published bool
		source    string
		variant   string
	}{
		{state.FirmwareRow{Role: "simple_repeater", Version: "repeater-v1.17.1", OnDisk: true}, false, sources.Native, ""},
		{state.FirmwareRow{Role: "simple_repeater", Version: "main", OnDisk: true}, false, ownSource, ""},
		// Nobody's own: it is not here, and there to download.
		{state.FirmwareRow{Role: "simple_repeater", Version: "main"}, true, sources.Native, ""},
		{state.FirmwareRow{Role: "companion_radio_ble", Version: "v1.19.0", Board: "Heltec_v3"}, true, sources.Official, "ble"},
		{state.FirmwareRow{Role: "companion_radio_usb", Version: "mt1", Board: "Heltec_v3", OnDisk: true}, false, ownSource, "usb"},
	} {
		b := libraryBuild(c.row, c.published)
		if b.Source != c.source || b.Variant != c.variant || b.label != c.row.Version {
			t.Errorf("%s %s: source %q variant %q label %q", c.row.Role, c.row.Version, b.Source, b.Variant, b.label)
		}
	}
}

// Nodes sharing a build are one group, behind only when their own publisher
// has a later release; a pre-release and somebody's own build put nobody
// behind.
func TestTheFleetSaysWhichNodesAreBehind(t *testing.T) {
	all := []shelfBuild{
		hostBuild("v1.17.1", "repeater-v1.17.1", "2026-08-14", false),
		hostBuild("v1.20.0-rc1", "repeater-v1.20.0-rc1", "2026-12-20", true),
		hostBuild("v1.19.0", "repeater-v1.19.0", "2026-12-16", false),
		libraryBuild(state.FirmwareRow{Role: "simple_repeater", Version: "main", OnDisk: true}, false),
	}
	node := func(name, version string) scenario.Node {
		return scenario.Node{Name: name, Kind: scenario.SimpleRepeater, Firmware: scenario.FirmwareRef{Version: version}}
	}
	nodes := []scenario.Node{node("a", "main"), node("b", "repeater-v1.17.1"), node("c", "repeater-v1.17.1"), node("d", "repeater-v1.19.0")}
	installed := []firmware.Installed{
		{Role: "simple_repeater", Version: "repeater-v1.17.1"}, {Role: "simple_repeater", Version: "main"},
		// The right version for a board starts no node on this computer.
		{Role: "simple_repeater", Version: "repeater-v1.19.0", Board: "Heltec_v3"},
	}
	got := map[string]map[string]any{}
	for _, g := range fleetGroups(nodes, all, map[string]bool{sources.Native: true}, installed) {
		got[g["version"].(string)] = g
	}
	behind := got["repeater-v1.17.1"]
	if n := behind["nodes"].([]string); len(n) != 2 || behind["on_disk"] != true {
		t.Errorf("the v1.17.1 group: %v", behind)
	}
	if newer, _ := behind["newer"].(map[string]any); newer["version"] != "repeater-v1.19.0" {
		t.Errorf("newer than v1.17.1: %v", behind["newer"])
	}
	for _, v := range []string{"main", "repeater-v1.19.0"} {
		if got[v]["newer"] != nil {
			t.Errorf("%s is said to be behind %v", v, got[v]["newer"])
		}
	}
	if g := got["repeater-v1.19.0"]; g["on_disk"] != false || g["fetch"] == nil {
		t.Errorf("a build not here says so and how to fetch it: %v", g)
	}
}

// A node given the Bluetooth companion is on that build, not on the USB one of
// the same release: it is here when that one is, and fetched as that one.
func TestTheFleetKnowsANodesTransport(t *testing.T) {
	image := func(variant string) shelfBuild {
		b := sources.Build{Source: sources.Official, Device: "Heltec_v3", Role: "companion_radio", Variant: variant, Version: "v1.19.0"}
		return shelfBuild{Build: b, device: "Heltec_v3", label: "v1.19.0", fetch: map[string]any{"file": variant}}
	}
	all := []shelfBuild{image("usb"), image("ble")}
	nodes := []scenario.Node{{Name: "a", Kind: scenario.Companion, Firmware: scenario.FirmwareRef{Version: "v1.19.0", Board: "Heltec_v3", Role: scenario.RoleCompanionRadioBLE}}}
	group := func(role string) map[string]any {
		return fleetGroups(nodes, all, nil, []firmware.Installed{{Role: role, Version: "v1.19.0", Board: "Heltec_v3"}})[0]
	}
	if g := group("companion_radio_ble"); g["on_disk"] != true || g["app"] != "companion_radio" || g["variant"] != "ble" {
		t.Errorf("with the Bluetooth build here: %v", g)
	}
	g := group("companion_radio_usb")
	if f, _ := g["fetch"].(map[string]any); g["on_disk"] != false || f["file"] != "ble" {
		t.Errorf("with only the USB build here: %v", g)
	}
}

func TestLinesPutRepeatersFirstAndYourOwnLast(t *testing.T) {
	mk := func(source, role, version string) shelfBuild {
		return shelfBuild{Build: sources.Build{Source: source, Role: role, Version: version}, device: "Heltec_v3", label: version}
	}
	all := []shelfBuild{mk(ownSource, "simple_repeater", "mine"), mk("fork", "simple_repeater", "v2"), mk(sources.Official, "companion_radio", "v1.19.0"),
		mk(sources.Official, "simple_repeater", "v1.9.0"), mk(sources.Official, "simple_repeater", "v1.19.0")}
	lines := shelfLines(all, "Heltec_v3", map[string]int{sources.Official: 0, "fork": 1})
	var got []string
	for _, l := range lines {
		got = append(got, l.source+" "+l.role)
	}
	want := []string{sources.Official + " simple_repeater", "fork simple_repeater", ownSource + " simple_repeater", sources.Official + " companion_radio"}
	for i := range want {
		if i >= len(got) || got[i] != want[i] {
			t.Fatalf("lines %v, want %v", got, want)
		}
	}
	if v := lines[0].builds[0].Version; v != "v1.19.0" {
		t.Errorf("newest first is %s, want v1.19.0", v)
	}
}

func TestTheShelfFiltersBySourceRoleConnectionAndDisk(t *testing.T) {
	mk := func(source, role, variant string, here bool) shelfBuild {
		return shelfBuild{Build: sources.Build{Source: source, Role: role, Variant: variant}, onDisk: here}
	}
	all := []shelfBuild{mk("meshcore", "simple_repeater", "", true), mk("meshcore", "companion_radio", "ble", false),
		mk("fork", "companion_radio", "ble_ps", true), mk("fork", "companion_radio", "usb", false), mk("fork", "sensor", "", false), mk("zephcore", "observer", "", false)}
	for _, c := range []struct {
		p    map[string]any
		want int
	}{
		{nil, 6}, {map[string]any{"role": "other"}, 2}, {map[string]any{"source": "fork"}, 3}, {map[string]any{"role": "companion"}, 3}, {map[string]any{"variant": "ble"}, 2},
		{map[string]any{"on_disk": true}, 2}, {map[string]any{"source": "fork", "variant": "ble", "on_disk": true}, 1}, {map[string]any{"variant": "bl"}, 0},
	} {
		if got := len(filterOf(c.p).of(all)); got != c.want {
			t.Errorf("%v leaves %d builds, want %d", c.p, got, c.want)
		}
	}
}

func TestAReleasesUpdateFileIsNotListedBesideItsWholeImage(t *testing.T) {
	mk := func(version string, runs sources.Runs) shelfBuild {
		return shelfBuild{Build: sources.Build{Version: version, Runs: runs}, label: version}
	}
	got := wholeOnly([]shelfBuild{mk("v2", sources.RunsEmulated), mk("v2", sources.RunsFlashOnly), mk("v1", sources.RunsFlashOnly)})
	if len(got) != 2 || got[0].Runs != sources.RunsEmulated || got[1].Version != "v1" {
		t.Errorf("left %+v", got)
	}
}

// On a computer that has asked nobody, the only build here is not the newest
// one there is, whatever is asked: the shelf, the network or a node's choices.
func TestNothingIsTheNewestBeforeItsPublisherIsRead(t *testing.T) {
	b := shelfBuild{Build: sources.Build{Source: sources.Native, Version: "repeater-v1.17.1"}, label: "repeater-v1.17.1", device: hostDevice}
	l := shelfLine{source: sources.Native, role: "simple_repeater", builds: []shelfBuild{b}}
	for _, read := range []bool{false, true} {
		row := lineRow(l, "MeshCore", read)["builds"].([]map[string]any)[0]
		if row["newest"] != read {
			t.Errorf("publisher read %v, and the shelf says newest %v", read, row["newest"])
		}
		lib := []state.FirmwareRow{{Version: "repeater-v1.17.1", Role: "simple_repeater", OnDisk: true}}
		if got := hostChoices(lib, "simple_repeater", "", read)[0]["newest"]; got != read {
			t.Errorf("publisher read %v, and the choices say newest %v", read, got)
		}
	}
}

package sources

import (
	"strings"
	"testing"
)

const row = `<file><a href="https://maker.example/fw/ota/BOARD/stable/0.9.5/FILE">FILE</a>ROLE <fmeta>1.5 MiB <code hash><span>` +
	`91eea76b47bdff7bb13c3183db26fa731487bf6a20895bc56d95587f29952698</span></code></fmeta></file>`

func listed(board, file, role string) string {
	return strings.NewReplacer("BOARD", board, "FILE", file, "ROLE", role).Replace(row)
}

// A publisher's page says the board and version in each address, and the
// program beside the link where a board has more than one.
func TestAPageOfDownloadsBecomesBuilds(t *testing.T) {
	html := listed("t-deck", "t-deck-0.9.5.bin", "") +
		listed("heltec-v3", "heltec-v3-room-0.9.5.bin", " <build>room server</build>") +
		listed("xiao-nrf52-repeater", "xiao-nrf52-repeater-companion-0.9.5.zip", " <build>companion</build>") +
		listed("sensecap-solar", "sensecap-solar-0.9.5.zip", "") +
		listed("t-deck-max", "t-deck-max-0.9.5.bin", "") +
		strings.Replace(listed("t-deck", "t-deck-0.9.6.bin", ""), "maker.example", "elsewhere.example", 1) +
		strings.ReplaceAll(listed("bootloader", "fleet_bootloader_legacy.zip", ""), "/bootloader/stable/0.9.5/", "/bootloader/fleet/5/") +
		`<a href="https://maker.example/fw/ota/t-deck/stable/0.9.4/t-deck-0.9.4.bin">no checksum</a>`
	bs := Builds(Source{ID: "mesh-rs"}, readPage("https://maker.example/fw/firmware.html", html))
	want := []struct {
		device, role string
		runs         Runs
	}{
		{"LilyGo_TDeck", "companion_radio", RunsFlashOnly},
		{"Heltec_v3", "simple_room_server", RunsEmulated},
		{"Xiao_nrf52", "companion_radio", RunsEmulated},
		{"SenseCap_Solar", "simple_repeater", RunsEmulated},
		{"", "companion_radio", RunsFlashOnly},
	}
	if len(bs) != len(want) {
		t.Fatalf("read %d builds, want %d: %+v", len(bs), len(want), bs)
	}
	for i, w := range want {
		b := bs[i]
		if b.Device != w.device || b.Role != w.role || b.Runs != w.runs {
			t.Errorf("%s is %s %s, %s; want %+v", b.File, b.Device, b.Role, b.Runs, w)
		}
		if own := b.Bootloader != nil; own != strings.HasSuffix(b.File, ".zip") {
			t.Errorf("%s brings a bootloader: %v", b.File, own)
		}
		if b.Label() != "mesh-rs-0.9.5" || len(b.SHA256) != 64 || b.Bytes != 3<<19 {
			t.Errorf("%s: label %s, checksum %q, %d bytes", b.File, b.Label(), b.SHA256, b.Bytes)
		}
	}
}

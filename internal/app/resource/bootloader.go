// A board's own bootloader, fetched from its maker at runtime.
//
// An nRF52 board boots without one: MeshCore's .uf2 sits above the SoftDevice
// and the MBR jumps straight to it. What the bootloader adds is the board's
// other way in. It is what takes an update over Bluetooth, the way a phone's
// DFU app sends one, so a board that should be updated over the air boots
// through it. A file that is the whole factory image brings the SoftDevice the
// board ships with, and that is the one laid; one that is only the bootloader
// is paired with Nordic's download.
package resource

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/MeshBench/meshbench/internal/diag/plain"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// BootloaderKind is its row group.
const BootloaderKind Kind = "bootloader"

// bootloaderFile is one file of a release, pinned by its digest.
type bootloaderFile struct {
	URL, Name, SHA256 string
}

// bootloaderRelease is one board's bootloader. Name is the board, as the
// board catalogue spells it, so the emulator finds it by the board it boots.
type bootloaderRelease struct {
	Name, Version string
	Hex, Licence  bootloaderFile
	Bytes         int64
}

// rakWisBlock is RAK's repository at the commit these digests were taken from,
// rather than at a branch that can move under them.
const rakWisBlock = "https://raw.githubusercontent.com/RAKWireless/WisBlock/" +
	"d3da249c0e4df56fb972021cf6e99239f27857bf/bootloader/RAK4630/Latest/"

var bootloaders = []bootloaderRelease{{
	Name: "RAK_4631", Version: "0.4.4",
	Hex: bootloaderFile{
		URL:    rakWisBlock + "wiscore_rak4631_board_bootloader-0.4.4_s140_6.1.1.hex",
		Name:   "wiscore_rak4631_board_bootloader-0.4.4_s140_6.1.1.hex",
		SHA256: "e19bad05e2be9fbdd4f4ec564eb1ff605d495ffe42eb90410e5162792e1ca5bd",
	},
	Licence: bootloaderFile{
		URL:    rakWisBlock + "WisCore_RAK4631_Bootloader/LICENSE",
		Name:   "LICENSE",
		SHA256: "f60436644e066301d4c2e8f1f0674a157b1f60e4fd5586717b99dde255cc18cd",
	},
	Bytes: 509804,
}, {
	// Heltec's build for its HT-n5262 module, the T114's. Its USB device
	// descriptor says 239A:0071, which is what the T114 enumerates as in
	// DFU mode, whatever MeshCore's board file copied from Adafruit's.
	Name: "Heltec_t114", Version: "0.9.0",
	Hex: bootloaderFile{
		URL:    heltecNRF52 + "bootloader/HT-n5262/HT-n5262_bootloader-0.9.0_s140_6.1.1.hex",
		Name:   "HT-n5262_bootloader-0.9.0_s140_6.1.1.hex",
		SHA256: "b0eb140afac57633208ace8a98908e8c90149a38c1b0b62cf65e0ec48acea1b7",
	},
	Licence: bootloaderFile{
		URL:    heltecNRF52 + "LICENSE",
		Name:   "LICENSE",
		SHA256: "3972dc9744f6499f0f9b2dbf76696f2ae7ad8af9b23dde66d6af86c9dfb36986",
	},
	Bytes: 521772 + 35149,
}, xiaoBootloader("Xiao_nrf52"),
	// The Solar Node P1 is built on the XIAO nRF52840 Plus, and Seeed's own
	// page for it flashes the XIAO nRF52840 BLE bootloader.
	xiaoBootloader("SenseCap_Solar"),
}

// heltecNRF52 and adafruitBootloader are the two repositories at the commit
// and the tag these digests were taken from.
const (
	heltecNRF52 = "https://raw.githubusercontent.com/HelTecAutomation/Heltec_nRF52/" +
		"b69d5fb6cc497555047467a36e7a256aa1b6bd56/"
	adafruitBootloader = "https://github.com/adafruit/Adafruit_nRF52_Bootloader/"
)

// xiaoBootloader is Adafruit's build for Seeed's XIAO nRF52840, USB id
// 2886:0044, for a board built on that module.
func xiaoBootloader(board string) bootloaderRelease {
	return bootloaderRelease{
		Name: board, Version: "0.11.0",
		Hex: bootloaderFile{
			URL:    adafruitBootloader + "releases/download/0.11.0/xiao_nrf52840_ble_bootloader-0.11.0_s140_7.3.0.hex",
			Name:   "xiao_nrf52840_ble_bootloader-0.11.0_s140_7.3.0.hex",
			SHA256: "441b91b78c5fffa1d0c1ba85bba70138cb7d2f49e6b0abdcb4e8c32446de338c",
		},
		Licence: bootloaderFile{
			URL:    "https://raw.githubusercontent.com/adafruit/Adafruit_nRF52_Bootloader/0.11.0/LICENSE",
			Name:   "LICENSE",
			SHA256: "f60436644e066301d4c2e8f1f0674a157b1f60e4fd5586717b99dde255cc18cd",
		},
		Bytes: 518272 + 1076,
	}
}

// Bootloader provides the board bootloader rows.
type Bootloader struct {
	CacheDir string
	HTTP     interface {
		Do(*http.Request) (*http.Response, error)
	}
}

func (b *Bootloader) Kind() Kind { return BootloaderKind }

func (b *Bootloader) dir(r bootloaderRelease) string {
	return filepath.Join(b.CacheDir, "bootloader", r.Name+"-"+r.Version)
}

func (b *Bootloader) release(name, version string) (bootloaderRelease, bool) {
	for _, r := range bootloaders {
		if r.Name == name && (version == "" || r.Version == version) {
			return r, true
		}
	}
	return bootloaderRelease{}, false
}

func (b *Bootloader) List(_ context.Context) ([]Row, error) {
	out := make([]Row, 0, len(bootloaders))
	for _, r := range bootloaders {
		row := Row{
			Kind: BootloaderKind, Name: r.Name, Version: r.Version,
			Bytes: r.Bytes, Estimated: true, State: Available, Fetchable: true,
			Why: r.Name + " boards boot through it, and it is what takes an " +
				"update over Bluetooth; without it they boot straight into MeshCore",
		}
		if fi, err := os.Stat(filepath.Join(b.dir(r), r.Hex.Name)); err == nil {
			row.State, row.Path, row.Bytes, row.Estimated = OnDisk, b.dir(r), fi.Size(), false
			_, err := os.Stat(filepath.Join(b.dir(r), r.Licence.Name))
			row.Licensed = err == nil
		}
		out = append(out, row)
	}
	return out, nil
}

func (b *Bootloader) Remove(_ context.Context, row Row) error {
	r, ok := b.release(row.Name, row.Version)
	if !ok {
		return fmt.Errorf("resource: no bootloader for %s %s", row.Name, row.Version)
	}
	return os.RemoveAll(b.dir(r))
}

// Licence is the bootloader's own licence, once fetched.
func (b *Bootloader) Licence(name, version string) string {
	r, ok := b.release(name, version)
	if !ok {
		return ""
	}
	t, err := os.ReadFile(filepath.Join(b.dir(r), r.Licence.Name))
	if err != nil {
		return ""
	}
	return string(t)
}

// Fetch downloads a board's bootloader and its licence, checking both.
func (b *Bootloader) Fetch(ctx context.Context, name, version string,
	progress func(done, total int64)) error {
	r, ok := b.release(name, version)
	if !ok {
		return fmt.Errorf("resource: no bootloader for %s %s is known", name, version)
	}
	if b.CacheDir == "" {
		return fmt.Errorf("resource: no cache directory to put a bootloader in")
	}
	files := make(map[string][]byte, 2)
	for _, f := range []bootloaderFile{r.Hex, r.Licence} {
		body, err := b.get(ctx, f, progress)
		if err != nil {
			return err
		}
		files[f.Name] = body
	}
	if err := os.MkdirAll(b.dir(r), 0o755); err != nil {
		return err
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(b.dir(r), name), body, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func (b *Bootloader) get(ctx context.Context, f bootloaderFile,
	progress func(done, total int64)) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.URL, nil)
	if err != nil {
		return nil, err
	}
	client := b.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("resource: fetching %s: %w", f.Name, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if err := plain.Refused(resp); err != nil {
		return nil, fmt.Errorf("fetching %s: %w", f.Name, err)
	}
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, &countingReader{
		r: resp.Body, total: resp.ContentLength, report: progress,
	}); err != nil {
		return nil, fmt.Errorf("resource: reading %s: %w", f.Name, err)
	}
	if got := sha256.Sum256(buf.Bytes()); hex.EncodeToString(got[:]) != f.SHA256 {
		return nil, fmt.Errorf("resource: %s is not the file this was written against - refusing to keep it", f.Name)
	}
	return buf.Bytes(), nil
}

// KnowsBootloader says whether a bootloader can be fetched for a board.
func KnowsBootloader(board string) bool {
	for _, r := range bootloaders {
		if r.Name == board {
			return true
		}
	}
	return false
}

package emulated

import (
	"archive/zip"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
)

// updateManifest is the part of a Nordic update package's manifest.json that
// names the application it carries.
type updateManifest struct {
	Manifest struct {
		Application *struct {
			Bin string `json:"bin_file"`
		} `json:"application"`
	} `json:"manifest"`
}

// WriteUpdateApplication writes the application in an nRF52 update package to
// file as a UF2. A package says which SoftDevice its application needs and
// never where it goes, so the address is read from the application: it starts
// where a SoftDevice ends, and its reset vector points into its first pages.
func WriteUpdateApplication(pkg, file string) error {
	z, err := zip.OpenReader(pkg)
	if err != nil {
		return fmt.Errorf("the update package cannot be opened: %w", err)
	}
	defer func() { _ = z.Close() }()
	raw, err := packed(&z.Reader, "manifest.json")
	if err != nil {
		return err
	}
	var m updateManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return fmt.Errorf("the update package's manifest cannot be read: %w", err)
	}
	if m.Manifest.Application == nil {
		return fmt.Errorf("the update package carries no application")
	}
	app, err := packed(&z.Reader, m.Manifest.Application.Bin)
	if err != nil {
		return err
	}
	base, ok := applicationBase(app)
	if !ok {
		return fmt.Errorf("the application in the update package does not start after a SoftDevice MeshBench knows")
	}
	return WriteUF2(file, base, app)
}

// applicationBase is where an application was linked to start. S140 6 ends at
// 0x26000 and S140 7 at 0x27000. An application's startup code follows its
// vector table, which is within the first page.
func applicationBase(app []byte) (uint32, bool) {
	if len(app) < 8 {
		return 0, false
	}
	base := binary.LittleEndian.Uint32(app[4:]) &^ 0xFFF
	return base, base == 0x26000 || base == 0x27000
}

// packed is one file out of a package, no larger than the flash it is for.
func packed(z *zip.Reader, name string) ([]byte, error) {
	for _, e := range z.File {
		if e.Name != name {
			continue
		}
		r, err := e.Open()
		if err != nil {
			return nil, err
		}
		defer func() { _ = r.Close() }()
		b, err := io.ReadAll(io.LimitReader(r, nrf52BoardEnd+1))
		if err == nil && len(b) > nrf52BoardEnd {
			err = fmt.Errorf("%s in the update package is larger than the board's flash", name)
		}
		return b, err
	}
	return nil, fmt.Errorf("the update package has no %s", name)
}

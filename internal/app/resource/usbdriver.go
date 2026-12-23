package resource

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/MeshBench/meshbench/internal/mesh/companion/usbip"
)

// The driver Windows plugs a virtual board in with.
//
// Linux carries its own and a Mac has none to offer, so this is a row on
// Windows alone. It is an installer rather than a file MeshBench reads:
// fetching it puts it in the cache, and installing it is the person's to
// agree to, in the installer's own window, because it is a driver.

// DriverKind is its row group.
const DriverKind Kind = "driver"

// usbDriver is usbip-win2, pinned to the release boards were plugged in with.
var usbDriver = struct {
	Name, Version      string
	Installer, Licence bootloaderFile
	Bytes              int64
}{
	Name: "usbip-win2", Version: "0.9.8.1",
	Installer: bootloaderFile{
		URL:    "https://github.com/vadimgrn/usbip-win2/releases/download/v.0.9.8.1/USBip-0.9.8.1-x64.exe",
		Name:   "USBip-0.9.8.1-x64.exe",
		SHA256: "38cad6d4432b52d5bb9409d9ad03b72fdffc4ada4cd3a48fbeca1a2752a8518a",
	},
	Licence: bootloaderFile{
		URL:    "https://raw.githubusercontent.com/vadimgrn/usbip-win2/55e1fa7f0c2157017b02dc1f3236e98169a535e4/LICENSE.txt",
		Name:   "LICENSE.txt",
		SHA256: "723572b1487231edcc3a2594da30961c693da7a0d7b676ca718fe3391920b8ca",
	},
	Bytes: 26083632,
}

// USBDriver provides the one driver row.
type USBDriver struct {
	CacheDir string
	HTTP     HTTPDoer
	// OS is the platform the row is for, this one's when empty, and Installed
	// where the driver's own command is.
	OS        string
	Installed func() (string, bool)
}

func (d *USBDriver) Kind() Kind { return DriverKind }

func (d *USBDriver) dir() string {
	return filepath.Join(d.CacheDir, "driver", usbDriver.Name+"-"+usbDriver.Version)
}

// Installer is the downloaded installer, false until it has been fetched.
func (d *USBDriver) Installer() (string, bool) {
	path := filepath.Join(d.dir(), usbDriver.Installer.Name)
	_, err := os.Stat(path)
	return path, err == nil
}

func (d *USBDriver) List(_ context.Context) ([]Row, error) {
	goos := d.OS
	if goos == "" {
		goos = runtime.GOOS
	}
	if goos != "windows" {
		return nil, nil
	}
	installed := d.Installed
	if installed == nil {
		installed = usbip.Tool
	}
	row := Row{
		Kind: DriverKind, Name: usbDriver.Name, Version: usbDriver.Version,
		Bytes: usbDriver.Bytes, State: Available, Fetchable: true,
		Why: "the driver Windows needs before a virtual board can be plugged in " +
			"as a USB device; it has an installer of its own, which asks for permission",
	}
	path, fetched := d.Installer()
	if fetched {
		row.State, row.Path, row.Licensed = OnDisk, filepath.Dir(path), true
	}
	if tool, ok := installed(); ok {
		row.State, row.Path = InUse, filepath.Dir(tool)
	}
	return []Row{row}, nil
}

// Remove deletes the downloaded installer. The driver itself is Windows' to
// uninstall.
func (d *USBDriver) Remove(_ context.Context, _ Row) error { return os.RemoveAll(d.dir()) }

// Licence is the driver's own licence, once fetched.
func (d *USBDriver) Licence(_, _ string) string {
	t, err := os.ReadFile(filepath.Join(d.dir(), usbDriver.Licence.Name))
	if err != nil {
		return ""
	}
	return string(t)
}

// Fetch downloads the installer and its licence, checking both.
func (d *USBDriver) Fetch(ctx context.Context, _, _ string, progress func(done, total int64)) error {
	if d.CacheDir == "" {
		return fmt.Errorf("resource: no cache directory to put the driver in")
	}
	if err := os.MkdirAll(d.dir(), 0o755); err != nil {
		return err
	}
	// The licence first: an installer on the disk is what reads as fetched.
	for _, f := range []bootloaderFile{usbDriver.Licence, usbDriver.Installer} {
		tmp, err := Verified{URL: f.URL, SHA256: f.SHA256, Bytes: usbDriver.Bytes,
			Name: f.Name, Dir: d.dir(), HTTP: d.HTTP}.To(ctx, progress)
		if err != nil {
			return err
		}
		if err := os.Rename(tmp, filepath.Join(d.dir(), f.Name)); err != nil {
			return err
		}
	}
	return nil
}

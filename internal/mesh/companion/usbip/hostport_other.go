//go:build !windows

package usbip

import (
	"path/filepath"
	"strings"
)

// serialByID is where udev names each serial port by its device's own strings.
var serialByID = "/dev/serial/by-id"

// OnHost finds the device's serial port on this computer.
func (d *Device) OnHost() HostPort {
	found, _ := filepath.Glob(filepath.Join(serialByID, "*_"+strings.ReplaceAll(d.Serial, " ", "_")+"-*"))
	for _, link := range found {
		if to, err := filepath.EvalSymlinks(link); err == nil {
			return HostPort{Port: to}
		}
	}
	return HostPort{}
}

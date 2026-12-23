package usbip

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Tool is the usbip command on this computer, false where there is none.
//
// On Windows it is usbip-win2's, which installs into Program Files and puts
// itself on no PATH, so it is looked for where its installer leaves it.
func Tool() (string, bool) {
	return tool(runtime.GOOS, os.Getenv, exec.LookPath)
}

func tool(goos string, env func(string) string, look func(string) (string, error)) (string, bool) {
	if path, err := look("usbip"); err == nil {
		return path, true
	}
	if goos != "windows" {
		return "", false
	}
	for _, root := range []string{env("ProgramW6432"), env("ProgramFiles")} {
		if root == "" {
			continue
		}
		path := filepath.Join(root, "USBip", "usbip.exe")
		if _, err := os.Stat(path); err == nil {
			return path, true
		}
	}
	return "", false
}

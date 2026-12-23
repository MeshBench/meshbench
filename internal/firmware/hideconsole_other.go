//go:build !windows

package firmware

import "os/exec"

// Only Windows opens a terminal for a child process.
func hideConsole(*exec.Cmd) {}

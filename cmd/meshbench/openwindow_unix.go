//go:build !windows

package main

import (
	"context"
	"fmt"
	"os"
	"syscall"
)

// openWindow becomes the window, under this process's own id.
//
// A client that launched it owns that id: its interrupt is what makes the
// window close its nodes before it goes, and a kill has to reach the window
// rather than something standing in front of it.
func openWindow(_ context.Context, path string, args []string) error {
	//nolint:gosec // G204: the window installed beside this binary, with the caller's own flags
	err := syscall.Exec(path, append([]string{path}, args...), os.Environ())
	return fmt.Errorf("the MeshBench window: %w", err)
}

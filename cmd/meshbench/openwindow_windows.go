package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"github.com/MeshBench/meshbench/internal/firmware"
)

// openWindow runs the window until it is closed.
//
// Windows cannot replace a program with another, so the window is a child that
// goes when this process does: a client stops what it launched by ending it.
func openWindow(ctx context.Context, path string, args []string) error {
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	err := firmware.StartChild(cmd)
	if err == nil {
		err = cmd.Wait()
	}
	if err != nil && ctx.Err() == nil {
		return fmt.Errorf("the MeshBench window: %w", err)
	}
	return nil
}

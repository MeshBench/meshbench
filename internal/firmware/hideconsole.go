package firmware

import "os/exec"

// HideConsole keeps a helper program's terminal off the screen, and returns
// the command so it can wrap one where it is made.
//
// Windows gives a console program a window of its own when a windowed
// application starts it, so asking git for a branch name flashes a black
// rectangle over the workbench. It is for the short-lived helpers and the
// programs that outlive this one: a firmware process starts with StartChild,
// which hides the window too and ties its life to the simulator's besides.
func HideConsole(cmd *exec.Cmd) *exec.Cmd {
	hideConsole(cmd)
	return cmd
}

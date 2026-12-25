//go:build !windows

package firewall

import "errors"

// Read answers that there is nothing to ask: on Linux and macOS a firewall in
// the way is one somebody set up themselves.
func Read() State { return State{Allowed: []string{}, Blocked: []string{}} }

// Allow has nothing to change here.
func Allow() error {
	return errors.New("this computer's firewall does not decide program by program, so there is nothing to allow")
}

//go:build !linux && !darwin

package companion

import "errors"

// Windows has no pty a companion client could open as a serial port, so this
// says so rather than failing somewhere further in. The TCP transport is the
// one to use there, and it is the same Pipe underneath - a companion served
// over TCP behaves identically, it is only the address that differs.
func OpenSerial(Serial) (*PTYLink, error) {
	return nil, errors.New(
		"Windows has no virtual serial ports: connect over Wi-Fi (TCP) instead, or plug the node in over USB")
}

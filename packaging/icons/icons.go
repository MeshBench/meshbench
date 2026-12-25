// Package icons is the application's own icon, for the window to wear where
// the system does not take it from an installed launcher entry.
package icons

import _ "embed"

// PNG is the icon at 256 pixels.
//
//go:embed meshbench-256.png
var PNG []byte

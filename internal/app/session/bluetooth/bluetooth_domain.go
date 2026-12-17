// Package bluetooth holds the Bluetooth verbs - connecting the workbench to a
// board's Bluetooth the way a phone would (bluetooth.connect), what each
// connection is doing (bluetooth.state), and ending one
// (bluetooth.disconnect). Split out of internal/app/session; it reaches the
// running Sim through the accessors session exports.
package bluetooth

import "github.com/MeshBench/meshbench/internal/app/session"

func init() { session.RegisterDomain(registerBluetooth) }

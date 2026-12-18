// Package wifi holds the Wi-Fi verbs - what each running ESP32 board's own
// Wi-Fi is doing and where it is reached from this computer (wifi.state), and
// whether the board's own connections go out through this computer (wifi.set).
// Split out of internal/app/session; it reaches the running Sim through the
// accessors session exports.
package wifi

import "github.com/MeshBench/meshbench/internal/app/session"

func init() {
	session.RegisterDomain(registerWiFi)
	session.RegisterDomain(registerWiFiSet)
}

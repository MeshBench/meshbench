package renode

import "fmt"

// airBase is a free address for the air bridge, beside the inputs: it has
// no registers a firmware reads, but Renode places every model on the bus.
const airBase = 0x4F001000

// Air connects the board's 2.4 GHz radio to the workbench on loopback, which
// plays the phone or DFU tool at the other end of its Bluetooth link. Port
// zero leaves the radio talking to nobody, which is what a board without a
// Bluetooth build, or without anybody to talk to, has.
func Air(port int) string {
	if port == 0 {
		return ""
	}
	return fmt.Sprintf(`
bleair: Wireless.MeshBenchBleAir @ sysbus 0x%X
    port: %d
    radio: radio
`, airBase, port)
}

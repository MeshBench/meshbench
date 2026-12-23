package session

import "github.com/MeshBench/meshbench/internal/world/scenario"

// SweepArm is the firmware one configuration puts under test, in core because
// provisioning reads it as well as the experiment.
type SweepArm struct {
	// RepeaterVersion and CompanionVersion put a firmware build under test.
	//
	// Empty leaves the scenario's own pin alone.
	RepeaterVersion  string
	CompanionVersion string
}

// WithFirmware returns the node with this arm's build pinned, by role.
func WithFirmware(n scenario.Node, arm SweepArm) scenario.Node {
	switch {
	case n.Kind == scenario.Companion && arm.CompanionVersion != "":
		n.Firmware.Version = arm.CompanionVersion
		n.Firmware.Role = "companion_radio"
	case n.Kind.RunsFirmware() && n.Kind != scenario.Companion && arm.RepeaterVersion != "":
		n.Firmware.Version = arm.RepeaterVersion
		n.Firmware.Role = "simple_repeater"
	}
	return n
}

// Package power holds what powers each node - battery, panel, USB - and the
// live battery that drains with the run, on measured weather for a real day
// at the node's square. Split out of internal/app/session; it reaches the
// running Sim through the accessors session exports and registers its verbs
// from init.
package power

import "github.com/MeshBench/meshbench/internal/app/session"

func init() { session.RegisterDomain(registerPower) }

package power

import (
	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// feedBoard gives an emulated board the battery voltage it should measure, and
// whether there is USB power on its connector. Any USB source is, and so is
// the console's cable unless it was pulled out.
func feedBoard(s *session.Sim, n scenario.Node, sp session.Supply, wr *wiring, l ledger) {
	usb := wr.usb == "adapter" || wr.usb == "computer" || wr.usb == "bank"
	s.SetBoardPower(n.Name, volts(sp, l), usb || !wr.noCable)
}

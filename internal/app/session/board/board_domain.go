// Package board holds the board-probe verbs - measuring the capability matrix
// one boot at a time (board.matrix, board.probe) and taking a screenshot of a
// running board's display (board.screenshot), how worn its flash is (board.wear),
// and what a board holds beneath
// its application (node.bootloader,
// node.bootloader_use, node.bootloader_restore). Split out of internal/app/session;
// it reaches the running Sim through the accessors session exports.
package board

import "github.com/MeshBench/meshbench/internal/app/session"

func init() {
	session.RegisterDomain(registerBoardMatrix)
	session.RegisterDomain(registerBoardScreenshot)
	session.RegisterDomain(registerBoardBootloader)
	session.RegisterDomain(registerBoardWear)
	session.RegisterDomain(registerBoardBootloaderUse)
}

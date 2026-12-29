// Package board holds the board-probe verbs - measuring the capability matrix
// one boot at a time (board.matrix, board.probe) and taking a screenshot of a
// running board's display (board.screenshot), and what a board holds beneath
// its application (node.bootloader,
// node.bootloader_use, node.bootloader_restore), and whether a node's board is
// behaving like the board it says it is (board.check). Split out of internal/app/session;
// it reaches the running Sim through the accessors session exports.
package board

import "github.com/MeshBench/meshbench/internal/app/session"

func init() {
	session.RegisterDomain(registerBoardMatrix)
	session.RegisterDomain(registerBoardCheck)
	session.RegisterDomain(registerBoardScreenshot)
	session.RegisterDomain(registerBoardBootloader)
	session.RegisterDomain(registerBoardBootloaderUse)
}

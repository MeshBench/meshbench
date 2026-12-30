package engine

import (
	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// SetBoardPower changes what a node's board finds on its battery and USB
// connections, on the board that is running and on the next start. It is called
// as the run goes: the board is told only what it has not already heard.
func (e *Engine) SetBoardPower(name string, volts float64, usb bool) {
	nd, ok := e.NodeByName(name)
	if !ok {
		return
	}
	boardName := nd.specRef().Firmware.Board
	e.mu.Lock()
	nd.changeSpec(func(s *scenario.Node) { s.CellV, s.NoUSBCable = volts, !usb })
	e.mu.Unlock()
	fw := e.FirmwareOf(nd)
	if fw == nil {
		return
	}
	b, ok := fw.Backend.(interface {
		SetMeter(channel int, raw uint16) error
		SetUSBPower(on bool) error
	})
	if !ok {
		return
	}
	_ = b.SetUSBPower(usb)
	board, err := hw.BoardByName(boardName)
	if err != nil {
		return
	}
	if m, ok := batteryMeter(board, volts); ok {
		_ = b.SetMeter(m.channel, m.raw)
	}
}

// PowerOnBoard starts a node's emulated board as from no power at all. A node
// that is not one has nothing to start.
func (e *Engine) PowerOnBoard(name string) error {
	nd, ok := e.NodeByName(name)
	if !ok {
		return nil
	}
	fw := e.FirmwareOf(nd)
	if fw == nil {
		return nil
	}
	if b, ok := fw.Backend.(interface{ PowerOn() error }); ok {
		return b.PowerOn()
	}
	return nil
}

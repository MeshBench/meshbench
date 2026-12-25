package emulated

// Stop ends the emulator and everything the workbench ran beside it.
func (e *EmulatedNode) Stop() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.stopLocked()
}

func (e *EmulatedNode) stopLocked() error {
	if e.serial != nil {
		_ = e.serial.Close()
		e.serial = nil
	}
	if e.console != nil {
		e.console.Close()
	}
	killed := e.qemu
	if killed != nil {
		_ = killed.cmd.Process.Kill()
	}
	e.qemu = nil
	if e.renodeStdin != nil {
		_ = e.renodeStdin.Close()
		e.renodeStdin = nil
	}
	// The receiver stops with the board. It is the one of these that keeps a
	// clock running of its own, so leaving it would have a stopped node still
	// reporting where it is.
	if e.GPS != nil {
		_ = e.GPS.Close()
		e.GPS = nil
	}
	// The air goes with it, which ends any connection the workbench had to
	// the board: a link the board can no longer answer is not one to keep.
	if e.Air != nil {
		_ = e.Air.Close()
		e.Air = nil
	}
	if e.HCI != nil {
		_ = e.HCI.Close()
		e.HCI = nil
	}
	// Reaped with the lock released: a process killed while blocked on a
	// stalled disk or network write does not die the instant it is killed, it
	// dies when that write returns, and waiting for it here - as this used to -
	// queued every other method on this node behind however long the mount
	// stayed stuck. ConsoleIn and HasConsole take the same lock this wait once
	// held for however long that took, with no bound at all.
	e.mu.Unlock()
	var err error
	if killed != nil {
		err = killed.reap(reapPeriod)
	}
	e.mu.Lock()

	// Released only once the process that might still be touching Dir is
	// confirmed gone. A reap that timed out leaves the lock held: a node this
	// backend can no longer account for might still be writing to it, and
	// letting a second node start on top of that is the exact corruption the
	// lock exists to rule out.
	if err == nil && e.workLock != nil {
		_ = e.workLock.Release()
		e.workLock = nil
	}
	return err
}

package engine

// SetBootloader says whether a board's chip starts in its bootloader - its
// download strap held, as a person holding BOOT while it powers up - rather
// than from its flash, the next time its firmware starts. Once only: the
// strap is read as the chip comes out of reset, so a later reset with
// nothing holding it, the board's own button, starts it from flash.
func (e *Engine) SetBootloader(name string, on bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.bootloader == nil {
		e.bootloader = map[string]bool{}
	}
	e.bootloader[name] = on
}

// takeBootloader is whether a board starting now starts in its bootloader,
// and remembers that it did.
func (e *Engine) takeBootloader(name string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	on := e.bootloader[name]
	delete(e.bootloader, name)
	if e.inBootloader == nil {
		e.inBootloader = map[string]bool{}
	}
	e.inBootloader[name] = on
	return on
}

// InBootloader reports whether a board last started in its bootloader.
func (e *Engine) InBootloader(name string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.inBootloader[name]
}

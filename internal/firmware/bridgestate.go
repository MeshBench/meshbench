package firmware

// Gone reports whether the far end has gone away, or the bridge been closed.
func (b *Bridge) Gone() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.closed
}

// Attached reports whether an emulator is connected.
func (b *Bridge) Attached() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.conn != nil
}

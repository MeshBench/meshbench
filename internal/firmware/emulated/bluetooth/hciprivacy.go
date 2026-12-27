package bluetooth

// privacy is what the controller holds for a host that leaves its private
// address to it: the identity key it was given, and the address made from it.
// An address is made once a key rather than changed every quarter of an hour,
// because nothing here is watching for the same one twice.
type privacy struct {
	resolvable [6]byte
	ready      bool
	// own says the advertising asked for that address rather than the
	// board's own or the random one the host set.
	own bool
}

// addResolving is LE Add Device To Resolving List: the peer's identity and key,
// then the key this end's own private addresses are made from.
func (c *Controller) addResolving(p []byte) {
	if len(p) < 39 {
		return
	}
	var irk [16]byte
	copy(irk[:], p[23:39])
	var prand [3]byte
	copy(prand[:], randomBytes(3))
	prand[2] = prand[2]&0x3f | 0x40 // what marks an address as resolvable
	c.mu.Lock()
	c.private.resolvable, c.private.ready = resolvableAddress(irk, prand), true
	c.mu.Unlock()
}

// resolvableAddress is a private address the holder of irk can recognise:
// prand above ah(irk, prand) (Core Vol 6, Part B, 1.3.2.2).
func resolvableAddress(irk [16]byte, prand [3]byte) [6]byte {
	var block [16]byte
	copy(block[:], prand[:])
	hash := e(irk, block)
	return [6]byte{hash[0], hash[1], hash[2], prand[0], prand[1], prand[2]}
}

// localResolvable answers LE Read Local Resolvable Address.
func (c *Controller) localResolvable() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.private.ready {
		return append([]byte{unknownConnection}, make([]byte, 6)...)
	}
	return append([]byte{0}, c.private.resolvable[:]...)
}

// advertisingParameters keeps whose address the host advertises under: its
// public one, its random one, or one the controller makes, which falls back
// to the one of the other two its type names while there is no key for it.
func (c *Controller) advertisingParameters(p []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(p) < 6 {
		return
	}
	c.ownRandom = p[5]&1 == 1
	c.private.own = p[5]&2 != 0
}

// advertised is the address the board is on the air under. The caller holds
// the lock.
func (c *Controller) advertised() (address [6]byte, random bool) {
	switch {
	case c.private.own && c.private.ready:
		return c.private.resolvable, true
	case c.ownRandom:
		return c.random, true
	}
	return c.address, false
}

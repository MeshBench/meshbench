package session

import (
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/MeshBench/meshbench/internal/mesh/proto"
)

// contactKey finds a contact by name, or by key in hex, among those the node
// has reported, and returns the first n bytes of its key.
//
// A key long enough to address the request is taken as given even when the
// node has not listed it, because the firmware decides whether it holds the
// contact and answers "not found" itself - the honest place for that refusal.
func (s *Sim) contactKey(node, who string, n int) (string, []byte, error) {
	c, _, err := s.companionFor(node)
	if err != nil {
		return "", nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	low := strings.ToLower(who)
	if ct := c.contact(who, low); ct != nil {
		if len(ct.PublicKey) < n {
			return "", nil, fmt.Errorf("%s's key is %d bytes", ct.Name, len(ct.PublicKey))
		}
		return ct.Name, ct.PublicKey[:n], nil
	}
	if b, err := hex.DecodeString(low); err == nil && len(b) >= n {
		return low[:min(len(low), 12)], b[:n], nil
	}
	return "", nil, fmt.Errorf("%s holds no contact %q - contacts lists what it holds; "+
		"a key needs %d hex characters", node, who, 2*n)
}

// contact is the one meant by a name or by the start of a key.
//
// Two can share a name: a node wiped or moved to another build comes back with
// a new key, and the companion keeps the old contact as well. The one whose
// advert arrived last on this link is the node that is there. Without one, it
// is the newest advert, which is only a guess: adverts carry their sender's
// clock, and a simulated clock starts again with each run.
func (c *compSession) contact(name, key string) *proto.Contact {
	var best *proto.Contact
	for i := range c.contacts {
		ct := &c.contacts[i]
		if ct.Name != name && (len(key) < 2 || !strings.HasPrefix(hex.EncodeToString(ct.PublicKey), key)) {
			continue
		}
		if best == nil || c.newer(ct, best) {
			best = ct
		}
	}
	return best
}

func (c *compSession) newer(a, b *proto.Contact) bool {
	ha, hb := c.heard[string(a.PublicKey)], c.heard[string(b.PublicKey)]
	if ha != hb {
		return ha > hb
	}
	return a.LastSeen.After(b.LastSeen)
}

// noteHeard records an advert the node says it heard: a contact it did not
// have, whole, or the key of one it had.
func (c *compSession) noteHeard(f proto.Frame) {
	var key []byte
	switch {
	case f.Push == proto.PushNewAdvert && f.Contact != nil:
		key = f.Contact.PublicKey
	case f.Push == proto.PushAdvert && len(f.Raw) > 32:
		key = f.Raw[1:33]
	default:
		return
	}
	if c.heard == nil {
		c.heard = map[string]uint64{}
	}
	c.heard[string(key)] = c.rev
}

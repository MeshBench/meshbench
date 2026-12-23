package session

import (
	"bytes"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/mesh/proto"
)

// A node wiped or given another build returns under its old name with a new
// key, and the companion holds both. A login went to the old one, which nobody
// answers, and read as a repeater out of range.
func TestOfTwoContactsWithOneNameTheOneHeardIsMeant(t *testing.T) {
	old := proto.Contact{Name: "Hill", PublicKey: bytes.Repeat([]byte{0x90}, 32), LastSeen: time.Unix(900, 0)}
	now := proto.Contact{Name: "Hill", PublicKey: bytes.Repeat([]byte{0x66}, 32), LastSeen: time.Unix(100, 0)}
	c := &compSession{contacts: []proto.Contact{old, now}}
	if got := c.contact("Hill", "hill"); got == nil || got.PublicKey[0] != 0x90 {
		t.Fatalf("with neither heard, meant %+v; want the newest advert", got)
	}
	c.apply(proto.Frame{Push: proto.PushAdvert, Raw: append([]byte{0x80}, now.PublicKey...)})
	if got := c.contact("Hill", "hill"); got == nil || got.PublicKey[0] != 0x66 {
		t.Fatalf("meant %+v; want the one just heard", got)
	}
	if got := c.contact("9090", "9090"); got == nil || got.PublicKey[0] != 0x90 {
		t.Fatalf("a key names one contact, got %+v", got)
	}
	if c.contact("Dale", "dale") != nil {
		t.Fatal("a name nobody has was matched")
	}
}

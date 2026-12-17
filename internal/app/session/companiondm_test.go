package session

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/mesh/proto"
)

// The ack for a direct message ticks the copy the phone kept of it, and only
// that one: an older message with the same words, already delivered, stays
// as it was, and the view carries who it went to.
func TestADirectMessageIsTickedWhenItsAckReturns(t *testing.T) {
	c := &compSession{messages: []proto.Message{
		{Text: "hi", Mine: true, To: "Relay", Delivered: true},
		{Text: "hi", Mine: true, To: "Relay"},
		{Text: "hi", Channel: true, Mine: true},
	}}
	c.delivered(asked{kind: "msg", to: "Relay", text: "hi"})
	if !c.messages[1].Delivered || c.messages[2].Delivered {
		t.Fatalf("delivered marked %+v", c.messages)
	}
	v := messageView(c.messages[1], nil)
	if v.To != "Relay" || !v.Delivered || v.Channel {
		t.Errorf("view = %+v", v)
	}
}

// A direct message arrives naming its sender by a key prefix; the view shows
// the contact's name, and the prefix only when nobody holds that key.
func TestADirectMessageIsShownFromItsContactsName(t *testing.T) {
	key := []byte{0x8a, 0x8d, 0x5c, 0x1b, 0x8c, 0x3a, 0x01, 0x02}
	m := proto.Message{Text: "hello", SenderKey: key[:6]}
	if got := messageView(m, []proto.Contact{{Name: "Companion C", PublicKey: key}}).From; got != "Companion C" {
		t.Errorf("from = %q, want the contact's name", got)
	}
	if got := messageView(m, nil).From; got != "8a8d5c1b8c3a" {
		t.Errorf("from = %q, want the key prefix when no contact matches", got)
	}
}

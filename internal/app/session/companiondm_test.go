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
	v := messageView(c.messages[1])
	if v.To != "Relay" || !v.Delivered || v.Channel {
		t.Errorf("view = %+v", v)
	}
}

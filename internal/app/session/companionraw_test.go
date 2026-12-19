package session

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/mesh/proto"
)

// The reply to companion.raw is the first response after it: a push on the
// way is not an answer, and an error names itself.
func TestRawReplyIsTheFirstResponseAfterTheBytes(t *testing.T) {
	c := &compSession{channels: map[uint8]proto.ChannelInfo{}, unread: map[uint8]int{}}
	if got := rawReplyOf(c.rawReply, c.rawArmed); got["answered"] != false || got["waiting"] != false {
		t.Fatalf("nothing sent: %v", got)
	}
	c.rawArmed = true
	advert, _ := proto.Decode([]byte{byte(proto.PushAdvert), 1, 2, 3})
	c.apply(advert)
	if got := rawReplyOf(c.rawReply, c.rawArmed); got["waiting"] != true {
		t.Fatalf("a push was taken as the answer: %v", got)
	}
	errFrame, err := proto.Decode([]byte{byte(proto.RespErr), 6})
	if err != nil {
		t.Fatal(err)
	}
	c.apply(errFrame)
	got := rawReplyOf(c.rawReply, c.rawArmed)
	if got["answered"] != true || got["ok"] != false || got["name"] != "ERR" || got["code"] != 1 || got["error"] == "" {
		t.Fatalf("the error came back as %v", got)
	}
	ok, _ := proto.Decode([]byte{byte(proto.RespOK)})
	c.apply(ok)
	if again := rawReplyOf(c.rawReply, c.rawArmed); again["name"] != "ERR" {
		t.Fatalf("a later frame replaced the answer: %v", again)
	}
}

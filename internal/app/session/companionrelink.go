package session

import (
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/fixture"
)

// relinkCompanion reopens a companion link onto a node whose process has just
// been replaced.
//
// The link is a claim on the old process's stream. A build change stops that
// process and starts another, and the claim went with the old one: the session
// went on saying the node was connected while every reply the new firmware
// wrote went to nobody. So the old claim is dropped and the same opening a
// phone makes is made again, carrying over what the person has already seen:
// the conversation and the transcript belong to them, not to the process.
//
// It reports what it did, as a sentence, and nothing when no link was open.
func (s *Sim) relinkCompanion(node string) string {
	old, ok := s.comps[node]
	if !ok {
		return ""
	}
	if old.release != nil {
		old.release()
	}
	delete(s.comps, node)
	if n, found := s.nodeByName(node); found && !fixture.SpeaksCompanion(n.Kind) {
		return node + "'s app link closed: its firmware is no longer a companion"
	}
	if err := s.connectCompanion(node); err != nil {
		return fmt.Sprintf("%s's app link could not be reopened after the change: %v", node, err)
	}
	c := s.comps[node]
	old.mu.Lock()
	messages, last := old.messages, old.last
	old.mu.Unlock()
	c.mu.Lock()
	c.messages = append(messages, c.messages...)
	c.last = append(append([]string(nil), last...), c.last...)
	c.note("link reopened on the new firmware")
	c.mu.Unlock()
	return node + "'s app link reopened on the new firmware"
}

// linkState says whether a client's link is live: "connected" once the
// firmware has answered on it, "waiting" until then. A link that never answers
// is the one that used to read as connected and was not.
func linkState(c *compSession) string {
	if c.Answered() {
		return "connected"
	}
	return "waiting"
}

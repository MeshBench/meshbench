package session

import (
	"fmt"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/mesh/proto"
)

// registerCompanionDM is a direct message as a phone's chat sends one: to a
// contact the node holds, kept in the conversation because nothing echoes it,
// and ticked when the recipient's ack comes back.
func registerCompanionDM(st *state.Store, s *Sim) {
	s.handleInput(st, "companion.dm", func(w *state.World, p any) (any, error) {
		node, _ := stringField(p, "node")
		who, _ := namedField(p, "to")
		text, _ := namedField(p, "text")
		if strings.TrimSpace(who) == "" || strings.TrimSpace(text) == "" {
			return nil, fmt.Errorf("companion.dm needs to and text")
		}
		c, _, err := s.companionFor(node)
		if err != nil {
			return nil, err
		}
		if err := silentCompanion(c, node, w.Playing); err != nil {
			return nil, err
		}
		to, key, err := s.contactKey(node, who, 6)
		if err != nil {
			return nil, err
		}
		at := s.runTime()
		frame, err := proto.SendContactText(key, at, 0, text)
		if err != nil {
			return nil, err
		}
		said, err := s.request(node, "msg", to, text, frame)
		if err != nil {
			return nil, err
		}
		c.mu.Lock()
		c.messages = append(c.messages, proto.Message{Text: text, At: at, Mine: true, To: to})
		c.rev++
		c.mu.Unlock()
		s.publishCompanions(w)
		w.Say(node + " sent a direct message to " + to)
		return map[string]any{"node": node, "to": to, "sent": text, "note": said}, nil
	})
}

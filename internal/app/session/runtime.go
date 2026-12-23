package session

import "time"

// runTime is what the clocks on this mesh say now: the epoch every node is
// set to at boot, plus how far the run has got.
//
// It is what a message is stamped with. The stamp goes on the air as part of
// the message, and it is most of what tells two messages with the same words
// apart. Stamped from this computer's clock, two sent a minute apart in a run
// going faster than life could carry the same second, and every repeater took
// the second for a repeat of the first and dropped it.
func (s *Sim) runTime() time.Time {
	var ms uint32
	if s.eng != nil {
		ms = s.eng.NowMs()
	}
	return time.Unix(scenarioEpoch, 0).Add(time.Duration(ms) * time.Millisecond)
}

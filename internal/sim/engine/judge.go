package engine

import (
	"fmt"
	"strings"
)

// Judge measures one counting claim against a run's scoreboard and what it
// lost: whether it holds, what was measured and what was wanted, each said as
// a person would read it beside the other. known is false for a kind that is
// not a count, which the caller has to measure another way or refuse.
//
// The one place that decides. The window and the test command each had their
// own, with their own names, so a check made in one failed in the other as
// unknown, and "delivered" was a different number in each.
func Judge(a Assertion, board []Score, lost int) (ok bool, got, want string, known bool) {
	switch strings.ToLower(string(a.Kind)) {
	case "delivered", "deliveries", "unique_deliveries":
		n := 0
		for _, s := range board {
			if s.Heard > 0 {
				n++
			}
		}
		return n >= a.AtLeast, fmt.Sprint(n), fmt.Sprintf("at least %d", a.AtLeast), true
	case "sent", "transmissions":
		ok, got, want = judgeSent(a, board, a.AtMost > 0)
	case "relays-at-most":
		ok, got, want = judgeSent(a, board, true)
	case "heard":
		ok, got, want = judgeHeard(a, board)
	case "duty", "duty_cycle", "duty-below":
		ok, got, want = judgeDuty(a, board)
	case "missed", "lost":
		if a.Node != "" {
			return false, "not measured", "missed counts the whole mesh; leave the node out", true
		}
		return lost <= a.AtMost, fmt.Sprint(lost), fmt.Sprintf("at most %d", a.AtMost), true
	default:
		return false, "", "", false
	}
	return ok, got, want, true
}

func judgeSent(a Assertion, board []Score, ceiling bool) (bool, string, string) {
	n, found := 0, a.Node == ""
	for _, s := range board {
		if a.Node == "" || s.Name == a.Node {
			n, found = n+s.Sent, true
		}
	}
	want := fmt.Sprintf("at least %d", a.AtLeast)
	if ceiling {
		want = fmt.Sprintf("at most %d", a.AtMost)
	}
	if !found {
		return false, "no node called " + a.Node, want
	}
	if ceiling {
		return n <= a.AtMost, fmt.Sprint(n), want
	}
	return n >= a.AtLeast, fmt.Sprint(n), want
}

// judgeHeard is one node's receptions, or with no node the fewest any node
// had: "every node hears at least ten" fails on the one that did not.
func judgeHeard(a Assertion, board []Score) (bool, string, string) {
	want := fmt.Sprintf("at least %d", a.AtLeast)
	low, said := pick(a.Node, board, func(s, than Score) bool { return s.Heard < than.Heard })
	if said != "" {
		return false, said, want
	}
	if a.Node != "" {
		return low.Heard >= a.AtLeast, fmt.Sprint(low.Heard), want
	}
	return low.Heard >= a.AtLeast, fmt.Sprintf("%d (%s, the fewest)", low.Heard, low.Name), want
}

// DutyLimitPct is the ceiling a duty-cycle claim holds a node to when it
// names none: the 10% the Scoreboard measures against.
const DutyLimitPct = 10

// judgeDuty is one node's share of the run on the air, or with no node the
// busiest one's.
func judgeDuty(a Assertion, board []Score) (bool, string, string) {
	limit := a.MaxPct
	if limit <= 0 {
		limit = DutyLimitPct
	}
	want := fmt.Sprintf("at most %.1f%%", limit)
	top, said := pick(a.Node, board, func(s, than Score) bool { return s.DutyCyclePct > than.DutyCyclePct })
	switch {
	case said != "":
		return false, said, want
	case a.Node != "":
		return top.DutyCyclePct <= limit, fmt.Sprintf("%.2f%%", top.DutyCyclePct), want
	case top.DutyCyclePct == 0:
		return true, "0% (nothing has sent)", want
	}
	return top.DutyCyclePct <= limit, fmt.Sprintf("%.2f%% (%s, the busiest)", top.DutyCyclePct, top.Name), want
}

// pick is the named node's line, or with no name the one that beats the rest;
// said is why there is none.
func pick(node string, board []Score, beats func(s, than Score) bool) (best Score, said string) {
	found := false
	for _, s := range board {
		if node != "" {
			if s.Name == node {
				return s, ""
			}
			continue
		}
		if !found || beats(s, best) {
			best, found = s, true
		}
	}
	if node != "" {
		return best, "no node called " + node
	}
	if !found {
		return best, "nothing has run"
	}
	return best, ""
}

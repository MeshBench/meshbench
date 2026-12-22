package state

import "slices"

// Warning is something that went wrong and has to be read.
//
// The status line is one line, and the next thing said replaces it: settings
// that could not be saved, a node whose program died and a download that failed
// were each on screen for as long as it took something else to happen. These
// stay on the world until somebody puts them away.
type Warning struct {
	// ID is unique for the session, so an interface can tell a warning it has
	// already shown from the same words said again.
	ID   uint64 `json:"id"`
	AtMs uint32 `json:"at_ms"`
	Text string `json:"text"`
	// ofNetwork marks one about the network that is open, which means nothing
	// once another is.
	ofNetwork bool
}

// maxWarnings bounds the list. Past this the oldest go: a mesh dying a node a
// second must not bury the first page of reasons, and the log keeps them all.
const maxWarnings = 20

// Warn says something as Say does, and keeps it until it is dismissed. The
// same words standing already are not kept twice.
func (w *World) Warn(msg string) { w.warn(msg, false) }

// WarnOfNetwork is Warn for something that is only true of the network open
// now, such as a node whose program ended: it goes when the network does.
func (w *World) WarnOfNetwork(msg string) { w.warn(msg, true) }

func (w *World) warn(msg string, ofNetwork bool) {
	w.Say(msg)
	for _, have := range w.Warnings {
		if have.Text == msg {
			return
		}
	}
	w.warned++
	w.Warnings = append(w.Warnings, Warning{ID: w.warned, AtMs: w.NowMs, Text: msg, ofNetwork: ofNetwork})
	if len(w.Warnings) > maxWarnings {
		w.Warnings = w.Warnings[len(w.Warnings)-maxWarnings:]
	}
}

// DismissOfNetwork puts away what was only true of the network being replaced.
func (w *World) DismissOfNetwork() {
	w.Warnings = slices.DeleteFunc(slices.Clone(w.Warnings), func(x Warning) bool { return x.ofNetwork })
}

// Dismiss puts away one warning, or every one for an ID of zero, and says how
// many went.
func (w *World) Dismiss(id uint64) int {
	kept := make([]Warning, 0, len(w.Warnings))
	for _, have := range w.Warnings {
		if id != 0 && have.ID != id {
			kept = append(kept, have)
		}
	}
	gone := len(w.Warnings) - len(kept)
	w.Warnings = kept
	return gone
}

// WarnAtStart is Warn from before the store runs, which is when settings are
// read. Nothing else touches the world until then.
func (s *Store) WarnAtStart(msg string) { s.world.Warn(msg) }

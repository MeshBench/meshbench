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
	// notStarted is the node this says did not start, or empty.
	notStarted string
	// jobs are the ones that failed with these words, or none.
	jobs []string
}

// maxWarnings bounds the list. Past this the oldest go: a mesh dying a node a
// second must not bury the first page of reasons, and the log keeps them all.
const maxWarnings = 20

// Warn says something as Say does, and keeps it until it is dismissed. The
// same words standing already are not kept twice.
func (w *World) Warn(msg string) { w.warn(Warning{Text: msg}) }

// WarnOfNetwork is Warn for something that is only true of the network open
// now, such as a node whose program ended: it goes when the network does.
func (w *World) WarnOfNetwork(msg string) { w.warn(Warning{Text: msg, ofNetwork: true}) }

// WarnNotStarted is WarnOfNetwork for a node that did not start: it goes once
// that node is running.
func (w *World) WarnNotStarted(node, msg string) {
	w.warn(Warning{Text: msg, ofNetwork: true, notStarted: node})
}

// WarnOfJob is Warn for a job that failed: it goes once that job is tried again.
func (w *World) WarnOfJob(id, msg string) { w.warn(Warning{Text: msg, jobs: []string{id}}) }

func (w *World) warn(x Warning) {
	w.Say(x.Text)
	for i, have := range w.Warnings {
		if have.Text == x.Text {
			w.Warnings = slices.Clone(w.Warnings)
			w.Warnings[i].jobs = append(slices.Clone(have.jobs), x.jobs...)
			return
		}
	}
	w.warned++
	x.ID, x.AtMs = w.warned, w.NowMs
	w.Warnings = append(w.Warnings, x)
	if len(w.Warnings) > maxWarnings {
		w.Warnings = w.Warnings[len(w.Warnings)-maxWarnings:]
	}
}

// DismissOfNetwork puts away what was only true of the network being replaced.
func (w *World) DismissOfNetwork() {
	w.Warnings = slices.DeleteFunc(slices.Clone(w.Warnings), func(x Warning) bool { return x.ofNetwork })
}

// DismissStarted puts away what was said about a node not starting, for each
// node the stats now have running.
func (w *World) DismissStarted() {
	started := func(x Warning) bool {
		return x.notStarted != "" && slices.ContainsFunc(w.Stats, func(n NodeStat) bool {
			return n.Name == x.notStarted && n.Running
		})
	}
	if slices.ContainsFunc(w.Warnings, started) {
		w.Warnings = slices.DeleteFunc(slices.Clone(w.Warnings), started)
	}
}

// DismissOfJob puts away what was said about a job failing, unless another job
// failed in the same words and has not been tried again.
func (w *World) DismissOfJob(id string) {
	about := func(x Warning) bool { return slices.Contains(x.jobs, id) }
	if !slices.ContainsFunc(w.Warnings, about) {
		return
	}
	kept := make([]Warning, 0, len(w.Warnings))
	for _, have := range w.Warnings {
		if about(have) {
			have.jobs = slices.DeleteFunc(slices.Clone(have.jobs), func(j string) bool { return j == id })
			if len(have.jobs) == 0 {
				continue
			}
		}
		kept = append(kept, have)
	}
	w.Warnings = kept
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

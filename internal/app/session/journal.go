package session

import "github.com/MeshBench/meshbench/internal/app/state"

// journalInterfaceOnly is what a click does to a window and nothing else: no
// world changed, so a history of how the world got here is not the place for
// it. The workers' own callbacks are left out too, but they say so at their
// registration and are excluded from there - see excludeInternalFromJournal.
var journalInterfaceOnly = []string{"resource.licence.hide"}

// journalPolls are the read-only verbs a script fires in a loop to wait for
// something. A hundred nodes.stats say nothing about what changed the world, so
// they are noise in a history rather than part of one. session.journal itself
// is here so reading the log does not write to it.
var journalPolls = []string{
	"sim.state", "sim.step",
	"nodes.stats", "nodes.list",
	"events.recent",
	"console.read",
	"board.screen", "board.screenshot",
	"node.output",
	"session.journal", "session.status",
	"run.needs", "firmware.state",
	"warnings.list", "project.copy", "nodes.search", "nodes.near", "node.antenna",
	"bluetooth.state", "wifi.state", "usb.state", "usb.blank.boards", "usb.blank.state",
	"companion.state", "experiment.state", "experiment.results", "test.results",
	"firmware.builds", "firmware.choices", "firmware.details", "firmware.sources",
	"fleet.replies", "import.describe", "link.result", "log.path", "map.layers",
	"node.heard", "packet.journey", "provisioning.get", "resource.licence",
	"session.checkpoints", "session.list", "ui.state", "boundary.list", "environ.list",
	"replay.observers", "view.list", "ui.said", "nodes.scores", "firmware.shelf",
	"firmware.watching", "firmware.inspect", "firmware.pick", "firmware.build_result",
	"companion.raw_reply", "link.pair", "node.bootloader", "node.provisioning",
	"panels.list", "replay.source", "replay.status", "traffic.status", "session.describe",
}

// journalReads are the verbs that read when called with nothing but which
// node, and change something when called with more. The settings screen and
// the node tabs read these every time they open; History showed each read as
// something somebody did, and the page kept its own list of them to hide,
// which was a second copy of this one that had already fallen behind.
var journalReads = []string{
	"sim.kind", "sim.seed", "sim.unverified_wiring", "rf.mode", "rf.excess_loss",
	"coverage.resolution", "gpu.state", "emu.lockstep",
	"terrain.cache", "terrain.ground", "terrain.allow",
	"firmware.needed", "firmware.library", "firmware.installed",
	"firmware.published", "firmware.devices", "firmware.source.names",
	"firmware.fleet", "board.profiles", "board.matrix",
	"project.list", "update.status", "resource.list", "setup.check",
	"emu.esp32_half_speed", "node.linux", "node.card",
	"study.margin", "ui.scale", "ui.keep_above", "events.keep",
	"job.list", "node.radio", "node.channels", "node.power",
	"radio.preset", "node.emitter", "node.noise",
}

// registerJournal tells the store what not to journal, then registers the verb
// that reads it back. The exclusions are set here, from Register, which runs
// before the store does, so nothing is recorded that should not be.
func registerJournal(st *state.Store, _ *Sim) {
	st.ExcludeFromJournal(journalInterfaceOnly...)
	st.ExcludeFromJournal(journalPolls...)
	st.ExcludeReadsFromJournal(journalReads...)

	st.Handle("session.journal", func(_ *state.World, _ any) (any, error) {
		startedMs, entries := st.Journal()
		return map[string]any{
			"started_ms": startedMs,
			"count":      len(entries),
			"entries":    entries,
		}, nil
	})
}

// excludeInternalFromJournal keeps the workers' own callbacks out of the
// history, from the one place that already knows which verbs those are.
//
// Called at the end of Register rather than from registerJournal, because it
// reads the registration and every verb has to be registered first. Two lists
// of the same set was one list too many: the journal's copy was maintained by
// hand and by a test that compared it against a documentation file.
func excludeInternalFromJournal(st *state.Store) {
	st.ExcludeFromJournal(st.InternalVerbs()...)
}

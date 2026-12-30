package main

// The interface's map of itself: modes, the items in each, and which verbs an
// item carries. The rail draws from it and search reads it, so "where does
// this live" has one answer.

type Item struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Blurb string   `json:"blurb"`
	Verbs []string `json:"verbs"`
	Words []string `json:"words"` // plain words people search with
	Steps []string `json:"steps,omitempty"`
	New   bool     `json:"new,omitempty"`
}

type Group struct {
	Name  string `json:"name"`
	Items []Item `json:"items"`
}

type Mode struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Plain  string  `json:"plain"`
	Groups []Group `json:"groups"`
}

type Goal struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Ask   string   `json:"ask"`
	Steps []string `json:"steps"`
	Words []string `json:"words"`
}

var goals = []Goal{
	{"site", "Will a repeater here work?", "I want to put up a repeater",
		[]string{"Click the map where it would go", "Pick your kit", "Read the answer", "Keep it or try another spot"},
		[]string{"new site", "hill", "coverage", "where to put", "mast", "install"}},
	{"msg", "Watch a message travel", "Show me what happens when I send",
		[]string{"Pick who sends and who receives", "Type a message and send", "Watch it hop and read the story"},
		[]string{"send", "message", "chat", "flood", "path", "hops"}},
	{"link", "Why can't these two hear each other?", "Two nodes should talk but don't",
		[]string{"Click the line between them", "Read the verdict", "Open the numbers if you want them"},
		[]string{"no link", "can't hear", "deaf", "blocked", "signal", "snr", "budget"}},
	{"compare", "Is my firmware change better?", "Compare two builds",
		[]string{"Pick the two builds", "See what will be run", "Read the verdict"},
		[]string{"a/b", "ab test", "experiment", "firmware", "fork", "better", "regression"}},
	{"mini", "Try an idea quickly", "On a breadboard, no map",
		[]string{"Pick a template or drop nodes", "Drag them together, click links to set strength", "Send and watch"},
		[]string{"minibench", "breadboard", "bench", "sandbox", "quick test", "hidden terminal"}},
	{"app", "Connect my phone app", "Use a real app with the simulator",
		[]string{"Click a companion", "Pick phone or computer", "Scan or type the address"},
		[]string{"phone", "app", "bluetooth", "ble", "tcp", "companion", "meshcore app"}},
}

var modes = []Mode{
	{"build", "Build", "Set up the network", []Group{
		{"Network", []Item{
			{"canvas", "Select and arrange", "Click, box-select, drag, place and delete nodes; filter, search and trim the network.",
				[]string{"tool.set", "nodes.select", "nodes.select_many", "nodes.add_to_selection", "nodes.move", "nodes.place", "nodes.delete", "nodes.delete_many", "nodes.undelete", "nodes.duplicate", "edit.undo", "edit.redo", "node.rename", "nodes.search", "nodes.list", "nodes.near", "nodes.keep", "map.centre", "map.fit", "map.zoom", "map.filter", "map.layer", "map.layers", "map.basemap"},
				[]string{"move", "delete", "remove", "undo", "redo", "duplicate", "copy", "clone", "rename", "add node", "trim", "zoom", "map", "layers", "basemap", "filter"}, nil, false},
			{"import", "Import a network", "From a CoreScope or Beacon site, or a file of positions: look, then bring it in.",
				[]string{"import.set_source", "import.describe", "import.fetch", "import.file", "import.commit", "infer.run", "infer.apply", "traffic.fetch", "traffic.status", "traffic.stop"},
				[]string{"traffic", "busy", "corescope", "beacon", "csv", "kml", "kmz", "gpx", "spreadsheet", "google earth", "file", "positions", "real network", "bring in", "load my network", "regions"}, []string{"Deployment link", "Area", "Preview", "Bring them in"}, false},
			{"area", "Study area", "Search a place or load GeoJSON, combine areas, set the margin, prune outside.",
				[]string{"boundary.set", "boundary.accept", "boundary.remove", "boundary.list", "boundary.load", "boundary.prune", "study.margin"},
				[]string{"boundary", "border", "region of interest", "geojson", "outside"}, nil, false},
		}},
		{"Nodes", []Item{
			{"hw", "Hardware and antenna", "Board, antenna pattern and aim, SD card.",
				[]string{"node.set_board", "node.antenna", "nodes.antenna", "node.aim", "node.emitter", "node.noise", "node.card", "sim.unverified_wiring"},
				[]string{"board", "antenna", "yagi", "omni", "aim", "height", "sd card", "hardware", "device", "interference", "emitter", "noise floor"}, nil, false},
			{"radio", "Radio and regions", "Modem preset, regions, default scope and flood permissions.",
				[]string{"radio.preset", "node.radio", "node.radio_adopt", "nodes.regions", "node.regions", "nodes.allow_flood", "companion.scope"},
				[]string{"frequency", "preset", "spreading factor", "sf", "bandwidth", "scope", "region", "sco", "flood"}, nil, false},
			{"fw", "Firmware and boot", "Which build each node runs, what it is told at boot, start, stop, wipe.",
				[]string{"firmware.set", "node.set_firmware", "node.set_firmware_only", "firmware.needed", "firmware.start", "firmware.state", "firmware.wipe", "node.wipe", "node.start", "node.stop", "node.cut_power", "provisioning.get", "provisioning.set", "provisioning.apply", "node.provisioning"},
				[]string{"version", "build", "flash", "reflash", "meshtastic", "start-up script", "startup script", "boot script", "boot", "reset", "wipe", "erase", "start", "stop"}, nil, false},
		}},
		{"Ground and physics", []Item{
			{"ground", "Terrain and buildings", "What elevation and buildings are under the network.",
				[]string{"terrain.ground", "terrain.prefetch", "coverage.fetch_ground", "terrain.allow", "terrain.shade", "environ.fetch", "environ.list", "rf.environment"},
				[]string{"terrain", "hills", "elevation", "dem", "buildings", "houses", "clutter", "hillshade"}, nil, false},
			{"coverage", "Coverage", "From one node, the whole network, or a planning question.",
				[]string{"coverage.compute", "coverage.map", "coverage.start", "coverage.totals", "coverage.resolution", "coverage.clear"},
				[]string{"coverage", "reach", "range", "heatmap", "raster", "dead spots", "gaps"}, nil, false},
			{"physics", "RF physics", "Fast or detailed physics, realism, correction, GPU, seed, pinned links.",
				[]string{"rf.mode", "rf.toggle", "rf.realism", "rf.excess_loss", "links.recompute", "gpu.set", "gpu.state", "link.pin", "link.unpin", "sim.kind", "sim.seed"},
				[]string{"waveform", "calculated", "physics", "gpu", "seed", "pin", "measured loss", "multipath", "fading", "realism"}, nil, false},
		}},
	}},
	{"run", "Run", "Make things happen", []Group{
		{"Drive the run", []Item{
			{"transport", "Clock", "Play, pause, step, run to a time, settle, speed, reset.",
				[]string{"sim.start", "sim.play", "sim.pause", "sim.toggle", "sim.step", "sim.run", "sim.settle", "sim.reset", "sim.speed", "sim.faster", "sim.slower", "sim.state", "emu.lockstep", "emu.esp32_half_speed", "events.keep"},
				[]string{"play", "pause", "faster", "slower", "speed", "time", "reset", "restart", "step", "lockstep", "in step", "free running", "emulated clock", "esp32 clock", "half speed", "run history", "memory"}, nil, false},
			{"sched", "Schedule and checks", "Traffic at stated times; assertions that end a run with a verdict.",
				[]string{"schedule.add", "schedule.remove", "schedule.clear", "assert.add", "assert.remove", "assert.check"},
				[]string{"schedule", "every", "repeat", "automate", "assert", "pass", "fail", "test"}, nil, false},
			{"send", "Send a packet", "Originate from the selection: raw, an advert, or a channel message.",
				[]string{"sim.inject", "companion.advert", "companion.send"},
				[]string{"send", "message", "advert", "originate", "inject", "packet"}, nil, false},
			{"fleet", "Change many nodes", "One command to every node or a filtered set.",
				[]string{"fleet.send"},
				[]string{"all nodes", "every repeater", "bulk", "fleet", "many"}, nil, false},
		}},
		{"Watch it", []Item{
			{"consoles", "Consoles", "Type at a node, read its output.",
				[]string{"console.type", "console.cli", "console.read", "node.output", "node.output_save", "node.output_window", "companion.cli"},
				[]string{"console", "cli", "terminal", "serial", "command", "log", "output"}, nil, false},
			{"feed", "Against the real network", "Real receptions from a deployment beside this scenario, pulled every hour.",
				[]string{"feed.pull", "feed.stop"}, []string{"live", "real traffic", "feed"}, nil, false},
			{"ckpt", "Checkpoints", "Keep a moment of the run, and go back to it after a change that went wrong.",
				[]string{"session.checkpoint", "session.checkpoints", "session.restore", "run.save"},
				[]string{"undo", "go back", "snapshot", "save point", "checkpoint", "restore"}, nil, false},
			{"jobs", "Events and jobs", "The event log and every long job, with cancel.",
				[]string{"events.recent", "events.dump", "job.list", "job.cancel", "ui.said"},
				[]string{"events", "jobs", "cancel", "progress", "history"}, nil, false},
		}},
	}},
	{"explain", "Explain", "Find out why", []Group{
		{"Why did that happen", []Item{
			{"packet", "Packet", "What every node did with one transmission.",
				[]string{"packet.open", "packet.close"}, []string{"packet", "lost", "collision", "crc", "duplicate", "who heard"}, nil, false},
			{"linkb", "Link budget and profile", "Both directions in decibels, with the terrain cut.",
				[]string{"link.pair", "link.profile", "link.result", "budget.for_selection"},
				[]string{"link budget", "profile", "fresnel", "path loss", "db", "why no link"}, nil, false},
			{"routes", "Routes", "Paths a message could take between two nodes.",
				[]string{"plan.routes"}, []string{"route", "path", "hops", "between"}, nil, false},
			{"weak", "Weak points", "The repeaters whose loss would cut other nodes off.",
				[]string{"plan.weak_points"}, []string{"single point of failure", "depends on", "critical", "backbone", "fails", "resilience", "what if"}, nil, false},
			{"wf", "Waterfall", "200 ms of what a receiver hears.",
				[]string{"waterfall.capture", "node.truerf"}, []string{"waterfall", "spectrum", "sdr", "chirp", "interference"}, nil, false},
			{"stats", "Scoreboard", "Per-node sent, heard, duty and redundancy.",
				[]string{"nodes.stats"}, []string{"stats", "airtime", "duty cycle", "busy", "counters"}, nil, false},
			{"debug", "Debug a node", "Hold a node for a debugger; read its screen.",
				[]string{"node.debug", "board.screen", "board.screenshot", "board.wear"}, []string{"gdb", "debugger", "crash", "screenshot", "wear", "flash life"}, nil, false},
			{"capture", "Capture", "Every receiver's view to pcapng, or live into Wireshark.",
				[]string{"capture.file", "capture.wireshark", "capture.stop", "capture.open"}, []string{"wireshark", "pcap", "record", "capture"}, nil, false},
		}},
	}},
	{"compare", "Compare", "Measure a difference", []Group{
		{"Measure a difference", []Item{
			{"exp", "Experiment", "Two builds or settings, repeated, with the difference and its spread.",
				[]string{"experiment.define", "experiment.base", "experiment.vary", "experiment.seeds", "experiment.senders", "experiment.start", "experiment.stop", "experiment.state", "experiment.results", "experiment.compare", "experiment.export", "firmware.wipe"},
				[]string{"a/b", "compare", "experiment", "sweep", "seeds", "arms", "fork", "better"}, []string{"Pick builds", "Pick a test", "Run and read"}, false},
			{"energy", "Power and solar", "Charge per day per node and per build, then a year on battery and panel.",
				[]string{"energy.for_selection", "node.energy"},
				[]string{"power", "battery", "solar", "panel", "mah", "winter", "energy", "consumption"}, nil, true},
			{"sweep", "Load sweep", "Push rising load through a node until it gives up.",
				[]string{"sweep.run"}, []string{"load", "capacity", "stress", "saturation"}, nil, false},
			{"validate", "Against the real network", "Fetch what was heard, compare, correct.",
				[]string{"validate.fetch", "validate.compare", "validate.calibrate", "validate.uncalibrate"},
				[]string{"calibrate", "reality", "real data", "accuracy", "match"}, []string{"Fetch", "Compare", "Correct"}, false},
		}},
	}},
	{"connect", "Connect", "Plug real things in", []Group{
		{"Real clients and tools", []Item{
			{"endpoint", "Connect an app", "Serve a node over TCP, BLE or serial so a real app can attach.",
				[]string{"bench.serve", "bench.drop", "bench.refresh", "companion.connect", "companion.disconnect", "companion.configure", "companion.refresh", "companion.state", "companion.read", "companion.add_channel", "firewall.state", "firewall.allow"},
				[]string{"phone", "app", "ble", "bluetooth", "tcp", "serial", "usb", "channel", "firewall"}, nil, false},
			{"blank", "Plug in a blank board", "A board out of the box, plugged into this computer over USB, for a web flasher to write.",
				[]string{"usb.blank", "usb.blank.boards", "usb.blank.state", "usb.blank.finish", "usb.plug", "usb.state"},
				[]string{"flash a board", "web flasher", "flasher", "flash", "blank", "virtual usb", "usb driver", "usb", "com port", "serial port", "plug in"}, nil, false},
			{"network", "What is connected", "Every app, port, phone and network on a node, and each board's own Bluetooth and Wi-Fi.",
				[]string{"connect.list", "bluetooth.connect", "bluetooth.pin", "bluetooth.state", "bluetooth.disconnect", "bluetooth.update", "wifi.state"},
				[]string{"connected", "connections", "disconnect", "bluetooth", "pair", "pin", "network", "wireless", "ble", "nrf", "dfu", "ota", "update"}, nil, false},
			{"faults", "Fault injection", "Frames a client was never sent, raw bytes, failed receptions.",
				[]string{"bench.stray", "companion.raw", "radio.deliver"}, []string{"fuzz", "fault", "garbage", "raw bytes", "bad frame"}, nil, false},
			{"sdr", "SDR source", "A node's antenna as an rtl_tcp source.",
				[]string{"sdr.serve", "sdr.stop"}, []string{"rtl_tcp", "sdr", "gqrx", "sdr++"}, nil, false},
			{"board", "Board", "The emulated device: screen, keys, buttons, touch, reset.",
				[]string{"node.boardview", "board.key", "board.press", "board.touch", "board.reset", "board.probe", "board.matrix"},
				[]string{"device", "screen", "button", "keyboard", "t-deck", "emulator", "renode"}, nil, false},
		}},
	}},
	{"system", "System", "Library and settings", []Group{
		{"Settings and library", []Item{
			{"project", "Project and session", "New, open, save; what this session is.",
				[]string{"project.new", "project.open", "project.save", "project.list", "session.describe", "session.journal", "session.list", "session.status"},
				[]string{"open", "save", "new", "file", "fixture", "project"}, nil, false},
			{"library", "Firmware library", "Every build, on disk and published.",
				[]string{"firmware.library", "firmware.devices", "firmware.shelf", "firmware.fleet", "firmware.installed", "firmware.download", "firmware.import", "firmware.inspect", "firmware.import_many", "firmware.watch", "firmware.watching", "firmware.reload", "firmware.build", "firmware.delete", "firmware.details", "firmware.update", "firmware.window", "firmware.rescan"},
				[]string{"download firmware", "my build", "compile", "import build", "release"}, nil, false},
			{"resources", "Downloads and setup", "Runtime downloads, licences, setup check, terrain cache.",
				[]string{"resource.list", "resource.fetch", "resource.remove", "resource.licence", "resource.licence.hide", "setup.check", "terrain.cache", "terrain.cache_dir"},
				[]string{"disk", "cache", "licence", "setup", "missing", "this computer", "this machine", "emulator"}, nil, false},
			{"updates", "Updates", "Channel, check, download, release notes.",
				[]string{"update.allow", "update.channel", "update.check", "update.download", "update.notes", "update.reveal", "update.status"},
				[]string{"update", "new version", "beta", "nightly"}, nil, false},
			{"workspace", "Windows and layout", "Text size, a node in its own window, saved arrangements, logs.",
				[]string{"workspace.set", "layout.reset", "view.save", "view.load", "view.list", "view.delete", "panel.open", "panel.close", "panel.dock", "panel.pop_out", "panels.list", "window.open", "window.close", "ui.keep_above", "ui.scale", "ui.state", "node.window", "log.path", "logs.export", "app.quit"},
				[]string{"window", "second monitor", "pop out", "layout", "bigger text", "scale", "zoom ui"}, nil, false},
			{"look", "Theme, accent and docking", "The window's colours, and whether panels can be docked anywhere.",
				[]string{},
				[]string{"settings", "preferences", "interface", "theme", "colour", "color", "dark", "accent", "dock panels", "docking", "drag panels", "contrast"}, nil, false},
		}},
	}},
}

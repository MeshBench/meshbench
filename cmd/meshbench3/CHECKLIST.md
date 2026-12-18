# MeshBench 3 build checklist

The full old-GUI audit, row by row, is the "MeshBench 3 old GUI checklist"
page. 49 of the old GUI's 103 features have their own control here, 49 more
run for real through their verb (Full mode or search, form filled from the
session), 5 are not built.

## Done

- [x] Own module under cmd/meshbench3: Wails v3 on the real session (`session.Boot`), control socket alongside, every node stopped on exit
- [x] Bridge: verb catalogue (docs checked against the live session), forms filled from the snapshot, suggestions, plain-word search, typed `Do`
- [x] View pumped at 8 per second: nodes with firmware state and counters, both directions of every link, trails, events, companions, budgets, experiment arms, opened packet
- [x] Map: real nodes and links, relays light the links they cross, real GPU coverage raster with its no-data share
- [x] Guided flows on real verbs: place a site and read its links and coverage; send a message and watch it arrive; the weakest link with both budgets; compare two builds with a real A/B
- [x] Node panel, Field and Breadboard alike: real chat, console, radio as reported, energy, serve over BLE/TCP/serial, board view
- [x] Phone app modelled as attached to a companion (BLE or USB), not as a node
- [x] Link panel: both directions, term-by-term budget, pin, routes
- [x] Dock: timeline, events, packet inspector, session log, run counts
- [x] Breadboard as its own session: parts, builds and every pair's pinned loss synced, real firmware, flood and messages end to end
- [x] Transport and status line follow whichever bench is in front
- [x] Brand fonts and verb manifest copied in at build, not duplicated in git
- [x] Every bench closes with its ×: firmware stopped, session let go; reopening starts a fresh one; nothing open shows its own screen
- [x] MeshBench mark is the File menu: new, open, save, save as, save this run's numbers, recent, close, settings, quit
- [x] Unsaved dot and the word on the tab, read from the session journal, so a script's change counts too; save asks for a name only for a shipped network
- [x] Open dialog: your networks, then shipped ones; a file from elsewhere through the native picker
- [x] Quit and close ask only when something unsaved would be lost (window close hook)
- [x] Click the clock to run to a time: presets run at once, a typed time on Enter, progress and Stop in the status line
- [x] Firmware chip: real firmware count or channel only, the switch, and missing builds with download or use-what-is-here
- [x] "Links out of date" with Recompute, only after a move, radio change or calibration
- [x] System screen: Simulation, Map and ground, Interface, This machine (setup, downloads with licences, updates), Help, History with copy as a script
- [x] -view (old view names mapped) and -play
- [x] Dock: Nodes table (filter, kind pills, sort, click to select) and Scoreboard (last minute, 10 minutes, whole run; duty against the 10% limit)
- [x] Record packets to a .pcapng or live into Wireshark, with the red recording line and Stop; Export the session log (every bench now writes one)
- [x] Node panel: companion settings as the phone sets them (only changes sent), output log with source, search and follow, waterfall and rtl_tcp, connected apps with Drop, card and boot lines, debugger
- [x] A node, or its output, in its own window for a second screen; System > Interface gathers windows and resets the layout
- [x] Map: box select (Shift-drag or the box tool), drag to move, measure with bearing, kind pills, "only who hears it", name dimming, routes between two selected nodes, dark/topo/satellite basemap, coverage Clear
- [x] Search finds nodes by name and centres the map on them
- [x] System > Firmware: every build on this machine (import, rescan, details, rename, notes, delete) and the boards matrix with Check
- [x] Full mode panels: run plan (what happens, passes if, check now), study area (find, add, remove, prune outside), results (arms, the arm-by-seed matrix with a verdict, saved runs side by side)
- [x] Save a Breadboard with Ctrl+S; saved boards in Open and New bench
- [x] Phone width: one column, map first, panel under it
- [x] Breadboard power instruments read the session's energy figures, priced from what each emulated board's radio and processor did
- [x] Traffic generator replays a real CoreScope day into the board's session, from a time of day to another; solar from a real day of sun, starting when the run does
- [x] Comparison: the legend tells two nodes with one prefix apart, shows builds only where they differ, and counts a different board or start-up script as a difference
- [x] TestBreadboardSync waits for the firmware, up to 30 s, rather than a fixed 2 s
- [x] A new node runs the newest official release the library holds, on disk first; the build list was already the library's
- [x] Pass conditions: packets heard, time on the air, receptions lost and battery charge beside delivered and sent, all from the whole run's scoreboard rather than the event table's last 2,000
- [x] Own panels for import (look, how much, what it brings, bring in, regions), fleet (answers grouped so the odd one stands out), sweep (bars per rate, spread across runs) and validate (fetch, compare, a correction only when it would change something)
- [x] Disabled buttons look disabled
- [x] shell.view takes a Full-mode item, so a script can open any panel

## Next

- [x] Own controls for the rest of the verb-only features, built to the design (https://claude.ai/artifact/RmKMvQUvph8zmJn2ZBWwos): terrain and buildings, jobs, checkpoints, fault injection; node items show the node's own tab in place with Go there; routes, link budget, coverage, capture, packet, scoreboard, clock, project, select and arrange, power, and the System summaries
- [x] Live feed folded into Against the real network: Keep it up to date pulls every hour, with a bar per pull
- [x] Classic window verbs (workspace.set, panel.*, window.*, node.window, view.*, ui.scale, layout.reset, map camera/layers/tool) translated to V3; Windows and layout has its own panel
- [x] Small gaps from the design: link.unpin, sim.settle Apply now, sim.inject under Advanced, companion.cli switch in Console, strongest link for the selection, and the emulated board's own screen, live, in the Device tab (clicked: Heltec V3 OLED on a Breadboard)
- [x] A licence list: System > Licences, the licgen inventory grouped and searchable with each text behind a click; panel.open Licences opens it
- [x] Clicked: Faults' pick-a-packet path delivers, Routes' Find draws a route (it now waits for the search, and defaults To to the farthest reachable node)
- [ ] Manual pages and screenshots (MeshBench/docs PR): written and committed locally on the docs branch meshbench-3 (one guide page, five fresh captures); goes up beside the V3 pull request, with your OK, because the site publishes only what is released
- [x] More than one Field at a time: Open and New go beside the one open, up to four, each in its own tab and still running behind; Quit asks about every unsaved one (shell.open, shell.field)
- [x] The manual offline: Help keeps a copy of the published site (about 11 MB) and opens it from disk
- [ ] Power: an always-awake nRF52 is priced about 1.5-2 mA above a real one (written up in docs/shortcomings.md section 7); measure the Alex Test Node with an ammeter before changing the model
  Procedure (needs the board and a meter):
  1. Cover or unplug the solar panel, so the charger feeds nothing, and put the meter in series with the battery lead. Use a logging or averaging range that reads 1-20 mA, at least once a second.
  2. Run the same build MeshBench emulates for this board (SenseCAP Solar, simple_repeater v1.19.0), flashed from a -seed package.
  3. Log 10 minutes with power saving off, then 10 minutes with it on, noting adverts and packets heard in each window; a quiet hour of the mesh is best.
  4. In MeshBench, on a Breadboard, run a lone Repeater on SenseCAP Solar, emulated, with no traffic, and read the Power tab's average over the same 10 minutes, both settings.
  5. Compare. If the model is still about 1.5-2 mA high with power saving off and close with it on, price a never-sleeping processor at the measured loop current rather than the datasheet's running current, and update docs/shortcomings.md section 7 with the board's figures.
- [x] Play asks first when a run needs a download (a build, a board image, the emulator, the SoftDevice), says what and for which nodes, and fetches it and carries on (run.needs; clicked on the Field and a Breadboard)
- [x] Traffic pulses start once per transmission; every new packet used to restart them all
- [x] A saved board's second emulated node once came up as a host build: a board saved while its image was downloading kept the board and no build, and opening it never chose one; it now takes the newest image on disk for its board

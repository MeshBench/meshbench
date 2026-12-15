# MeshBench 3 build checklist

The full old-GUI audit, row by row, is the "MeshBench 3 old GUI checklist"
page. 35 of the old GUI's 103 features have their own control here, 61 more
run for real through their verb (Full mode or search, form filled from the
session), 7 are not built.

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

## Next

- [ ] Breadboard power instruments read the session's energy figures instead of the bench model
- [ ] Traffic generator replays a real CoreScope day into the board's session; solar from a real day of sun
- [ ] Box select, measure, nodes list panel, connected apps, save the board as a fixture
- [ ] Own controls for the 61 verb-only features, starting with import, fleet, sweep and validate
- [ ] Manual pages and screenshots (MeshBench/docs PR)

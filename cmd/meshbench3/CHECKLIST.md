# MeshBench 3 build checklist

Done
- [x] Own module under cmd/meshbench3, Wails v3, real session via session.Boot, control socket alongside
- [x] Bridge: verbs (docs + live), Form autofill from the snapshot, Suggest, Search, typed Do, view pump (8/s)
- [x] Map: real nodes, links (both directions), trails as pulses, play/pause through PlayWhenReady
- [x] Node panel (Field): real chat from companion sessions, send via companion.connect/send, live console + console.type, node.radio, node.energy, bench.serve (BLE/TCP/serial), board view
- [x] Link panel: both directions' margin, link.pair, link.pin, plan.routes

Next
- [ ] Guided flows: replace demo verdicts (site, msg, link, compare) with real verb results
- [ ] Breadboard on real nodes: its own session, nodes.place + link.pin per slider
- [ ] Breadboard phone = attachment to a companion (BLE/USB), not a node
- [ ] Power widgets backed by energy model; traffic generator from CoreScope (feed.pull/import)
- [ ] Docks: Timeline/events, packet inspector, experiments, coverage raster on the map
- [ ] Old-GUI audit rows (103) ticked off one by one; screenshots; MeshBench/docs PR

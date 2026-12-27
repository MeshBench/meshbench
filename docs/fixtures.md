> **Working note, last true on 12 August 2026.** Kept for the thinking in it, not maintained as a description of the code. Where this disagrees with the tree, the tree is right; the authority is the fixtures themselves, under `fixtures/`.

# The shipped fixtures

Networks you can load and run without importing anything. Built from live
CoreScope, with the regions the real nodes actually hold, so a result on one of
these is a result about a real topology rather than about a lattice.

Three sizes, two variants each, all six in `fixtures/`.

| fixture | boundary | nodes | repeaters | companions | regions applied |
|---|---|---|---|---|---|
| fife | Fife | 58 | 45 + 1 advanced | 9 | 53 |
| scotland | Scotland | 161 | 141 + 1 advanced | 16 | 118 |
| scotland-ireland | Scotland + Ireland | 311 | 272 + 1 advanced | 35 | 207 |

Every one carries **one of each node kind that exists**: simple repeater,
advanced repeater, companion, room server, SDR observer, emitter. The imported
network supplies the repeaters and companions, because that is what ScotMesh
has; the other four are placed.

## Provenance

| | |
|---|---|
| built | 12 August 2026, from <https://scotmesh-corescope.mm7roq.compute.oarc.uk/> |
| inference | 168 hours, 37,870 packets |
| scopes seen | `#sco`, `#ioi`, `#ioi-admin`, `#fif`, `#wls`, `#noc`, `#per`, `#gla` |
| radio | EU/UK (Narrow): 869.618 MHz, 62.5 kHz, SF8, CR4/8 |
| firmware | pinned per node, per role, at v1.17.1; the Fife repeaters at v1.19.0 |

**Imported nodes are filtered at ±1 km position uncertainty**, which is why
Scotland is 157 imported nodes rather than the several hundred CoreScope lists.
A node whose position is a guess would answer a reach question with a guess.

**The placed four hold what their neighbours hold.** Each takes the regions a
majority of its ten nearest imported neighbours hold, and the default scope most
of them use. Not the fixture's busiest region: on a mesh spanning two islands
that would give a repeater in Edinburgh the region held in Wicklow, and a node
holding a region its neighbours do not is as silent as one holding none.

**The emitter is keyed 0% of the time.** It is there so the fixture carries one
of every kind, and it changes nothing until somebody turns it up.

**No sensor node.** There is no sensor kind in the model at all. MeshCore
publishes sensor builds and the firmware catalogue parses the role, but
`scenario.Kind` has repeaters, companion, room server, observer and emitter and
nothing else. Deliberately not added.

## Two variants, and what is proven about the difference

**`-strict`** carries the regions the real nodes hold and nothing else. This is
the one to use for "would this work on ScotMesh", because it forwards what
ScotMesh forwards and drops what ScotMesh drops.

**`-permissive`** additionally sets `AllowAnyFlood` on every transmitting node,
which issues `region allowf *` at boot. It was written in the belief that the
wildcard is the parent of every region, so a flood would be forwarded whatever
its scope.

**It is not, and the two fixtures behave identically.** MeshCore matches the
wildcard against *unscoped* floods only, and a factory-fresh node's wildcard
already allows them (`RegionMap.cpp` sets `wildcard.flags = 0`). A scoped flood
is matched against the node's named regions alone (`RegionMap::findMatch`), and
the wildcard is not among them. So `region allowf *` clears a deny that a fresh
node never had, and never makes a scoped packet forward. That is why the
controlled run - flooding a scope only one node holds - gave 51 transmissions
and 521 receptions strict against 51 and 520 permissive: the same answer twice,
because the two configurations are the same configuration. Use strict; the
permissive file is kept so a fixture that has typed `region denyf *` somewhere
can undo it, and for nothing else.

What a mesh with no regions applied actually does: it relays every unscoped
flood, adverts included, exactly as widely as one with them, and drops every
scoped packet without a word. What `infer.apply` changes is which scoped
traffic each node forwards, and, through the default scope it sets in the same
stroke, whether the mesh's own traffic is scoped at all.

## Running one

    meshbench test -fixture fixtures/fixture-fife-strict.json -junit out.xml

Real firmware on every node, the fixture's assertions checked, JUnit written,
and a non-zero exit if anything failed. A permissive fixture says so on its
first line, every time.

**The assertion is deliberately one.** "At least ten unique deliveries" fails
the moment a mesh stops relaying, which is the regression worth gating on. A
duty-cycle assertion is absent on purpose: the runner adverts every node inside
the first thirty seconds so a run has traffic quickly, and a busy repeater
relaying fifty-six adverts in that window reached 37% duty - far above anything
a real network shows, where adverts are hours apart. Asserting on that would be
asserting on the harness.

**All of them at once:**

    tools/fixture-check.sh            # every fixture
    MAX_NODES=100 tools/fixture-check.sh   # the small ones only

That is what CI runs. The capped form is a job on every push; the uncapped form
is in the Firmware live workflow, run on request, because a national fixture is
376 MeshCore processes.

## Who a schedule is talking to

A fixture's `sends` names a node and a line to say at it, and **which console
that line goes to depends on what the node is**. A repeater has a text CLI and
reads typed bytes. A companion and a room server do not: they speak the framed
protocol a phone speaks, and text written at one is read as somebody typing at
a device that answers nothing.

Nothing reports the mistake. Writing at a port succeeds whether or not anything
is reading it, so the run prints the send, delivers nothing, and looks from the
outside like a mesh that cannot reach itself. `fixture-fife-strict` shipped that
way: three companions, three `public hello` lines, zero deliveries, and its own
assertion failing on a clean tree with no check anywhere to say so.

A companion's schedule takes meshcore-cli's own spellings, the same table
`console.cli` answers - `advert`, `floodadv`, `public <message>`,
`chan <number> <message>`, and in the workbench also `msg <contact> <message>`,
`login`, `req_status` and `scope` - and anything else is refused by name rather
than swallowed. `meshbench check` provisions without a contact list, so it takes
only the first four. The same split decides provisioning: a
companion is told its name, clock, position, radio and **default scope** over
the protocol. The scope is the one that is invisible when it is missing, because
unscoped traffic is carried by a different set of repeaters, and in a strictly
scoped mesh by none of them.

## How they were built

The order matters and every step in it has been skipped at least once, with the
failure looking like bad RF rather than a missing step:

    boundary.set → boundary.accept        once per region, the chosen set unions
    import.set_source → fetch → commit    strategy "replace-all"
    boundary.prune
    firmware.set per node
    infer.run {hours:168} → wait for the job → infer.apply
    nodes.place + nodes.regions           the four kinds the import has none of
    nodes.allow_flood                     for the permissive variant only
    project.save

**`infer.apply` is the one that gets forgotten**, and it is the one that decides
whether scoped traffic relays: adverts flood either way.

**Pin firmware per node, not per role.** `firmware.set` with a role and no node
applies to every node that runs firmware *and sets its role*, so three calls in
a row do not pin three roles: they convert the whole mesh three times and the
last one wins.

**A sweep's `experiment.base repeater_version` overrides a per-node pin.** It
left the room server looking for `simple_room_server` inside `repeater-v1.17.0`,
which does not publish one, and one node of fifty-six failed to start. Pin the
roles you are not varying, or leave `experiment.base` alone.

The steps above are now a committed script — [`fixtures/regenerate.mjs`](../fixtures/regenerate.mjs),
driving a headless workbench through the Node client — so a refresh is
reproducible rather than reconstructed from memory. The fixtures are still the
artefact: they load with no network and no re-inference. The script writes only
the nodes and settings a headless save carries; the study metadata a fixture
also holds (the map view, the assertions) is merged from the previous fixture
when the output is copied into place.

**`scotland-ireland` now includes Northern Ireland.** The earlier pair chose
Scotland and the Republic of Ireland only, and NI is a separate UK
administrative area, so its nodes fell outside both boundaries and none was
imported (MSIM #244). The regenerated pair adds a third boundary, and the region
naming that had regressed to a no-op — a `nil` matcher, then a name-vs-key
mismatch — is fixed, so the nodes come back with the regions that decide whether
they relay.

# Before a release candidate: every control, tried

Every control in the window, in Guided and in Full, on the Field map and on
the Breadboard. `PLATFORM-TESTS.md` beside this is the shorter list that has to
be repeated by hand on macOS and Windows.

How a row is tried:

1. **Do it in the window**, as a person would, not through the verb.
2. **Ask the session** with the verb in the Expect column and see that it
   agrees with what the window shows. A control that looks as though it worked
   and left the session unchanged fails.
3. **Read the manual** at the place in the Docs column. It passes when the
   words, the steps and the picture match the build. `none` means no place was
   found: either the row needs none (say so in Result) or the manual is owed one.
4. **Result**: `pass`, `fail` with what happened, or `n/a` with why. Docs gets
   its own mark: `ok`, `stale`, `missing`.

A failure is fixed on the release candidate's branch with the test that would
have caught it, and the row tried again.

Docs column: `M3` is `pages/meshbench-3.md` in MeshBench/docs, followed by the
section; anything else is a page name there.

## The setup every run starts from

A result means something only if the machine it came from can be described in
one line. So every sitting starts from one of three named states, and the
state is written in the Result beside the verdict.

| State | What it is | How to get there |
|---|---|---|
| **Bare** | The operating system as installed, MeshBench never on it | A fresh virtual machine or container snapshot, or a new user account on a machine that has never had it system-wide. Restore the snapshot rather than uninstalling: an uninstall is itself under test (section W) |
| **Fresh** | MeshBench installed from the candidate's own installer, never started | Bare, then the installer, nothing else. No package installed by hand, no environment variable set, no file copied in |
| **Used** | Fresh, after the downloads of A2 and one saved Field and Breadboard | Kept as a second snapshot, so the long rows do not pay for the downloads every time |

What "clean" covers, because a leftover in any of these changes what the
window does on its next start:

| | Linux | macOS | Windows |
|---|---|---|---|
| Downloads and caches | `~/.cache/meshbench` | `~/Library/Caches/meshbench` | `%LOCALAPPDATA%\meshbench` |
| Settings | `~/.config/meshbench` | `~/Library/Application Support/meshbench` | `%APPDATA%\meshbench` |
| The application | the package, or the AppImage file | `/Applications/MeshBench.app` | the install directory and its Start menu entry |
| Left running | `meshbench3`, `meshbench`, `qemu-system-*`, `renode`, native firmware children | the same | the same, in Task Manager |

Rules for a sitting:

- **Never test on the cache you work in.** On Linux a throwaway pair of
  `XDG_CACHE_HOME` and `XDG_CONFIG_HOME` directories gives Fresh without a
  virtual machine, for rows that are not about installing. Rows in A and W
  need Bare, and Bare needs a snapshot.
- **One candidate per sitting.** Write the build down first: `meshbench3
  -version`, the installer's file name, and the operating system and its
  version.
- **Nothing by hand.** If a row only passes after a package was installed, a
  command typed or a file moved, it fails, and what was needed is the finding.
- **Check for leftovers before and after.** The process list empty of the
  names above, and the two directories as the state says they should be. A
  row that leaves an emulator running fails even if its own answer was right.
- **One emulated board at a time**, and no other MeshBench running on the
  machine: a second session changes timing and holds ports.
- **Put it back.** Restore the snapshot at the end of the sitting, so the
  next one starts from a state with a name.

## What a failure owes the person

Something going wrong is a normal part of using this, so it is tested like any
other feature. Whenever a row in any section meets a failure, on purpose or
not, it is marked against these five:

1. **It is said.** In the window, where the person is looking, and it stays
   until they have dealt with it or closed it. A message that fades on its own
   is for good news only. Nothing goes only to a log or a terminal.
2. **It is plain.** What happened and what it stops them doing, in words a
   newcomer knows. An error code, a path or a verb may follow, never lead.
3. **It is fixable from there.** One button that does the fix where the
   application can (Download, Try again, Use this computer instead, Stop the
   other one). Where it cannot, numbered steps short enough to follow without
   leaving the window. "See the log" is not a fix.
4. **The fix works.** Press it. The thing that failed then carries on by
   itself, without the person finding their way back to where they were.
5. **Nothing was lost.** The bench, the message being typed and the run are as
   they were.

A failure row passes only on all five. Write which number it fell on: `fail 3:
says what is wrong, no button`.

## What stops a release candidate

| | Sections | Rule |
|---|---|---|
| **Must pass** | A, B, C, D, W, X, and V1, V7, V13, V20, V32 | One fail stops the candidate |
| **Pass or written down** | E to T, and the rest of V and Y | A fail is fixed, or goes in the known limits in the manual in plain words |
| **Before the manual is published** | U | Every page `ok` |

Any of these stops it wherever it turns up: work lost, a wrong number shown as
a right one, a hang with nothing said, a process left running after closing,
or a step that needs a terminal.

## A. Starting up

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| A1 | Start on an empty cache and empty settings | Guided start screen; Setup opens by itself within seconds, naming what is needed (`setup.check`) | getting-started | pass: Guided start screen; a chip names "56 nodes missing a build" and lists each download. Setup does not open by itself and need not. Odd: a node panel is already open, first node selected, with nobody having clicked | stale: getting-started to check in U1 |
| A2 | Needs dialog: Download | Each named download runs with progress; its row turns ready (`resource.list`) | M3 When something has not been downloaded | pass: Download and play fetched three builds, 56 of 56 running, native builds row ready | ok |
| A3 | Needs dialog: Not now, then Play | Refused in words naming what is missing; nothing starts (`firmware.needed`) | M3 When something has not been downloaded | pass: Play alone starts nothing; notice names the three builds and who waits on each | ok |
| A4 | Needs dialog: Stop waiting, during a download | Download stops; Try again resumes | M3 same | | |
| A5 | Download bar: Try again after a failed download (network off) | Says why it failed; succeeds when the network is back | resources | | |
| A6 | Terrain question, never answered: open a Field | Ground chip says bare earth and why; `sim.state` `warm_held` true | M3 same; settings | | |
| A7 | Start with `-fixture` of a shipped network | Opens that network, Full or Guided as last left | reference-cli | | |
| A8 | Start a second time | Opens as last left: mode, bench, layout, text size (`view.list`) | M3 Guided and Full | | |
| A9 | Start with a fixture file that is not JSON | Refused in words; the window still opens | fixtures | | |

## B. The top bar, in both modes

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| B1 | Guided / Full switch | Rail, mode row and Reset appear in Full only; selection kept | M3 Guided and Full | pass | stale: names five modes, there are six (System) |
| B2 | Mode row: Build, Run, Explain, Compare, Connect, System | Each shows its groups; the first item opens | M3 Guided and Full | | |
| B3 | Every rail item in every mode (38 of them) | Each opens its own panel, none blank; none marked new that is not | M3 Guided and Full | pass: 38 items, none blank. Power and solar is still marked new | stale: same |
| B4 | Bench tabs: Field tab, a second Field, the Breadboard tab | The front bench changes; transport and status follow it | M3 Field and Breadboard | | |
| B5 | Unsaved dot on a tab after a change, and after a script's change | Dot shows both times; gone after Save | M3 Field and Breadboard | pass: dot and the word unsaved after a script placed a node; gone after Save |  |
| B6 | New bench: each of the choices (real network, empty over a place, Fife strict, Scotland, empty breadboard, each template, a saved breadboard) | Each opens what it says (`session.snapshot`) | M3 Field and Breadboard | | |
| B7 | Start screen button | Guided home, flows listed | M3 Guided and Full | | |
| B8 | Play / Pause, and Space | Clock runs and stops (`sim.state` `playing`); firmware started first if down | M3 Watching a run | pass |  |
| B9 | One step | Time advances one step (`sim.state` `now_ms`) | M3 Watching a run | pass |  |
| B10 | Reset (Full) | Asks first; time back to zero, counters cleared | M3 Watching a run | fail: resets at once with 56 nodes running, no question asked; Run › Clock's Start again does ask | missing |
| B11 | Speed list, each value | `sim.state` speed matches; tooltip about emulated boards true | timing | | |
| B12 | Boards in step / Boards free running | `emu.lockstep` state flips; chip wording matches | M3 Boards in step | n/a here: the chip shows only with an emulated board; tried in S12 |  |
| B13 | Fast physics / Full chain chip (Full, Field) | `rf.mode` flips; tooltip describes the other | rf-simulation | pass: rf.mode calculated to waveform and back |  |
| B14 | Ground chip | Opens Terrain and buildings; wording matches `terrain.ground` | M3 When something has not been downloaded | | |
| B15 | Job chips while work runs; Stop on a capture chip | Chip opens Events and jobs; Stop ends the capture (`capture.stop`) | none | | |
| B16 | Recompute, when links are stale | Links re-measured (`links.recompute`), chip goes | none | | |
| B17 | System button | System screen opens; Back to the bench and Escape return | settings | pass. Two buttons in Full are both called System: the mode and the settings screen |  |
| B18 | ? button and the ? key | Help opens and closes; More help opens the manual | M3 Help and the manual | pass | ok |
| B19 | Ctrl N, O, S, Shift S, W, Q; Ctrl K and / | Each does what the File menu says; search opens | M3 Help and the manual | pass after a fix: Escape now closes New bench, Open, the save dialogs and the File menu. Ctrl K, O, N, S work |  |
| B20 | Status line | Names the front bench, its nodes, time and seed, and agrees with `sim.state` | none | | |

## C. The File menu and its dialogs

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| C1 | New bench | The chooser of B6 | M3 Field and Breadboard | | |
| C2 | Open…: your networks, shipped ones, saved breadboards | Each opens; sizes and rules shown are true | fixtures | pass: shipped networks listed with size and rule. One reads "Fem e22" |  |
| C3 | Open…: Open a file from elsewhere… | System picker; the file opens | fixtures | | |
| C4 | Open…: Bring in a real network | Goes to Import from CoreScope | importing | | |
| C5 | Save on your own network; Save on a shipped one | First saves in place; second asks for a name | fixtures | pass: a shipped network asks for a name and says where it is kept |  |
| C6 | Save as… with a new name, and with a name already taken | Saved; the second asks before replacing | fixtures | | |
| C7 | Save this run's numbers | A file is written and can be read (`run.save`) | results | | |
| C8 | Recent list | Opens each; a file that has gone says so | none | | |
| C9 | Close this bench with unsaved changes: Save first, Don't save, Cancel | Each does that; firmware stopped on close (no child process left) | M3 Field and Breadboard | | |
| C10 | Close the last bench | The nothing-open screen, with New bench and Open… | none | | |
| C11 | Settings | Opens System | settings | | |
| C12 | Quit with firmware and an emulated board running | Window closes; no MeshCore, QEMU or Renode process remains | none | | |

## D. Guided flows

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| D1 | Start screen: each flow card, and the three "Or open" buttons | Each starts its flow or opens its network | first-simulation | pass: six goals and three "Or open" buttons | missing: the manual has one sentence on Guided and none of the six flows |
| D2 | Will a repeater here work?: click the map | A ghost site; step two offers kits | first-simulation | pass: Next stays off until the map is clicked; the spot can be moved |  |
| D3 | Same: each kit, and "Something else" | A node is placed with that kit (`nodes.list`) | first-simulation | pass: three kits; a node is placed (59 to 60) |  |
| D4 | Same: read the answer | Links in both directions agree with `link.pair` | first-simulation | pass: "It hears 2 nodes, 2 strongly", both directions required |  |
| D5 | Same: Show the ground it covers | Raster drawn (`coverage.compute`), no-data share stated | studies | pass: raster computed; the status line says bare earth while terrain is partly here |  |
| D6 | Same: Open it as a node; Keep it; Remove it and try another spot | Node panel opens; kept node survives Done; removed node is gone | first-simulation | pass: removed node is gone, flow returns to step 1 |  |
| D7 | Watch a message travel: pick From and To, type, send | Firmware starts, message sent (`companion.send`), hops light, the story names each relay | first-simulation | pass: firmware brought up (57 of 57), message arrived, 15 dB SNR, 5.3 s into the run |  |
| D8 | Same: Send it again | A second message, new packet id | first-simulation | | |
| D9 | Why can't these two hear each other?: click a link | Verdict in words, both directions | concepts | fail, fixed: verdict and both budgets are right (-9.3 dB each way, term by term), but a link that does not close was labelled "Barely", and any link clicked was called "the weakest one that still works" |  |
| D10 | Same: Open the link tools | Link panel opens on that pair | M3 Routes | pass |  |
| D11 | Is my firmware change better?: Build A, Build B, a test, run | Experiment defined and run (`experiment.state`); verdict with spread | experiments | fail: with one repeater build in the library the flow says "Pick two different builds" and stops, with no way offered to get a second |  |
| D12 | Same: Open the full results | Compare › Experiment, Results | experiments | | |
| D13 | Try an idea quickly | A Breadboard opens | M3 Field and Breadboard | pass: an empty Breadboard opens beside the Field |  |
| D14 | Connect my phone app | Walks to a companion's Connect tab | M3 Running a node on a real board | pass: the first companion's Connect tab, four ways to attach |  |
| D15 | Back, Done, Start over in every flow, at every step | No step is lost or doubled; Done returns to the start screen | none | | |
| D16 | Each flow with nothing downloaded | The flow says what is needed and offers it | M3 When something has not been downloaded | | |

## E. The Field map

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| E1 | Pan, wheel zoom, Fit | Camera moves; Fit shows every node | none | | |
| E2 | Click a node; click a link; click empty ground | Node panel, link panel, selection cleared (`nodes.select`) | none | | |
| E3 | Tools: move, box select, measure | A dragged node lands where dropped (`nodes.move`); a box selects those inside; measure gives distance and bearing (`map.measure`) | none | | |
| E4 | Map ▾: Links, Labels, Traffic, Coverage, Terrain, Buildings, Regions | Each layer shows and hides (`map.layer`); kept across restart | none | | |
| E5 | Basemap styles | Each loads (`style.load`); offline says so | none | | |
| E6 | × Clear on a coverage raster | Raster gone (`coverage.clear`) | studies | | |
| E7 | Right-click ground: Place a node here; Try a new repeater here; Measure from here; Coverage of this view; Centre the map here; Fit the whole network | Each does that | none | | |
| E8 | Right-click a node: Send a message from here; Coverage from here; Routes to…; Routes through here; Link to another node…; Change its build; Open in its own window; Show only who hears it; Try it on a Breadboard; Remove from the network | Each does that; Remove asks first | none | | |
| E9 | Right-click a link: Why is this link like this?; Full terrain profile; Pin a measured loss | Each opens the right panel; a pin shows on the link (`link.pin`) | none | | |
| E10 | Traffic while playing | Relays light the links they cross; trails match `events.recent` | M3 Watching a run | | |
| E11 | A network of 300 nodes | Map stays usable; view still updates several times a second | none | | |

## F. Full › Build

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| F1 | Select and arrange: Find a node by name, pick a hit | Selected and centred (`nodes.search`) | none | | |
| F2 | Same: filter chips; Keep only these; Remove these; Cancel | Counts true; each asks first; `nodes.list` matches after | none | | |
| F3 | Import from CoreScope: address, Look | Preview with counts (`import.fetch`); a wrong address says why | importing | | |
| F4 | Same: Set the study area; Bring them in / In place of what is here; Bring N nodes in | Nodes arrive as chosen (`import.commit`) | importing | | |
| F5 | Same: How much traffic to read, read regions, Apply them | Regions read from traffic (`infer.run`) and applied (`infer.apply`) | importing | | |
| F6 | Study area: search a place, Find, Add, × | Area drawn (`boundary.list`) | importing | | |
| F7 | Same: Remove them, keep the margin; Use a GeoJSON file instead | Nodes outside go (`boundary.prune`); a file loads, a bad one says why | importing | | |
| F8 | Hardware and antenna: board, antenna, aim, card for one node and for many | `node.set_board`, `node.antenna`, `node.aim`, `node.card` agree | concepts | | |
| F9 | Radio and regions: preset, regions, default scope, flood permission | `node.radio`, `node.regions` agree after firmware restarts | concepts | | |
| F10 | Firmware and boot: start, stop, wipe, what a node is told at boot | `firmware.state`; `provisioning.get` | M3 Where firmware comes from | | |
| F11 | Terrain and buildings: Download the whole area; Stop | Tiles fetched (`terrain.prefetch`), job listed, Stop cancels | settings | | |
| F12 | Same: buildings on this machine, Use these, Turn off; source, Fetch for this area | `rf.environment` matches; fetch listed in `environ.list` | settings | | |
| F13 | Coverage: One node, The whole network, A planning question; Show it on the map; What it adds up to | Rasters computed; totals stated with the no-data share | studies | | |
| F14 | RF physics: mode, realism, correction, GPU, seed, pinned links | `rf.mode`, `rf.realism`, `rf.excess_loss`, `gpu.state`, `sim.seed` agree | rf-simulation | | |

## G. Full › Run

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| G1 | Clock: Play/Pause, One step, Speed, Apply them now, Start again (Cancel and confirm) | `sim.state` agrees each time | M3 Watching a run | | |
| G2 | Run to: each preset, a typed time, a time already past | Runs to it and stops; a past time is refused in words | M3 Watching a run | | |
| G3 | Schedule: + Something happens (who, what, says, at, how often) | Fires at that time in the run (`events.recent`) | testing | | |
| G4 | Checks: + Pass condition (each condition, at least / at most); Check now | Verdict matches `assert.check` | testing | | |
| G5 | Send a packet: raw, advert, channel message | On the air (`sim.inject`, `companion.advert`, `companion.send`) | none | | |
| G6 | Change many nodes: command, to whom, Send | Every chosen node receives it (`fleet.send`), replies listed | testing-repeaters | | |
| G7 | Same: regions every node holds; relays them; refuses them | `nodes.regions`, `nodes.allow_flood` agree | testing-repeaters | | |
| G8 | Consoles: pick a node, type, read | Reply shown; same as `console.read` tail | debugging | | |
| G9 | Live feed: address, how far back, Fetch; Off / Every hour | Receptions listed (`feed.pull`); Off stops it | M3 What the real network heard | | |
| G10 | Checkpoints: name, Keep this moment; Go back; Open it | `session.checkpoints` lists it; restore returns nodes and time | none | | |
| G11 | Events and jobs: Stop, Try again, Show in the Dock, Save to a file… | Job cancelled (`job.cancel`); file holds the events (`events.dump`) | none | | |

## H. Full › Explain

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| H1 | Packet: open one from the timeline; Every field, in the Dock | What every node did with it (`packet.open`) | debugging | | |
| H2 | Who relayed it | Relay list matches `packet.journey` | debugging | | |
| H3 | Link budget and profile: From, To; The full budget and terrain cut | Both directions, term by term (`link.pair`, `link.profile`) | concepts | | |
| H4 | Why: the full budget | Verdict and numbers agree with `link.result` | concepts | | |
| H5 | Routes: From, To, Find routes; Draw them on the map | Paths best first (`plan.routes`), drawn | M3 Routes | | |
| H6 | Waterfall: take one at a node; Copy | Picture of what it heard (`waterfall.capture`) | waveform | | |
| H7 | Scoreboard: every column sorts both ways | Rows equal `nodes.stats` | results | | |
| H8 | Debug a node: Debugger tick; Copy the command | Node held (`node.debug`); the copied command attaches | debugging | | |
| H9 | Capture: Record to a file; Watch live in Wireshark; Stop | pcapng opens in Wireshark with our dissector | tools | | |

## I. Full › Compare

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| I1 | Experiment, Set up: tick builds, Compare these | Arms defined (`experiment.state`) | M3 Setting up an experiment | | |
| I2 | Same: a setting at several values; Cross | Arms multiply as stated | experiments | | |
| I3 | Same: senders (Add, All), seeds, run length, sent at, apart, size, region; Use these | Each stored (`experiment.senders`, `experiment.seeds`) | M3 Setting up an experiment | | |
| I4 | Run N runs; Stop | Cells run one after another; Stop ends cleanly | experiments | | |
| I5 | Results and Runs tabs; Export… | Difference with its spread; file matches `experiment.results` | results | | |
| I6 | With an emulated node on the bench | Says before running that the same seed will not repeat | native-vs-emulated | | |
| I7 | Power and solar: per node and per build; Run the year; Show the year anyway; Run it again | Charge per day; a year on battery and panel (`power.year`) | M3 A year on solar | | |
| I8 | Load sweep: node, run | Rising load until it gives up (`sweep.run`) | studies | | |
| I9 | Against the real network: address, how far back, Fetch | Predicted against heard (`validate.compare`) | M3 What the real network heard | | |
| I10 | Same: Correct it; Back to the default | `validate.calibrate` changes `rf.excess_loss`; default restores it | M3 What the real network heard | | |

## J. Full › Connect

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| J1 | Connect an app: go to a companion's Connect tab | Lands there | none | | |
| J2 | Network: each board's Bluetooth and Wi-Fi listed | Agrees with `bluetooth.state`, `wifi.state` | emulation | | |
| J3 | Fault injection: Deliver a frame (hex, or a packet the run heard) | Node receives it (`radio.deliver`) | debugging | | |
| J4 | Same: Send raw bytes to a companion; Send rubbish | Sent (`companion.raw`); the node survives rubbish | debugging | | |
| J5 | SDR source: Use real SDR software; Copy | rtl_tcp address served (`sdr.serve`); unticking stops it | sdr-observer | | |
| J6 | Board: screen, keys, buttons, touch, reset | The emulated board responds (`board.press`, `board.reset`) | board-view | | |

## K. A node's panel (Field and Breadboard alike)

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| K1 | Overview on a stopped node: Start | Running (`firmware.state`) | none | | |
| K2 | Overview: Restart now; Coverage from here; Send an advert (repeater and companion); Change build; Put a test packet on the air | Each does that | none | | |
| K3 | Overview after a crash: the crash note and its fix button | Names the crash; fix applied and node restarted (`node.apply_fix`) | M3 When a board keeps crashing | | |
| K4 | Messages (companion): Open its chat; channel list; + channel; Direct; send | Message sent and shown as delivered (`companion.state` `recent`) | none | | |
| K5 | Messages: Scope; Refresh contacts; Reconnect; ⚙ settings, change two, Send | `companion.scope`, `companion.refresh`, `companion.configure` agree | none | | |
| K6 | Radio: Step once and ask the node; Ask again; Change preset; Aim antenna; Detailed physics here; Its strongest link | Radio as the firmware reports it (`node.radio`) | concepts | | |
| K7 | Console: type a command; Save on the node; Add to its start-up script; Type them again and save | Reply shown; settings survive a restart | debugging | | |
| K8 | Output: which output, search, Following / Paused, Open in its own window | Lines equal `node.output` | debugging | | |
| K9 | Output on a defmt build with Symbols set, and without | Whole lines with level and time; without, the text alone | M3 Where firmware comes from | | |
| K10 | Power: battery kind and capacity, USB, panel with facing and tilt | Agrees with `node.energy`; live battery falls on the run's clock | M3 Instruments on the Breadboard | | |
| K11 | Connect: Phone over Bluetooth; Phone or computer over Wi-Fi; Computer over USB; Computer over a serial port | Each serves (`bench.serve`) and a real client attaches; Drop them ends it | M3 Running a node on a real board | | |
| K12 | Device: Runs on (This computer / A real board, emulated), board and build lists, Download | Node changes backend; missing tools named | M3 Running a node on a real board | | |
| K13 | Device: the live screen; Hold this frame / Follow it live; Save a copy…; press each button | Picture is the board's own (`board.screenshot`) | M3 The board's own screen | | |
| K14 | Device: Card in the slot; Wipe (Cancel and confirm) | `node.card`; wiped node boots fresh | none | | |
| K15 | Device (nRF52): what it holds beneath the application; Put the maker's back… | `node.bootloader`; restore answers the maker's | emulation | | |
| K16 | Device (nRF52): Bluetooth, PIN, Connect, Update over Bluetooth…, Stop the update, Reset the board, Fetch the bootloader | Legacy and Secure DFU both complete; wrong package refused by name | emulation | | |
| K17 | Device (ESP32): Wi-Fi joined, Open web page | The board's own page opens (`wifi.state`) | emulation | | |
| K18 | Device: USB, Plug it in / Unplug / Stop serving | The operating system sees a serial device (`usb.state`) | emulation | | |
| K19 | Device (Linux build): Own wiring, each field, Save | `node.linux` holds it; kept in the saved fixture | M3 A build for a Linux board | | |
| K20 | Device: Change them for every node (provisioning); Debugger; Copy | `provisioning.set`; `node.debug` | debugging | | |
| K21 | More: every verb listed opens its form | Form opens with this node filled in | none | | |
| K22 | ⧉ pop the panel out | Its own window, still live | M3 Windows beside the main one | | |

## L. Links and the inspector

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| L1 | Link panel: From and To lists | Both directions shown, and they differ where they should | concepts | | |
| L2 | Pin a measured loss; Change the measured loss; Back to the model | `link.pin`, `link.unpin`; the link's colour follows | none | | |
| L3 | Routes through here | Routes listed and drawn | M3 Routes | | |
| L4 | Inspector name field | Node renamed everywhere (`nodes.list`) | none | | |
| L5 | Inspector's verb list | Each opens its form | none | | |

## M. The Dock

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| M1 | Tabs: Timeline, Events, Packet, Log, Nodes, Scoreboard, Checks | Each shows its own content | M3 Watching a run | | |
| M2 | Timeline: click a send and a reception | Packet opens (`packet.open`) | M3 Watching a run | | |
| M3 | Events: search (a node, collision, flood); Paused with a count of new | Filtered rows; the count is right; resume catches up | M3 Watching a run | | |
| M4 | Packet: Previous, Next, Close | Steps through packets; fields and hex agree | debugging | | |
| M5 | Log | The session's own lines (`ui.said`) | none | | |
| M6 | Nodes: filter by name, the count chips, every column sorts | Rows equal `nodes.list` | none | | |
| M7 | Checks: results a script recorded; Clear the results | Rows equal what was recorded (`test.clear` empties) | M3 Checks a script recorded | | |
| M8 | Record packets ▾: to a file; live in Wireshark | As H9 | tools | | |
| M9 | Where is the full log?; Export… | Path is real (`log.path`); export written (`logs.export`) | debugging | | |

## N. The Breadboard

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| N1 | Drag from the shelf: Repeater, Companion, Room server, Observer | Each lands as a part (`nodes.list` on the board's session) | M3 Field and Breadboard | | |
| N2 | Drag a board: T-Deck, Heltec V3, SenseCAP Solar; Every board, search | Part is that board; what it needs is named | M3 Running a node on a real board | | |
| N3 | Drag the Phone app onto a companion | Phone opens: Chats, Contacts, Advert (flood), Zero hop, Refresh, send, back, close | M3 Field and Breadboard | | |
| N4 | Start from ▾: A day of real traffic, T-Deck to a phone, Hidden terminal, Chain of five, Star, Ring, Compare two firmwares, Pole to Lucklaw | Each builds its bench; Play makes it work | M3 Field and Breadboard | | |
| N5 | Test a branch or PR… | The dialog of P16 | M3 Testing a branch or pull request | | |
| N6 | Clear the bench | Asks; everything gone, firmware stopped | none | | |
| N7 | Drag two parts together; click the link; the slider; Strong, OK, Weak; Remove link; Done | Loss pinned both ways (`link.pair`); a link too weak says by how much | M3 Field and Breadboard | | |
| N8 | Send a flood | Firmware up if needed; flood crosses the bench | M3 Field and Breadboard | | |
| N9 | Zoom −, %, + | Canvas scales; parts stay where they were | none | | |
| N10 | Instruments: Battery, Solar panel, USB power on a part | Supply set in the session; Remove the battery, Remove the panel, Unplug | M3 Instruments on the Breadboard | | |
| N11 | Board supply: slots, cell type, mAh, the board's own charger, MPPT, panel | As the board is built; refuses what the board cannot take | M3 Instruments on the Breadboard | | |
| N12 | Battery runs flat | Node stops when it does; says so | M3 Going flat | | |
| N13 | Current meter, Airtime, Signal scope | Readings come from `node.channels`, none invented | M3 Instruments on the Breadboard | | |
| N14 | Data recorder: Start from ▾, channels, time shown, both ticks, Record / Pause, Save PNG…, Save CSV…, Clear, Done | Files hold what was drawn | M3 The data recorder | | |
| N15 | Traffic generator | Sends at the stated rate | M3 Instruments on the Breadboard | | |
| N16 | Comparison instrument | Two builds side by side | M3 Instruments on the Breadboard | | |
| N17 | A day of real traffic: address, List observers, observer, day, Fetch; From, To; Play the day / Pause the picture; Choose a CSV… | Frames replayed (`replay.status`) | M3 Field and Breadboard | | |
| N18 | Board cards: screens live, buttons press | As K13 | M3 The board's own screen | | |
| N19 | Save, close, open again | Parts, links, supplies and instruments all return | M3 Field and Breadboard | | |
| N20 | Escape on every pop-up | Each closes | none | | |
| N21 | Remove from the breadboard | Part gone, its process stopped | none | | |

## P. Firmware

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| P1 | Builds: search; a row's Download; Use another instead; Look for new releases | Library equals `firmware.library` | firmware-library | | |
| P2 | Build details: Name, Notes, Card, Start, Delete (Keep it and confirm, in use and not) | `firmware.details` agrees; deleting one in use says so | firmware-library | | |
| P3 | Build details: Symbols, Choose ELF…, Clear | `symbols` stored | M3 Where firmware comes from | | |
| P4 | Build details: Linux program, Start from a preset, arguments, environment, SPI device, GPIO chip, each line, Save | `firmware.details` `linux` holds it; Runs as says where | M3 A build for a Linux board | | |
| P5 | Browse…: one file of each kind (UF2, ESP32 image, ELF, Intel HEX, update package, a program for this computer) | Each named for what it is before anything is imported (`firmware.inspect`) | firmware-library | | |
| P6 | Browse a folder…: tick, untick, change board and application, Pin to matching nodes, Import N, Cancel | Chosen ones imported and pinned (`firmware.import_many`) | firmware-library | | |
| P7 | Browse a file nothing can run | Refused with the reason | firmware-library | | |
| P8 | Auto-reload on change: tick, rebuild the file | Build taken again and its nodes restart (`firmware.watching`); Reload now does the same once | firmware-library | | |
| P9 | Sources: Everything, each source, Check every source, Check for new builds, Remove | `firmware.sources`; a source that fails says why | M3 Where firmware comes from | | |
| P10 | Sources: + Add a source… (owner/name, a name, Choose a folder…), Add | Listed with its builds by device | M3 Where firmware comes from | | |
| P11 | Sources: device list, role ticks, a build's Put in the library | Build downloaded and listed | M3 Older releases, and release names | | |
| P12 | Blank board: board, Power it up blank, Press its reset button, What was flashed, Keep it in the library | A flasher on this computer flashes it over USB; the image is kept | emulation | | |
| P13 | Boards: build list, check one board | Matrix equals `board.matrix`; a probe boots one board | emulation | | |
| P14 | Change build dialog: each choice, Save first, both ticks, Cancel | Node pinned (`node.set_firmware`) and restarted | M3 Changing a node's build | | |
| P15 | Firmware chip on a node: Real firmware / Channel only, Download, Use another instead, Every build on this machine… | `sim.kind` and the pin agree | M3 Where firmware comes from | | |
| P16 | Test a branch or PR: repository, branch or #number, each choice, Fetch and build, Copy full log, Cancel | Built and placed as chosen (`firmware.build_result`) | M3 Testing a branch or pull request | | |
| P17 | Same, with a branch that does not build | The compiler's own error, and what to try | M3 When a build fails | | |

## Q. System

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| Q1 | Simulation: Fast / Full chain, correction, seed, In step / Free running, Full speed / Half speed, Set realism… | Each agrees with its verb | settings | | |
| Q2 | Ground: Allowed / Flat ground only, cache size, Fetch buildings, coverage detail, GPU / Processor | `terrain.allow`, `terrain.cache`, `coverage.resolution`, `gpu.state` | settings | | |
| Q3 | Look: text size steps, Guided / Full at start, Reset layout | Kept across a restart | settings | | |
| Q4 | Windows: Gather windows, Close the extra windows, Stay above / Stack as usual | As said (`ui.keep_above`); refused in words where the desktop will not allow it | M3 Windows beside the main one | | |
| Q5 | Manual: Open the manual, Keep a copy on this machine, Update the copy | Opens; the copy works with the network off | M3 Help and the manual | | |
| Q6 | Licences and credits: search | Every bundled and downloaded part listed with its terms | M3 Licences | | |
| Q7 | This machine: every row of `setup.check`, its Download, Do it, Licence, Remove (confirm), Done | Rows equal `setup.check`; a licence is shown before a SoftDevice is fetched | resources | | |
| Q8 | This machine, Linux VM rows | qemu-system-x86_64 and linux-vm marked needed only when a bench has a Linux build | M3 A build for a Linux board | | |
| Q9 | Updates: Allow checks, Stable / Development, Check now, Download, What's new, Show the folder, Turn checks off | `update.status` agrees; nothing is asked before Allow | release-channels | | |
| Q10 | Windows and layout: a node in its own window, Open, Bring every window forward | As said | M3 Windows beside the main one | | |
| Q11 | Saved arrangements: name, Keep, Go to, ×, Back to how it starts | `view.list` agrees | M3 Windows beside the main one | | |
| Q12 | Save the log for a bug report…; Open the log folder | File written; folder opens | debugging | | |
| Q13 | Start-up script: write, Run it now | Each line runs as a verb; a bad line says which | scripting | | |
| Q14 | History: Copy as a script, tick rows, Refresh | The copied script replays the same changes | scripting | | |
| Q15 | Project and session: Save, Save as…, yours and example lists, Open a file… | As section C | fixtures | | |

## R. Search and verb forms

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| R1 | Search a plain phrase from each mode's word list | The right panel or flow is the first hit | M3 Guided and Full | | |
| R2 | Search a node's name: select it; dim the others | As said | none | | |
| R3 | Browse everything, by area; Back to search; Close search | Every verb reachable | reference-control | | |
| R4 | Open the form of every public verb | Form opens, example values fill, optional settings fold | reference-control | | |
| R5 | Run a form with a missing value | Refused, naming the value | reference-control | | |
| R6 | Show me where | The control that does the same is pointed at | none | | |

## S. Emulated boards, one at a time

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| S1 | Heltec V3, repeater and companion | Boots, shows its screen, hears and relays a native node | emulation | | |
| S2 | Heltec V3: Wi-Fi companion, its web page, Bluetooth companion | A client attaches each way | emulation | | |
| S3 | RAK4631 | Boots; legacy DFU update over Bluetooth completes and the new build runs | emulation | | |
| S4 | Heltec T114 | Boots, screen live; update completes | emulation | | |
| S5 | XIAO nRF52 | Boots; update completes | emulation | | |
| S6 | SenseCAP Solar | Boots; power readings from the board's own parts | emulation | | |
| S7 | A SoftDevice-and-bootloader package, then an application | Both stay on the board across a build change; restore puts the maker's back | emulation | | |
| S8 | A secure bootloader and a signed package; then an unsigned one | First accepted, second refused by the bootloader | emulation | | |
| S9 | A non-Arduino nRF52 build (mesh-rs) | Boots and logs; defmt reads whole with Symbols | emulation | | |
| S10 | T-Deck | Recorded as it stands: where it stops and why | what-it-does-not-do | | |
| S11 | A Linux build beside two native nodes, 30 minutes, same seed twice | Hears and is heard; both runs identical | M3 A build for a Linux board | | |
| S12 | Boards in step, and free running, with one ESP32 and one nRF52 | Clock ratio as the manual states | M3 Boards in step | | |

## T. Across everything

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| T1 | Every refusal met above | Says why, in the manual's own words | none | | |
| T2 | Escape on every pop-up, menu and dialog | Closes it and nothing else | none | | |
| T3 | Window at 1280×720, 1920×1080 and the smallest it allows | Nothing cut off, no control unreachable | none | | |
| T4 | Text size at each step | Nothing overlaps | settings | | |
| T5 | Every panel with nothing to show | Says what would fill it, never blank | none | | |
| T6 | Network off, throughout | Each thing that needs it says so; nothing hangs | what-it-does-not-do | | |
| T7 | Same seed twice on a native-only network | Identical events (`events.dump`) | concepts | | |
| T8 | An hour's run with the window open, 58 nodes | Memory steady, view still updating, no error in the log | none | | |
| T9 | Two benches open, both playing | Each keeps its own clock and numbers | M3 Field and Breadboard | | |
| T10 | A script changing the bench while the window is open | The window follows; unsaved dot shows | scripting | | |
| T11 | Tab through each panel with the keyboard | Every control reachable and named | none | | |
| T12 | Every reading on screen | Comes from a verb; none drawn where the session has no value | architecture | | |

## U. The manual, page by page

Each page read against the build: every step followed as written, every
picture compared with the window, every verb named tried.

| # | Page | Result |
|---|------|--------|
| U1 | index, getting-started, first-simulation, guided | |
| U2 | meshbench-3 (every section, every picture) | |
| U3 | concepts, what-it-does-not-do, rf-simulation, rf-chain, waveform, timing | |
| U4 | firmware-library, firmware-development, firmware-integration, native-vs-emulated, emulation, board-view | |
| U5 | importing, fixtures, studies, experiments, results, testing, testing-repeaters | |
| U6 | settings, resources, release-channels, tools, sdr-observer, debugging | |
| U7 | scripting, cookbook, reference-control, reference-cli, reference-go, reference-js, reference-python | |
| U8 | architecture, app-development, agent-skills, quality-gates, golden-vectors, repositories | |

## V. Whole jobs, start to finish

The sections above try one control at a time. These try a job somebody
actually sits down to do, across however many controls it takes, with nothing
prepared beforehand except what the row says. A row passes when the job ends
on an answer the person could act on, every wait says what it is waiting for,
and nothing had to be done outside the window. Note where the route was hard
to find even if it worked: that is a finding too.

Each starts from **Fresh** unless the row says otherwise, on the installed
candidate, and is done in the window. Where a row says so, do it again from a script
with the verbs alone, and the two answers have to agree.

### Planning and siting

| # | Job | A pass looks like | Docs | Result | Docs ok |
|---|-----|-------------------|------|--------|---------|
| V1 | **A newcomer picks a site.** Fresh install, Guided. Open Fife strict, "Will a repeater here work?", try a hilltop, then a valley floor, then the hilltop with the Big kit | Three different answers that make sense against the terrain; the valley hears fewer; removing a site leaves the network as it was (`nodes.list` count unchanged) | guided | | |
| V2 | **Fill a hole in coverage.** Full, Build, Coverage: network coverage, find the gap, ask the planner where the next node should go, place it there, recompute | The gap is visibly smaller; the planner's suggestion says why; both directions are reported for the new node's links | studies | | |
| V3 | **Bring in a real network and trim it.** Import from a live feed, choose a study area by searching a place, prune outside it, save, reopen | Only nodes inside the area remain; positions with large uncertainty say so and do not get confident answers; the saved file reopens identically | importing | | |
| V4 | **Model against the air.** With an imported network: Compare, Against the real network. Fetch what was heard, compare, read which links the model has too kind | Residuals per link with direction; the summary says the model is a best case; nothing is silently "corrected" | studies, results | | |
| V5 | **A link that only works one way.** Give one end of a link a low-power board and the other a high mast. "Why can't these two hear each other?" | The verdict says which direction fails and by how much; the map does not draw it as a working link; the two budgets differ | guided | | |
| V6 | **A directional antenna pointed wrong.** Put a yagi on a repeater, aim it at a neighbour, read the link; turn it 90 degrees, read it again | 20 dB or so lost off the boresight, in both the link budget and the coverage picture; the aim is shown on the map | M3 | | |

### Traffic, regions and airtime

| # | Job | A pass looks like | Docs | Result | Docs ok |
|---|-----|-------------------|------|--------|---------|
| V7 | **Why did my message not arrive?** Send a channel message across four or more hops on a busy network until one is lost. Find it in Events, open the packet, follow it node by node | The node where it died and the cause (collision, receiver busy, under the floor, not forwarded) are named without reading a log | debugging | | |
| V8 | **A relay that is bad one hop along.** On a Breadboard, three repeaters in a row; pin the middle link to a few dB below the floor one way. Send repeatedly, then pin it just above | Loss follows the pinned figure; the scoreboard shows the retries' airtime; the link reads "No link" below zero, never "Barely" | M3 Field and Breadboard | | |
| V9 | **A region tree.** Set a parent region and two child regions across a network, give repeaters the scopes in the order the firmware wants, send a scoped flood from each child and an unscoped one | Scoped floods stay inside their region and its parent; a repeater that declines says nothing on the air but Events says "not forwarded" with the region as the reason | M3, fixtures | | |
| V10 | **Flood requests eating airtime.** Schedule a flood request from a companion every few minutes for a simulated day on Fife strict. Read the scoreboard for the two busiest repeaters | Airtime and duty per node, with the share that was relayed floods; the busiest repeaters are the high sites; the numbers match `nodes.stats` | first-simulation | | |
| V11 | **One-byte path hashes colliding.** Two repeaters whose keys share a first byte, on different sides of the network. Send a direct message that routes via one of them with path hash 1, then with 2 | With one byte the route shown or taken is ambiguous and the window says so; with two it is not. Changing the setting is one control, not a console session | M3 | | |
| V12 | **Change every repeater at once.** Run, Change many nodes: set an advert interval on all repeaters, then on a filtered set only | The count changed is stated before and after; a node that refused is listed with its reply; the filter matches what the map highlights | M3 | | |

### Firmware

| # | Job | A pass looks like | Docs | Result | Docs ok |
|---|-----|-------------------|------|--------|---------|
| V13 | **Is my change better?** Add a second repeater build (a release one version apart). Guided, "Is my firmware change better?", then open the full results | A verdict that says whether the difference beats the spread across seeds; the same arms and numbers in Compare, Experiment; with one build in the library the flow says how to get a second rather than stopping | guided, experiments | | |
| V14 | **Test somebody's pull request.** Firmware library, test a branch or PR: build it, put it on every repeater of a small network, run the same traffic as the release | The dialog names the build and how many nodes are starting on it, and closes only when they are; a build that fails shows the compiler's own error | M3 Testing a branch or pull request | | |
| V15 | **A behaviour change across versions.** Run one scoped flood and one unscoped flood on the same Breadboard under an older release and a newer one | The difference in what was forwarded is visible in Events and in the experiment's delivered column, per build | experiments | | |
| V16 | **A fork's firmware, from its web flasher.** Add a firmware source by address, pick a build for a board, put it on a Breadboard device | The build knows its board and role; one that cannot run here says why before anything is downloaded | M3 Where firmware comes from | | |
| V17 | **Firmware that is not MeshCore.** Load a build of another firmware for an emulated Heltec V3 or an nRF52 board and boot it beside two native nodes | It boots unmodified, its radio is heard by the natives, and nothing in the window assumes MeshCore's console; a defmt console reads as text when the build names its ELF | M3 | | |
| V18 | **A build for a Linux board.** On Windows or macOS: pick a Linux build for a node. On Linux: the same | The small Linux VM is offered as a download with its size, starts once per bench, and the node runs; on Linux it runs directly. No command to type on any of the three | M3 A build for a Linux board | | |
| V19 | **A board that keeps crashing.** Put a build on the wrong board | The window says the board is restarting and why it thinks so, offers the fix, and does not leave a node "running" that is not | M3 When a board keeps crashing | | |

### Real things plugged in

| # | Job | A pass looks like | Docs | Result | Docs ok |
|---|-----|-------------------|------|--------|---------|
| V20 | **A phone app over Bluetooth.** Guided, "Connect my phone app", Bluetooth, on an unmodified phone: pair, see contacts, send to another simulated companion and get a reply | The phone finds the node by name, pairing asks for the passkey the window shows, the message crosses the simulated mesh and the reply returns. Messages tab stands aside while the phone holds the node | guided, app-development | | |
| V21 | **A desktop app over Wi-Fi and over serial.** The same companion on its TCP port, then on a virtual serial port | Each connects with the address or port the window shows, copied not retyped; disconnecting frees the node for the next | app-development | | |
| V22 | **Flash a board from the web flasher.** A blank emulated board as a USB device, flashed from the browser flasher, then booted | The browser sees a board on a cable; the flash completes; the board boots the image that was flashed. Where the system cannot do this, the window says so up front | M3 | | |
| V23 | **Update a repeater over the air.** OTA a new image to an emulated nRF52 repeater from a companion, first over a clean hop, then with a lossy relay in between | Progress in the window; the repeater restarts on the new version (`nodes.stats` version); over the lossy hop it finishes, slower, and says how many blocks were resent | M3 | | |
| V24 | **Watch it in Wireshark and an SDR program.** Start a capture into Wireshark; attach an SDR program to an observer | Frames arrive dissected, not as raw UDP; the SDR shows the chirps at the right frequency; both say what to install if the tool is missing | tools, sdr-observer | | |

### Power

| # | Job | A pass looks like | Docs | Result | Docs ok |
|---|-----|-------------------|------|--------|---------|
| V25 | **Will a solar repeater get through winter?** A solar board at a northern latitude with a small panel and battery, under the traffic from V10. Compare, Power and solar: a year | The day it goes flat, or that it does not, with the panel and battery that would change the answer; weather is the place's measured year, and the page says so | M3 A year on solar | | |
| V26 | **What does a setting cost in battery?** The same node at two advert intervals and with two builds | Charge per day for each, from the emulated hardware's own draw, not from a guess; a board with no power model says so rather than showing a figure | M3 Going flat | | |

### Long and awkward

| # | Job | A pass looks like | Docs | Result | Docs ok |
|---|-----|-------------------|------|--------|---------|
| V27 | **The big network, for an hour.** Scotland and Ireland, all firmware up, 64x for a simulated day, switching modes and tabs throughout | The window stays responsive; memory settles; the clock and Events keep up or say they are behind | getting-started | | |
| V28 | **Offline.** Do V1 and V13 with the network cable out, after one earlier session online | Everything already fetched works; anything that needs the network says what it wanted and how big it is, and nothing hangs | M3 When something has not been downloaded | | |
| V29 | **Interrupted.** Close the window during a download, during firmware start-up and during an experiment; reopen each time | No half-file is used as whole; the bench comes back as it was drawn; no emulator or firmware process is left running (check the process list) | resources | | |
| V30 | **Two people's files.** Save a Field and a Breadboard, send both to another machine with a fresh install, open them | They open, ask for the downloads they need, and run to the same picture; a build that only existed locally is named as missing | fixtures | | |
| V31 | **The same job from a script.** Repeat V1, V7 and V13 with the Python or Node client only | The same numbers as the window gave, to the digit shown; anything the window knew that a verb could not answer is a failure of the row | scripting | | |
| V32 | **Somebody who has never seen it.** Hand the installer to a person who knows mesh radio but not MeshBench, with only: "find out whether a repeater at your house would help" | They get an answer without being told where anything is. Write down every place they hesitated | getting-started, guided | | |

## W. Installing, upgrading and removing

Every row from Bare, on the system named. The installer is all that is
installed: CLAUDE.md's "The installer is all anybody installs", tried from the
first double-click.

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| W1 | Windows 11: run the `.msi`, compact | Installs without a console window; MeshBench in the Start menu with its icon; opening it shows the Guided start screen; no desktop icon unless asked for | getting-started | | |
| W2 | Windows 11: the bundled `.msi` | As W1, and an emulated board boots with no emulator download offered | getting-started | | |
| W3 | Windows 10 with no WebView2 | Says WebView2 is needed and where it comes from, rather than nothing happening | getting-started | | |
| W4 | Windows: the `.zip`, unpacked to a folder with a space in its path and to a memory stick | `meshbench3.exe` opens the window; the README names it; nothing is written beside the executable | getting-started | | |
| W5 | macOS, Apple silicon: the `.dmg`, dragged to Applications, opened from Launchpad | The first-open warning is the one the install notes describe; the window opens; the Dock shows the MeshBench icon and one entry, not two | getting-started, install notes | | |
| W6 | macOS: `brew install --cask meshbench`, then `meshbench-bundled` | Each installs and opens; the second replaces the first rather than sitting beside it | getting-started | | |
| W7 | Ubuntu 22.04 and 24.04: the `.deb` by double-click and by `apt install ./file.deb` | WebKitGTK arrives as a dependency; MeshBench in the launcher with its icon; the running window groups under that launcher entry | getting-started | | |
| W8 | Debian 12, Fedora and one rolling distribution, with no WebKitGTK: the AppImage | Opens; the map's tiles load (its own TLS module); a file dialog opens; fonts are the brand's, not a fallback | getting-started | | |
| W9 | AppImage started from another directory with a relative path to a saved network | The file opens: the working directory the person was in is honoured | reference-cli | | |
| W10 | Linux: the plain `.tar.gz` on a machine without WebKitGTK 4.1 | `meshbench3` says what is missing in words; `meshbench` still runs headless | getting-started | | |
| W11 | Every system: `meshbench3 -version` and `meshbench -version` after install | The same version, matching the installer's file name | reference-cli | | |
| W12 | Every system: first start from Fresh, offline | The window opens and says what it could not fetch and how big it is; nothing hangs, and going online later needs no restart | M3 When something has not been downloaded | | |
| W13 | Every system: first start from Fresh, online, press Play | A1 and A2 pass here, on the installed build, not on a developer build | getting-started | | |
| W14 | Display at 100%, 150% and 200%, and on a second monitor at a different scale | Sharp text at each; nothing cut off; dragging the window across monitors keeps it readable | none | | |
| W15 | A user name with a space and a non-ASCII letter in it | Caches, settings and saved files all work; every path the window shows is the real one | none | | |
| W16 | A user without administrator rights | Installs per-user where the installer offers it; every in-app download and the Linux VM work without a password prompt, or the window says in words which one cannot | getting-started | | |
| W17 | Upgrade: install the previous release, use it to state Used, then install the candidate over it | Settings, downloads, saved Fields and Breadboards survive; one copy installed, not two; the previous release's window is no longer what the launcher opens | release-channels | | |
| W18 | Upgrade from inside: System, Updates, on the previous release pointed at the candidate's channel | Finds the candidate, fetches it beside the running build, and the next start is the candidate | release-channels | | |
| W19 | Downgrade: the previous release over the candidate, on a Used machine | Either opens the candidate's saved files or says it cannot and why; never corrupts them | none | | |
| W20 | Remove: the system's own uninstall on each system | The application and its launcher entry are gone; the person's saved work, caches and settings are left, as the installed notes say | getting-started | | |
| W21 | Remove everything: after W20, delete the directories in the table at the top | The machine matches Bare: no process, no file under the listed paths, no launcher entry, no Bluetooth or USB device left registered | resources | | |
| W22 | Install again after W21 | Indistinguishable from W1, W5 or W7: nothing remembered | none | | |
| W23 | Two versions side by side: the installed candidate and an unpacked archive of the previous release, started in turn | Each runs; they share the cache without one breaking the other's builds, or the window says the cache is from a newer version | none | | |

## X. When it goes wrong

Break it on purpose, as described, then judge it against "What a failure owes
the person". The Fix column is the one-press way out that should be there.
**Suspect** marks something the code suggests will fail; it has not been tried.

### Downloads and the network

| # | Break it | They should see | Fix offered | Docs | Result | Docs ok |
|---|----------|-----------------|-------------|------|--------|---------|
| X1 | No network, fresh install, press Play | That the build could not be fetched because this computer is offline, not a host name or a socket error | Try again | M3 When something has not been downloaded | | |
| X2 | Pull the network halfway through a build, a board image and an emulator | How far it got; what was waiting is still waiting | Try again, and the run then starts by itself | same | | |
| X3 | GitHub refuses (rate limit) or answers with an error | That GitHub is refusing for now and when it is worth asking again | Try again; carry on with what is here | same | | |
| X4 | A download arrives damaged (serve a wrong file through a proxy) | That the file was not the published one and was thrown away; the bad file is never used later. Suspect 2: the text is "checksum mismatch: got …" | Download it again | resources | | |
| X5 | Disk fills during a download, a save, an export and a capture | How much was needed and how much is free; the previous save is intact. Suspect 1, 2: nothing checks free space | Open Downloads and setup to remove things; choose another place | resources | | |
| X6 | A network that needs a proxy or a sign-in page | That something answered in place of GitHub, not "invalid character '<'" | Try again | tools | | |
| X7 | Map tiles, buildings, weather or terrain server down, one at a time | Which one, and what still works without it; results say what ground they used | Try again; carry on flat, said on every result | M3 | | |
| X8 | Import and live feed: a wrong address, a site that is not a feed, a feed with no nodes | Which of the three it was | Correct the address in place, text kept | importing | | |

### Firmware and boards

| # | Break it | They should see | Fix offered | Docs | Result | Docs ok |
|---|----------|-----------------|-------------|------|--------|---------|
| X9 | Delete a build that nodes are pinned to, then Play | Which nodes, which build | Download it; Use another instead | firmware-library | | |
| X10 | A build that crashes at once, native and emulated | That it crashed, how often, the last thing it said, in the node's own panel and on the map | The known fix; otherwise go back to the build that worked | M3 When a board keeps crashing | | |
| X11 | A crash with no known fix | A plain sentence and where to go next. Suspect 3: it only points at the console | Go back to the last build; Copy a report | same | | |
| X12 | A companion image on a repeater, an ESP32 image on an nRF52 board | Refused before it starts, naming what the file is and what the board needs | Show builds for this board | M3 Where firmware comes from | | |
| X13 | A damaged, empty or renamed file through Browse… | What is wrong with the file | Choose another | firmware-library | | |
| X14 | A pull request that does not build; a branch that does not exist; a repository that is private | The three told apart; for a build failure, the compiler's own first error at the top | Copy full log; change the branch in place | M3 When a build fails | | |
| X15 | An emulator missing, removed while in use, or blocked by antivirus | Which emulator, which boards need it | Download it; Run on this computer instead | emulation | | |
| X16 | Kill a node's process, the emulator, and the Linux VM from outside while running | The node shows stopped, with why; the others carry on | Start it again | M3 | | |
| X17 | A third emulated board on a bench that takes two | Why the limit is there, and which board went back | Swap: choose which one stays | M3 Running a node on a real board | | |
| X18 | A firmware start that never finishes | After 90 seconds, which nodes did not come up. Suspect 3: the Guided flow says so with no button | Start those again; carry on without them | guided | | |
| X19 | An update over Bluetooth stopped halfway; a wrongly signed package | The board is still usable, or how to get it back; the refusal in words, not an opcode. Suspect 2 | Resume; Put the maker's back | M3 | | |

### Phones, ports and other programs

| # | Break it | They should see | Fix offered | Docs | Result | Docs ok |
|---|----------|-----------------|-------------|------|--------|---------|
| X20 | Bluetooth off, absent, or permission refused (macOS asks once) | Which of the three | Open the system's Bluetooth settings; Use Wi-Fi instead | app-development | | |
| X21 | Two nodes offered over one computer's Bluetooth | Which node has it now | Stop that one and serve this one | app-development | | |
| X22 | Wrong pairing number typed on the phone; phone walks away mid-message | What the phone will show, and what to do on it | Show the number again; Connect again | app-development | | |
| X23 | Plug in over USB on a machine without USB/IP | What cannot be done here and what can. Suspect 3, and against the installer rule: it names a package to install by hand | Fetch it; Use Wi-Fi or a serial port instead | app-development | | |
| X24 | A TCP port already taken; a firewall in the way (Windows asks) | The port, and the program holding it if known | Use another port | app-development | | |
| X25 | Two apps attach to one companion | Who holds it | Drop them | app-development | | |
| X26 | Wireshark, an SDR program or a debugger not installed | What it is for and where it comes from | Save to a file instead | tools | | |

### Files, settings and the window itself

| # | Break it | They should see | Fix offered | Docs | Result | Docs ok |
|---|----------|-----------------|-------------|------|--------|---------|
| X27 | Open a file that is damaged, empty, not a network, or written by a later MeshBench | Which of the four; the bench that was open is still open | Check for updates (later version); choose another | fixtures | | |
| X28 | Open a file naming a build or board image this computer has not got | Exactly what is missing | Download; Use another instead | fixtures | | |
| X29 | Save to a read-only folder, a full disk, or a memory stick pulled out | That it was not saved; the unsaved dot stays | Save somewhere else | fixtures | | |
| X30 | A damaged settings file | That settings could not be read and are at their defaults; the old file is kept. Suspect 1: it is printed to a terminal the person never sees | Start with fresh settings | settings | | |
| X31 | Kill MeshBench mid-run, start it again | That it did not close properly; the bench as last kept; no nodes left running from before | Restore; Start clean | M3 | | |
| X32 | Start a second copy while one is open | Either both work, or the first comes forward and says so | Bring the open one forward | M3 | | |
| X33 | The page itself fails (throw in a panel from the inspector in a development build) | The panel says it failed, and the rest of the window lives. Suspect 1: nothing catches it, so a blank or frozen window | Reload the window, bench kept | none | | |
| X34 | Any refused action, with the person looking elsewhere for ten seconds | The reason is still there. Suspect 1: every message fades after 2.8 s, 5 s with a button, failures included | Close; Copy | none | | |
| X35 | Five things fail at once (network pulled with five downloads going) | One message that names all five. Suspect 1: a new message replaces the one before | Try them all again | none | | |

### Asking for something that cannot work

| # | Break it | They should see | Fix offered | Docs | Result | Docs ok |
|---|----------|-----------------|-------------|------|--------|---------|
| X36 | Play an empty bench; a bench of observers only | That there is nothing to run, and what to add | Add a repeater; Open a network | guided | | |
| X37 | Watch a message travel with no companions, and with one | What is missing. Suspect 3: "Place one first" has no button | Add a companion here | guided | | |
| X38 | Compare builds with none, and with one | How to get a second. Failed as D11 | Get another release, then carry on in the same step | guided | | |
| X39 | Message two nodes with no path between them | That no route exists, and which gap is the nearest to closing, not only "Not at … yet" | Why can't these two hear each other? | guided | | |
| X40 | A message that is lost on the air | After a sensible wait, that it was lost, where, and why | Send it again; Show where it died | guided, debugging | | |
| X41 | An experiment with no senders, no time, or one arm; a sweep that would take hours | What is missing; how long it will take, before it starts | Fill it in for me; Fewer runs | experiments | | |
| X42 | Coverage, routes or links over flat ground because terrain was refused | On the result itself: this is the kindest answer, and why | Download the ground and work it out again | studies | | |
| X43 | A form filled with letters for a number, a height of 9000, a comma for a decimal point, a blank | Beside the field, before sending, with what it takes | The nearest value that works | none | | |
| X44 | Reset, Delete, Clear, Wipe and Close, each pressed by accident | Asked first, or undone in one press. B10 failed: Reset does neither | Undo | M3 | | |

### The help itself

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| X45 | Search the manual for the exact words of ten of the messages above | Each is found, with the way out beside it | all | | |
| X46 | "Save the log for a bug report" after a failure | One file, with version, system and the failure in it, and no position, key, password or message text the person did not agree to send | M3 | | |
| X47 | Show ten of the messages to somebody who does not know MeshBench: "what happened, and what would you press?" | Eight of ten right first time | none | | |

## Y. Gaps in the sections above

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| Y1 | Place, rename, move and delete a node from its form, by keyboard alone | `nodes.list` agrees; delete asks or can be undone | M3 | | |
| Y2 | Select several nodes: change, move and delete them together | All of them and only them; the count is stated first | M3 | | |
| Y3 | Undo after each kind of change: place, delete, move, build, radio, import | One step back each time, or the window says this one cannot be undone before it is done | M3 | | |
| Y4 | Names: 32 characters, emoji, Gaelic and Cyrillic letters, two the same, a leading space | Drawn whole or cut with "…"; two the same refused; saved and reopened unchanged | none | | |
| Y5 | Sleep the computer mid-run and mid-download; wake it | Clock and downloads carry on; phone and USB connections come back or say they dropped | none | | |
| Y6 | No usable GPU; a GPU driver that fails | Same answers, slower, and it says which is in use | settings | | |
| Y7 | The slowest machine claimed to be supported: 8 GB, two cores | Fife strict runs; a network too large for it is warned about before it starts | getting-started | | |
| Y8 | Wayland and X11; a second monitor unplugged with a popped-out panel on it | Windows open where they can be reached | M3 Windows beside the main one | | |
| Y9 | Screen reader, contrast, reduced motion, and the map in the three common kinds of colour blindness | Controls named; links and node kinds told apart without colour | none | | |
| Y10 | A trackpad (pinch, two-finger pan); keyboards where `/` or `?` needs Shift | Every gesture and shortcut has a way that works | none | | |
| Y11 | A system set to another language, decimal comma, 12-hour clock and a non-UK time zone | Numbers are read and written the same way throughout; files move between machines unchanged | none | | |
| Y12 | Watch the network from a fresh start, touching nothing | Only what the manual says is asked for; no update check before Allow; no name, position or file sent anywhere | settings | | |
| Y13 | Windows SmartScreen and Defender, macOS Gatekeeper, on the real downloaded installer | What the person will see is in the manual, with a picture | getting-started | | |
| Y14 | Every progress display over ten seconds | Says what it is doing and how far along; can be stopped; stopping leaves nothing half-done | M3 | | |
| Y15 | Every technical word a newcomer meets in Guided (dBm, SNR, hop, flood, companion, seed) | Explained where it appears | guided, concepts | | |
| Y16 | A network and settings saved by the older window | Open here with nothing lost | fixtures | | |
| Y17 | `meshbench workbench` and MeshBench open together | No fight over the cache, ports or settings | getting-started | | |
| Y18 | A file made to do harm: a path with `..`, a huge number of nodes, a script in a node's name | Refused or drawn as plain text | none | | |

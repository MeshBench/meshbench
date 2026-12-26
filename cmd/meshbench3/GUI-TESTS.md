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
| A1 | Start on an empty cache and empty settings | Guided start screen; Setup opens by itself within seconds, naming what is needed (`setup.check`) | getting-started | Linux pass, Mac pass, Windows pass. Guided start screen; the chip names what is missing. A node panel is already open that nobody asked for. Fixed: Starts with nothing selected. | stale: getting-started to check in U1 |
| A2 | Needs dialog: Download | Each named download runs with progress; its row turns ready (`resource.list`) | M3 When something has not been downloaded | Linux pass, Mac pass, Windows pass. Three builds fetched, 56 of 56 running. Fixed: A second run from a clean install found three faults, all fixed: fetching something twice left a job that never finished; a Play that failed showed why for three seconds only; and starting one node could hold everything up while it downloaded. Star, with a build missing, then played 30 times out of 30. | ok |
| A3 | Needs dialog: Not now, then Play | Refused in words naming what is missing; nothing starts (`firmware.needed`) | M3 When something has not been downloaded | Linux pass, Mac not run, Windows pass. Play alone starts nothing; the notice names what is missing and who waits. | ok |
| A4 | Needs dialog: Stop waiting, during a download | Download stops; Try again resumes | M3 same | Linux pass, Mac not run, Windows pass. Tried again with the right button. |  |
| A5 | Download bar: Try again after a failed download (network off) | Says why it failed; succeeds when the network is back | resources | Linux pass, Mac not run, Windows pass. The build download says why and offers Try again. Emulator downloads show a long raw web address instead. Fixed: The same words for both. |  |
| A6 | Terrain question, never answered: open a Field | Ground chip says bare earth and why; `sim.state` `warm_held` true | M3 same; settings | Linux pass, Mac not run, Windows pass. The question is gone: a fresh start downloads terrain at once, 39 requests without a click. The manual says every download is named first. Fixed: The manual says when terrain is fetched, and where to stop it. |  |
| A7 | Start with `-fixture` of a shipped network | Opens that network, Full or Guided as last left | reference-cli | Linux pass, Mac not run, Windows pass. |  |
| A8 | Start a second time | Opens as last left: mode, bench, layout, text size (`view.list`) | M3 Guided and Full | Linux pass, Mac pass, Windows pass. Benches return. The window opens in Guided whatever it was left in, because a setting decides it. Fixed: Opens as it was left. |  |
| A9 | Start with a fixture file that is not JSON | Refused in words; the window still opens | fixtures | Linux pass, Mac not run, Windows pass. A damaged file given at start opens an empty bench and says nothing. Fixed: Says the file could not be opened and why, and keeps the message. |  |

## B. The top bar, in both modes

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| B1 | Guided / Full switch | Rail, mode row and Reset appear in Full only; selection kept | M3 Guided and Full | Linux pass, Mac pass, Windows pass. | stale: names five modes, there are six (System) |
| B2 | Mode row: Build, Run, Explain, Compare, Connect, System | Each shows its groups; the first item opens | M3 Guided and Full | Linux pass, Mac pass, Windows pass. Six modes, each opens its first tool. |  |
| B3 | Every rail item in every mode (38 of them) | Each opens its own panel, none blank; none marked new that is not | M3 Guided and Full | Linux pass, Mac pass, Windows pass. 38 tools, none blank. Power and solar is still marked new. | stale: same |
| B4 | Bench tabs: Field tab, a second Field, the Breadboard tab | The front bench changes; transport and status follow it | M3 Field and Breadboard | Linux pass, Mac pass, Windows pass. |  |
| B5 | Unsaved dot on a tab after a change, and after a script's change | Dot shows both times; gone after Save | M3 Field and Breadboard | Linux pass, Mac not run, Windows pass. |  |
| B6 | New bench: each of the choices (real network, empty over a place, Fife strict, Scotland, empty breadboard, each template, a saved breadboard) | Each opens what it says (`session.snapshot`) | M3 Field and Breadboard | Linux pass, Mac pass, Windows pass. Everything opens, but "Start empty over a place" shows a raw form titled New (project) that says it will throw away what is loaded. It opens a new tab. Fixed: Asks where, and starts. |  |
| B7 | Start screen button | Guided home, flows listed | M3 Guided and Full | Linux pass, Mac pass, Windows pass. |  |
| B8 | Play / Pause, and Space | Clock runs and stops (`sim.state` `playing`); firmware started first if down | M3 Watching a run | Linux pass, Mac not run, Windows pass. |  |
| B9 | One step | Time advances one step (`sim.state` `now_ms`) | M3 Watching a run | Linux pass, Mac not run, Windows pass. |  |
| B10 | Reset (Full) | Asks first; time back to zero, counters cleared | M3 Watching a run | Linux pass, Mac pass, Windows pass. Reset restarts the run at once, with 56 nodes running, and asks nothing. Fixed: Asks first. | missing |
| B11 | Speed list, each value | `sim.state` speed matches; tooltip about emulated boards true | timing | Linux pass, Mac pass, Windows pass. Measured 1.0x, 4.0x and 16.0x. |  |
| B12 | Boards in step / Boards free running | `emu.lockstep` state flips; chip wording matches | M3 Boards in step | Linux pass, Mac not run, Windows pass. In step and free running both kept pace. |  |
| B13 | Fast physics / Full chain chip (Full, Field) | `rf.mode` flips; tooltip describes the other | rf-simulation | Linux pass, Mac not run, Windows pass. |  |
| B14 | Ground chip | Opens Terrain and buildings; wording matches `terrain.ground` | M3 When something has not been downloaded | Linux pass, Mac pass, Windows pass. The test network's terrain was already here, so the chip had nothing to say. |  |
| B15 | Job chips while work runs; Stop on a capture chip | Chip opens Events and jobs; Stop ends the capture (`capture.stop`) | none | Linux pass, Mac pass, Windows pass. |  |
| B16 | Recompute, when links are stale | Links re-measured (`links.recompute`), chip goes | none | Linux pass, Mac pass, Windows pass. |  |
| B17 | System button | System screen opens; Back to the bench and Escape return | settings | Linux pass, Mac not run, Windows pass. Two buttons are both called System. Fixed: One is now Settings. |  |
| B18 | ? button and the ? key | Help opens and closes; More help opens the manual | M3 Help and the manual | Linux pass, Mac not run, Windows pass. | ok |
| B19 | Ctrl N, O, S, Shift S, W, Q; Ctrl K and / | Each does what the File menu says; search opens | M3 Help and the manual | Linux pass, Mac pass, Windows pass. Escape did not close several dialogs. Fixed: Escape closes them all now. |  |
| B20 | Status line | Names the front bench, its nodes, time and seed, and agrees with `sim.state` | none | Linux pass, Mac pass, Windows pass. |  |

## C. The File menu and its dialogs

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| C1 | New bench | The chooser of B6 | M3 Field and Breadboard | Linux pass, Mac pass, Windows pass. |  |
| C2 | Open…: your networks, shipped ones, saved breadboards | Each opens; sizes and rules shown are true | fixtures | Linux pass, Mac not run, Windows pass. |  |
| C3 | Open…: Open a file from elsewhere… | System picker; the file opens | fixtures | Linux pass, Mac pass, Windows pass. Needs the real window's file dialog; this run served the page to a browser. |  |
| C4 | Open…: Bring in a real network | Goes to Import from CoreScope | importing | Linux pass, Mac pass, Windows pass. |  |
| C5 | Save on your own network; Save on a shipped one | First saves in place; second asks for a name | fixtures | Linux pass, Mac pass, Windows pass. What came back was the nodes alone: messages, checks, study area, seed and calibration were gone. Fixed: The whole study is saved. |  |
| C6 | Save as… with a new name, and with a name already taken | Saved; the second asks before replacing | fixtures | Linux pass, Mac pass, Windows pass. Save as over an existing name replaces that file without asking. A 58-node network was overwritten. Fixed: Asks before replacing. Trying again found another way in, when a script had opened another network in between: fixed too. |  |
| C7 | Save this run's numbers | A file is written and can be read (`run.save`) | results | Linux pass, Mac pass, Windows pass. Asks for a name, then says where it saved. |  |
| C8 | Recent list | Opens each; a file that has gone says so | none | Linux pass, Mac pass, Windows pass. |  |
| C9 | Close this bench with unsaved changes: Save first, Don't save, Cancel | Each does that; firmware stopped on close (no child process left) | M3 Field and Breadboard | Linux pass, Mac pass, Windows pass. Asks properly. Wording: "all 1 nodes". Fixed: Reads "its one node". |  |
| C10 | Close the last bench | The nothing-open screen, with New bench and Open… | none | Linux pass, Mac pass, Windows pass. |  |
| C11 | Settings | Opens System | settings | Linux pass, Mac pass, Windows pass. |  |
| C12 | Quit with firmware and an emulated board running | Window closes; no MeshCore, QEMU or Renode process remains | none | Linux pass, Mac pass, Windows pass. Asks about unsaved work, then leaves nothing running. |  |

## D. Guided flows

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| D1 | Start screen: each flow card, and the three "Or open" buttons | Each starts its flow or opens its network | first-simulation | Linux pass, Mac not run, Windows pass. | missing: the manual has one sentence on Guided and none of the six flows |
| D2 | Will a repeater here work?: click the map | A ghost site; step two offers kits | first-simulation | Linux pass, Mac not run, Windows pass. |  |
| D3 | Same: each kit, and "Something else" | A node is placed with that kit (`nodes.list`) | first-simulation | Linux pass, Mac not run, Windows pass. |  |
| D4 | Same: read the answer | Links in both directions agree with `link.pair` | first-simulation | Linux pass, Mac not run, Windows pass. |  |
| D5 | Same: Show the ground it covers | Raster drawn (`coverage.compute`), no-data share stated | studies | Linux pass, Mac not run, Windows pass. |  |
| D6 | Same: Open it as a node; Keep it; Remove it and try another spot | Node panel opens; kept node survives Done; removed node is gone | first-simulation | Linux pass, Mac not run, Windows pass. |  |
| D7 | Watch a message travel: pick From and To, type, send | Firmware starts, message sent (`companion.send`), hops light, the story names each relay | first-simulation | Linux pass, Mac not run, Windows pass. It hung on a paused run before. Fixed: Plays the run first (69059d37). |  |
| D8 | Same: Send it again | A second message, new packet id | first-simulation | Linux pass, Mac pass, Windows pass. Fixed: Trying again found an experiment in the way of it, with nothing said: it now says so, with Stop the experiment. |  |
| D9 | Why can't these two hear each other?: click a link | Verdict in words, both directions | concepts | Linux pass, Mac pass, Windows pass. Verdict and both budgets right. The same link reads 0.9 dB in the verdict and 0.8 dB in the table. Fixed: Rounded once. |  |
| D10 | Same: Open the link tools | Link panel opens on that pair | M3 Routes | Linux pass, Mac not run, Windows pass. |  |
| D11 | Is my firmware change better?: Build A, Build B, a test, run | Experiment defined and run (`experiment.state`); verdict with spread | experiments | Linux pass, Mac pass, Windows pass. With one build in the library it says to pick two and offers no way to get another. Fixed: Get another release, and it carries on. |  |
| D12 | Same: Open the full results | Compare › Experiment, Results | experiments | Linux pass, Mac pass, Windows pass. Fixed: Trying again found the last network's experiment left on show after opening another: fixed. |  |
| D13 | Try an idea quickly | A Breadboard opens | M3 Field and Breadboard | Linux pass, Mac not run, Windows pass. |  |
| D14 | Connect my phone app | Walks to a companion's Connect tab | M3 Running a node on a real board | Linux pass, Mac not run, Windows pass. |  |
| D15 | Back, Done, Start over in every flow, at every step | No step is lost or doubled; Done returns to the start screen | none | Linux pass, Mac pass, Windows pass. |  |
| D16 | Each flow with nothing downloaded | The flow says what is needed and offers it | M3 When something has not been downloaded | Linux pass, Mac not run, Windows pass. Names what is needed and offers it. |  |

## E. The Field map

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| E1 | Pan, wheel zoom, Fit | Camera moves; Fit shows every node | none | Linux pass, Mac pass, Windows pass. |  |
| E2 | Click a node; click a link; click empty ground | Node panel, link panel, selection cleared (`nodes.select`) | none | Linux pass, Mac pass, Windows pass. |  |
| E3 | Tools: move, box select, measure | A dragged node lands where dropped (`nodes.move`); a box selects those inside; measure gives distance and bearing (`map.measure`) | none | Linux pass, Mac pass, Windows pass. |  |
| E4 | Map ▾: Links, Labels, Traffic, Coverage, Terrain, Buildings, Regions | Each layer shows and hides (`map.layer`); kept across restart | none | Linux pass, Mac pass, Windows pass. |  |
| E5 | Basemap styles | Each loads (`style.load`); offline says so | none | Linux pass, Mac pass, Windows pass. |  |
| E6 | × Clear on a coverage raster | Raster gone (`coverage.clear`) | studies | Linux pass, Mac pass, Windows pass. |  |
| E7 | Right-click ground: Place a node here; Try a new repeater here; Measure from here; Coverage of this view; Centre the map here; Fit the whole network | Each does that | none | Linux pass, Mac pass, Windows pass. |  |
| E8 | Right-click a node: Send a message from here; Coverage from here; Routes to…; Routes through here; Link to another node…; Change its build; Open in its own window; Show only who hears it; Try it on a Breadboard; Remove from the network | Each does that; Remove asks first | none | Linux pass, Mac pass, Windows pass. Eleven choices. Remove from the network acts at once, as K21. Fixed: As K21. |  |
| E9 | Right-click a link: Why is this link like this?; Full terrain profile; Pin a measured loss | Each opens the right panel; a pin shows on the link (`link.pin`) | none | Linux pass, Mac pass, Windows pass. |  |
| E10 | Traffic while playing | Relays light the links they cross; trails match `events.recent` | M3 Watching a run | Linux pass, Mac pass, Windows pass. |  |
| E11 | A network of 300 nodes | Map stays usable; view still updates several times a second | none | Linux pass, Mac not run, Windows pass. 378 nodes: answers in 0.06 s. |  |

## F. Full › Build

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| F1 | Select and arrange: Find a node by name, pick a hit | Selected and centred (`nodes.search`) | none | Linux pass, Mac pass, Windows pass. |  |
| F2 | Same: filter chips; Keep only these; Remove these; Cancel | Counts true; each asks first; `nodes.list` matches after | none | Linux pass, Mac pass, Windows pass. A box picks what is inside; Keep only these and Remove these appear. |  |
| F3 | Import from CoreScope: address, Look | Preview with counts (`import.fetch`); a wrong address says why | importing | Linux pass, Mac pass, Windows pass. A mistyped address shows "unsupported protocol scheme"; a site that is not a CoreScope shows raw web-page code. Fixed: Says which of the three it was, in words. |  |
| F4 | Same: Set the study area; Bring them in / In place of what is here; Bring N nodes in | Nodes arrive as chosen (`import.commit`) | importing | Linux pass, Mac not run, Windows pass. 71 nodes brought in, with what was left out and why. |  |
| F5 | Same: How much traffic to read, read regions, Apply them | Regions read from traffic (`infer.run`) and applied (`infer.apply`) | importing | Linux pass, Mac pass, Windows pass. Reads real traffic, but shows progress as "700000%" and did not finish in 30 seconds. Fixed: Shows a count. |  |
| F6 | Study area: search a place, Find, Add, × | Area drawn (`boundary.list`) | importing | Linux pass, Mac pass, Windows pass. |  |
| F7 | Same: Remove them, keep the margin; Use a GeoJSON file instead | Nodes outside go (`boundary.prune`); a file loads, a bad one says why | importing | Linux pass, Mac pass, Windows pass. 71 to 66 nodes, and says so. |  |
| F8 | Hardware and antenna: board, antenna, aim, card for one node and for many | `node.set_board`, `node.antenna`, `node.aim`, `node.card` agree | concepts | Linux pass, Mac pass, Windows pass. Search finds this for "yagi", but no antenna type can be chosen anywhere in the window. Fixed: Antenna and gain are on the node's panel. |  |
| F9 | Radio and regions: preset, regions, default scope, flood permission | `node.radio`, `node.regions` agree after firmware restarts | concepts | Linux pass, Mac pass, Windows pass. |  |
| F10 | Firmware and boot: start, stop, wipe, what a node is told at boot | `firmware.state`; `provisioning.get` | M3 Where firmware comes from | Linux pass, Mac pass, Windows pass. |  |
| F11 | Terrain and buildings: Download the whole area; Stop | Tiles fetched (`terrain.prefetch`), job listed, Stop cancels | settings | Linux pass, Mac pass, Windows pass. |  |
| F12 | Same: buildings on this machine, Use these, Turn off; source, Fetch for this area | `rf.environment` matches; fetch listed in `environ.list` | settings | Linux pass, Mac pass, Windows pass. Starts, but did not finish inside two and a half minutes and shows no size or progress to judge by. Fixed: Shows how far it has got, and can be stopped. |  |
| F13 | Coverage: One node, The whole network, A planning question; Show it on the map; What it adds up to | Rasters computed; totals stated with the no-data share | studies | Linux pass, Mac pass, Windows pass. The map left out the clutter loss every link is charged, 25 dB, and painted service that is not there. Fixed: Charged as every link is, and with the buildings where they are loaded. |  |
| F14 | RF physics: mode, realism, correction, GPU, seed, pinned links | `rf.mode`, `rf.realism`, `rf.excess_loss`, `gpu.state`, `sim.seed` agree | rf-simulation | Linux pass, Mac pass, Windows pass. |  |

## G. Full › Run

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| G1 | Clock: Play/Pause, One step, Speed, Apply them now, Start again (Cancel and confirm) | `sim.state` agrees each time | M3 Watching a run | Linux pass, Mac pass, Windows pass. |  |
| G2 | Run to: each preset, a typed time, a time already past | Runs to it and stops; a past time is refused in words | M3 Watching a run | Linux pass, Mac pass, Windows pass. |  |
| G3 | Schedule: + Something happens (who, what, says, at, how often) | Fires at that time in the run (`events.recent`) | testing | Linux pass, Mac pass, Windows pass. |  |
| G4 | Checks: + Pass condition (each condition, at least / at most); Check now | Verdict matches `assert.check` | testing | Linux pass, Mac pass, Windows pass. |  |
| G5 | Send a packet: raw, advert, channel message | On the air (`sim.inject`, `companion.advert`, `companion.send`) | none | Linux pass, Mac pass, Windows pass. |  |
| G6 | Change many nodes: command, to whom, Send | Every chosen node receives it (`fleet.send`), replies listed | testing-repeaters | Linux pass, Mac pass, Windows pass. States the count, replies listed. |  |
| G7 | Same: regions every node holds; relays them; refuses them | `nodes.regions`, `nodes.allow_flood` agree | testing-repeaters | Linux pass, Mac pass, Windows pass. |  |
| G8 | Consoles: pick a node, type, read | Reply shown; same as `console.read` tail | debugging | Linux pass, Mac pass, Windows pass. |  |
| G9 | Live feed: address, how far back, Fetch; Off / Every hour | Receptions listed (`feed.pull`); Off stops it | M3 What the real network heard | Linux pass, Mac pass, Windows pass. Address "nonsense" puts a raw error in the status line. Fixed: As F3. |  |
| G10 | Checkpoints: name, Keep this moment; Go back; Open it | `session.checkpoints` lists it; restore returns nodes and time | none | Linux pass, Mac pass, Windows pass. Going back brings the nodes back but replays with no firmware running. The panel promises the firmware lives through it again. Fixed: Replays with its firmware up. |  |
| G11 | Events and jobs: Stop, Try again, Show in the Dock, Save to a file… | Job cancelled (`job.cancel`); file holds the events (`events.dump`) | none | Linux pass, Mac pass, Windows pass. Saving asks for "The full path to write to". Fixed: Uses the system's own save dialog. |  |

## H. Full › Explain

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| H1 | Packet: open one from the timeline; Every field, in the Dock | What every node did with it (`packet.open`) | debugging | Linux pass, Mac pass, Windows pass. |  |
| H2 | Who relayed it | Relay list matches `packet.journey` | debugging | Linux pass, Mac pass, Windows pass. |  |
| H3 | Link budget and profile: From, To; The full budget and terrain cut | Both directions, term by term (`link.pair`, `link.profile`) | concepts | Linux pass, Mac pass, Windows pass. |  |
| H4 | Why: the full budget | Verdict and numbers agree with `link.result` | concepts | Linux pass, Mac pass, Windows pass. |  |
| H5 | Routes: From, To, Find routes; Draw them on the map | Paths best first (`plan.routes`), drawn | M3 Routes | Linux pass, Mac pass, Windows pass. |  |
| H6 | Waterfall: take one at a node; Copy | Picture of what it heard (`waterfall.capture`) | waveform | Linux pass, Mac pass, Windows pass. |  |
| H7 | Scoreboard: every column sorts both ways | Rows equal `nodes.stats` | results | Linux pass, Mac pass, Windows pass. |  |
| H8 | Debug a node: Debugger tick; Copy the command | Node held (`node.debug`); the copied command attaches | debugging | Linux pass, Mac pass, Windows pass. |  |
| H9 | Capture: Record to a file; Watch live in Wireshark; Stop | pcapng opens in Wireshark with our dissector | tools | Linux pass, Mac pass, Windows pass. |  |

## I. Full › Compare

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| I1 | Experiment, Set up: tick builds, Compare these | Arms defined (`experiment.state`) | M3 Setting up an experiment | Linux pass, Mac pass, Windows pass. |  |
| I2 | Same: a setting at several values; Cross | Arms multiply as stated | experiments | Linux pass, Mac pass, Windows pass. |  |
| I3 | Same: senders (Add, All), seeds, run length, sent at, apart, size, region; Use these | Each stored (`experiment.senders`, `experiment.seeds`) | M3 Setting up an experiment | Linux pass, Mac pass, Windows pass. |  |
| I4 | Run N runs; Stop | Cells run one after another; Stop ends cleanly | experiments | Linux pass, Mac pass, Windows pass. Fixed: Trying again found that stopping called its own nodes failed and put its progress back: fixed. |  |
| I5 | Results and Runs tabs; Export… | Difference with its spread; file matches `experiment.results` | results | Linux pass, Mac pass, Windows pass. |  |
| I6 | With an emulated node on the bench | Says before running that the same seed will not repeat | native-vs-emulated | Linux pass, Mac not run, Windows pass. Refuses a run that could send nothing, and explains why a board's run cannot be repeated. |  |
| I7 | Power and solar: per node and per build; Run the year; Show the year anyway; Run it again | Charge per day; a year on battery and panel (`power.year`) | M3 A year on solar | Linux pass, Mac pass, Windows pass. Charge per day shows. The year on solar says it is not finished, and the verb tells people to set an environment variable. Fixed: Finished, checked against PVGIS, and on for everybody. Fetches the measured sunshine for the place. |  |
| I8 | Load sweep: node, run | Rising load until it gives up (`sweep.run`) | studies | Linux pass, Mac pass, Windows pass. |  |
| I9 | Against the real network: address, how far back, Fetch | Predicted against heard (`validate.compare`) | M3 What the real network heard | Linux pass, Mac pass, Windows pass. Fetched 3,063 real receptions and said in words that they belong to another network. |  |
| I10 | Same: Correct it; Back to the default | `validate.calibrate` changes `rf.excess_loss`; default restores it | M3 What the real network heard | Linux pass, Mac pass, Windows pass. Stays off until there is something to correct by. |  |

## J. Full › Connect

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| J1 | Connect an app: go to a companion's Connect tab | Lands there | none | Linux pass, Mac pass, Windows pass. |  |
| J2 | Network: each board's Bluetooth and Wi-Fi listed | Agrees with `bluetooth.state`, `wifi.state` | emulation | Linux pass, Mac pass, Windows pass. Says exactly what it needs. |  |
| J3 | Fault injection: Deliver a frame (hex, or a packet the run heard) | Node receives it (`radio.deliver`) | debugging | Linux pass, Mac pass, Windows pass. |  |
| J4 | Same: Send raw bytes to a companion; Send rubbish | Sent (`companion.raw`); the node survives rubbish | debugging | Linux pass, Mac not run, Windows pass. The node survives rubbish. |  |
| J5 | SDR source: Use real SDR software; Copy | rtl_tcp address served (`sdr.serve`); unticking stops it | sdr-observer | Linux pass, Mac pass, Windows pass. |  |
| J6 | Board: screen, keys, buttons, touch, reset | The emulated board responds (`board.press`, `board.reset`) | board-view | Linux pass, Mac pass, Windows pass. |  |

## K. A node's panel (Field and Breadboard alike)

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| K1 | Overview on a stopped node: Start | Running (`firmware.state`) | none | Linux pass, Mac pass, Windows pass. |  |
| K2 | Overview: Restart now; Coverage from here; Send an advert (repeater and companion); Change build; Put a test packet on the air | Each does that | none | Linux pass, Mac pass, Windows pass. |  |
| K3 | Overview after a crash, and for a board that restarts without a word: the note, Go back to, Copy the report | Names the crash or counts the restarts; going back starts the build before (`node.previous_firmware`) | M3 When a board keeps crashing | Linux pass, Mac pass, Windows pass. The one-press fix turned a restart loop into a board that transmits. |  |
| K4 | Messages (companion): Open its chat; channel list; + channel; Direct; send | Message sent and shown as delivered (`companion.state` `recent`) | none | Linux pass, Mac pass, Windows pass. |  |
| K5 | Messages: Scope; Refresh contacts; Reconnect; ⚙ settings, change two, Send | `companion.scope`, `companion.refresh`, `companion.configure` agree | none | Linux pass, Mac pass, Windows pass. |  |
| K6 | Radio: Step once and ask the node; Ask again; Change preset; Aim antenna; Detailed physics here; Its strongest link | Radio as the firmware reports it (`node.radio`) | concepts | Linux pass, Mac pass, Windows pass. Fixed: Trying again found 62.5 kHz read back as 62: fixed. |  |
| K7 | Console: type a command; Save on the node; Add to its start-up script; Type them again and save | Reply shown; settings survive a restart | debugging | Linux pass, Mac pass, Windows pass. Commands work. No Save on the node or Add to its start-up script was offered. Fixed: Says what is not saved, with Save on the node. |  |
| K8 | Output: which output, search, Following / Paused, Open in its own window | Lines equal `node.output` | debugging | Linux pass, Mac pass, Windows pass. |  |
| K9 | Output on a defmt build with Symbols set, and without | Whole lines with level and time; without, the text alone | M3 Where firmware comes from | Linux pass, Mac not run, Windows pass. Repeated. |  |
| K10 | Power: battery kind and capacity, USB, panel with facing and tilt | Agrees with `node.energy`; live battery falls on the run's clock | M3 Instruments on the Breadboard | Linux pass, Mac pass, Windows pass. |  |
| K11 | Connect: Phone over Bluetooth; Phone or computer over Wi-Fi; Computer over USB; Computer over a serial port | Each serves (`bench.serve`) and a real client attaches; Drop them ends it | M3 Running a node on a real board | Linux pass, Mac pass, Windows pass. Bluetooth, Wi-Fi and serial work on Linux. USB shows a usbip:// address and nothing on what to do next. On a Mac, Bluetooth crashes the application. Fixed: USB plugs in without a package; Bluetooth no longer closes the Mac application. The password prompt still needs a person. |  |
| K12 | Device: Runs on (This computer / A real board, emulated), board and build lists, Download | Node changes backend; missing tools named | M3 Running a node on a real board | Linux pass, Mac not run, Windows pass. T114 boots with its screen. |  |
| K13 | Device: the live screen; Hold this frame / Follow it live; Save a copy…; press each button | Picture is the board's own (`board.screenshot`) | M3 The board's own screen | Linux pass, Mac not run, Windows pass. Pressing a button that does not exist is also accepted. Fixed: An unknown pin is refused, and the ones there are named. |  |
| K14 | Device: Card in the slot; Wipe (Cancel and confirm) | `node.card`; wiped node boots fresh | none | Linux pass, Mac pass, Windows pass. |  |
| K15 | Device (nRF52): what it holds beneath the application; Put the maker's back… | `node.bootloader`; restore answers the maker's | emulation | Linux pass, Mac not run, Windows pass. |  |
| K16 | Device (nRF52): Bluetooth, PIN, Connect, Update over Bluetooth…, Stop the update, Reset the board, Fetch the bootloader | Legacy and Secure DFU both complete; wrong package refused by name | emulation | Linux pass, Mac not run, Windows pass. 650 kB took nine minutes. Afterwards the board answers with the new version. Fixed: Says how long is left. |  |
| K17 | Device (ESP32): Wi-Fi joined, Open web page | The board's own page opens (`wifi.state`) | emulation | Linux pass, Mac not run, Windows pass. A build with the wrong Wi-Fi password was refused, and the panel says why. |  |
| K18 | Device: USB, Plug it in / Unplug / Stop serving | The operating system sees a serial device (`usb.state`) | emulation | Linux pass, Mac not run, Windows pass. Says to install a package by hand. Fixed: No package needed. |  |
| K19 | Device (Linux build): Own wiring, each field, Save | `node.linux` holds it; kept in the saved fixture | M3 A build for a Linux board | Linux pass, Mac pass, Windows pass. Set by script; not through the form. |  |
| K20 | Device: Change them for every node (provisioning); Debugger; Copy | `provisioning.set`; `node.debug` | debugging | Linux pass, Mac pass, Windows pass. |  |
| K21 | More: every verb listed opens its form | Form opens with this node filled in | none | Linux pass, Mac pass, Windows pass. Delete removes the node on one click: no question, no undo, no message. Fixed: Undo. |  |
| K22 | ⧉ pop the panel out | Its own window, still live | M3 Windows beside the main one | Linux pass, Mac pass, Windows pass. Asked for; a second window needs the real application. |  |

## L. Links and the inspector

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| L1 | Link panel: From and To lists | Both directions shown, and they differ where they should | concepts | Linux pass, Mac pass, Windows pass. |  |
| L2 | Pin a measured loss; Change the measured loss; Back to the model | `link.pin`, `link.unpin`; the link's colour follows | none | Linux pass, Mac pass, Windows pass. |  |
| L3 | Routes through here | Routes listed and drawn | M3 Routes | Linux pass, Mac pass, Windows pass. |  |
| L4 | Inspector name field | Node renamed everywhere (`nodes.list`) | none | Linux pass, Mac pass, Windows pass. No way to rename a node on the map. Search for "rename" finds a firmware action. Fixed: Name on the panel, and node.rename. |  |
| L5 | Inspector's verb list | Each opens its form | none | Linux pass, Mac pass, Windows pass. My script could not read the forms here. |  |

## M. The Dock

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| M1 | Tabs: Timeline, Events, Packet, Log, Nodes, Scoreboard, Checks | Each shows its own content | M3 Watching a run | Linux pass, Mac pass, Windows pass. While playing with no traffic yet, the Timeline says "Press Play". Fixed: Says the run is quiet so far. |  |
| M2 | Timeline: click a send and a reception | Packet opens (`packet.open`) | M3 Watching a run | Linux pass, Mac pass, Windows pass. |  |
| M3 | Events: search (a node, collision, flood); Paused with a count of new | Filtered rows; the count is right; resume catches up | M3 Watching a run | Linux pass, Mac pass, Windows pass. |  |
| M4 | Packet: Previous, Next, Close | Steps through packets; fields and hex agree | debugging | Linux pass, Mac pass, Windows pass. Previous, Next and Close. |  |
| M5 | Log | The session's own lines (`ui.said`) | none | Linux pass, Mac pass, Windows pass. The way to the full log is under Record packets, where few would look. Fixed: On the Log tab. |  |
| M6 | Nodes: filter by name, the count chips, every column sorts | Rows equal `nodes.list` | none | Linux pass, Mac pass, Windows pass. |  |
| M7 | Checks: results a script recorded; Clear the results | Rows equal what was recorded (`test.clear` empties) | M3 Checks a script recorded | Linux pass, Mac not run, Windows pass. |  |
| M8 | Record packets ▾: to a file; live in Wireshark | As H9 | tools | Linux pass, Mac pass, Windows pass. |  |
| M9 | Where is the full log?; Export… | Path is real (`log.path`); export written (`logs.export`) | debugging | Linux pass, Mac pass, Windows pass. Asks for a full path. Fixed: As G11. |  |

## N. The Breadboard

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| N1 | Drag from the shelf: Repeater, Companion, Room server, Observer | Each lands as a part (`nodes.list` on the board's session) | M3 Field and Breadboard | Linux pass, Mac pass, Windows pass. |  |
| N2 | Drag a board: T-Deck, Heltec V3, SenseCAP Solar; Every board, search | Part is that board; what it needs is named | M3 Running a node on a real board | Linux pass, Mac pass, Windows pass. Search finds the T114, offers its image, and it boots. |  |
| N3 | Drag the Phone app onto a companion | Phone opens: Chats, Contacts, Advert (flood), Zero hop, Refresh, send, back, close | M3 Field and Breadboard | Linux pass, Mac pass, Windows pass. |  |
| N4 | Start from ▾: A day of real traffic, T-Deck to a phone, Hidden terminal, Chain of five, Star, Ring, Compare two firmwares, Pole to Lucklaw | Each builds its bench; Play makes it work | M3 Field and Breadboard | Linux pass, Mac pass, Windows pass. Every template was run. |  |
| N5 | Test a branch or PR… | The dialog of P16 | M3 Testing a branch or pull request | Linux pass, Mac pass, Windows pass. |  |
| N6 | Clear the bench | Asks; everything gone, firmware stopped | none | Linux pass, Mac pass, Windows pass. Clear the bench asks nothing. Fixed: Undo. |  |
| N7 | Drag two parts together; click the link; the slider; Strong, OK, Weak; Remove link; Done | Loss pinned both ways (`link.pair`); a link too weak says by how much | M3 Field and Breadboard | Linux pass, Mac pass, Windows pass. Strong, OK, Weak, Remove link and Done. Fixed: Trying again found that clicking a label could pick a line crossing under it: the label now takes the click. |  |
| N8 | Send a flood | Firmware up if needed; flood crosses the bench | M3 Field and Breadboard | Linux pass, Mac pass, Windows pass. Send a flood picked the Observer, which cannot send. Fixed: Gone. Traffic starts from a node's own firmware. |  |
| N9 | Zoom −, %, + | Canvas scales; parts stay where they were | none | Linux pass, Mac pass, Windows pass. |  |
| N10 | Instruments: Battery, Solar panel, USB power on a part | Supply set in the session; Remove the battery, Remove the panel, Unplug | M3 Instruments on the Breadboard | Linux pass, Mac pass, Windows pass. |  |
| N11 | Board supply: slots, cell type, mAh, the board's own charger, MPPT, panel | As the board is built; refuses what the board cannot take | M3 Instruments on the Breadboard | Linux pass, Mac pass, Windows pass. |  |
| N12 | Battery runs flat | Node stops when it does; says so | M3 Going flat | Linux pass, Mac pass, Windows pass. Run until flat. |  |
| N13 | Current meter, Airtime, Signal scope | Readings come from `node.channels`, none invented | M3 Instruments on the Breadboard | Linux pass, Mac pass, Windows pass. Drop onto the bench. Dropped on one spot they pile up and cannot be read. Fixed: Nudged clear. |  |
| N14 | Data recorder: Start from ▾, channels, time shown, both ticks, Record / Pause, Save PNG…, Save CSV…, Clear, Done | Files hold what was drawn | M3 The data recorder | Linux pass, Mac pass, Windows pass. Drops, says what to do, and saves from the window. |  |
| N15 | Traffic generator | Sends at the stated rate | M3 Instruments on the Breadboard | Linux not run, Mac pass, Windows pass. |  |
| N16 | Comparison instrument | Two builds side by side | M3 Instruments on the Breadboard | Linux pass, Mac pass, Windows pass. "0 of 3 running" with two parts: the count belongs to the last bench. Fixed: Cleared with the bench. |  |
| N17 | A day of real traffic: address, List observers, observer, day, Fetch; From, To; Play the day / Pause the picture; Choose a CSV… | Frames replayed (`replay.status`) | M3 Field and Breadboard | Linux pass, Mac pass, Windows pass. |  |
| N18 | Board cards: screens live, buttons press | As K13 | M3 The board's own screen | Linux pass, Mac pass, Windows pass. A T114 shows its real start screen on the bench. |  |
| N19 | Save, close, open again | Parts, links, supplies and instruments all return | M3 Field and Breadboard | Linux pass, Mac pass, Windows pass. Five parts return. |  |
| N20 | Escape on every pop-up | Each closes | none | Linux pass, Mac pass, Windows pass. |  |
| N21 | Remove from the breadboard | Part gone, its process stopped | none | Linux pass, Mac pass, Windows pass. |  |

## P. Firmware

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| P1 | Builds: search; a row's Download; Use another instead; Check for new releases | Library equals `firmware.library` | firmware-library | Linux pass, Mac pass, Windows pass. Searching builds for "heltec" finds nothing and does not point at Sources, which has over a thousand. Fixed: Offers the matches in Sources underneath. |  |
| P2 | Build details: Name, Notes, Card, Start, Delete (Keep it and confirm, in use and not) | `firmware.details` agrees; deleting one in use says so | firmware-library | Linux pass, Mac pass, Windows pass. Asks before deleting. |  |
| P3 | Build details: Symbols, Choose ELF…, Clear | `symbols` stored | M3 Where firmware comes from | Linux pass, Mac not run, Windows pass. Refuses to change a build in use and says so. |  |
| P4 | Build details: Linux program, Start from a preset, arguments, environment, SPI device, GPIO chip, each line, Save | `firmware.details` `linux` holds it; Runs as says where | M3 A build for a Linux board | Linux pass, Mac pass, Windows pass. The settings work by script (V18). The form was not judged. |  |
| P5 | Browse…: one file of each kind (UF2, ESP32 image, ELF, Intel HEX, update package, a program for this computer) | Each named for what it is before anything is imported (`firmware.inspect`) | firmware-library | Linux pass, Mac not run, Windows pass. Each kind named rightly. A file cut short at 2 kB is not noticed. Fixed: Says it is cut short, and by how much. |  |
| P6 | Browse a folder…: tick, untick, change board and application, Pin to matching nodes, Import N, Cancel | Chosen ones imported and pinned (`firmware.import_many`) | firmware-library | Linux pass, Mac not run, Windows pass. Imports the good one, refuses the other with the reason. |  |
| P7 | Browse a file nothing can run | Refused with the reason | firmware-library | Linux pass, Mac not run, Windows pass. |  |
| P8 | Auto-reload on change: tick, rebuild the file | Build taken again and its nodes restart (`firmware.watching`); Reload now does the same once | firmware-library | Linux pass, Mac not run, Windows pass. The build is taken again when its file changes. |  |
| P9 | Sources: Everything, each source, Check every source, Check for new releases, Remove | `firmware.sources`; a source that fails says why | M3 Where firmware comes from | Linux pass, Mac pass, Windows pass. Five sources, 3,091 builds. |  |
| P10 | Sources: + Add a source… (owner/name, a name, Choose a folder…), Add | Listed with its builds by device | M3 Where firmware comes from | Linux pass, Mac pass, Windows pass. A project that does not exist is added and stays. Fixed: Looked up first; not kept if there is none. |  |
| P11 | Sources: device list, role ticks, a build's Put in the library | Build downloaded and listed | M3 Older releases, and release names | Linux pass, Mac pass, Windows pass. Sources listed with dates, and Put in the library works. |  |
| P12 | Blank board: board, Power it up blank, Press its reset button, What was flashed, Keep it in the library | A flasher on this computer flashes it over USB; the image is kept | emulation | Linux pass, Mac pass, Windows pass. |  |
| P13 | Boards: build list, check one board | Matrix equals `board.matrix`; a probe boots one board | emulation | Linux pass, Mac pass, Windows pass. 22 of 26 boards run the official build. E213 and T-Beam 1W boot but never transmit. Two more have no emulator. Five need a probe run first, and the message sends people to a Bench view that is not in this window. Fixed: Five more boards pass the probe: T-Beam SX1262, T-Beam 1W, Station G3, Wireless Paper and E213. A board nobody has checked is offered with Run it anyway. |  |
| P14 | Change build dialog: each choice, Save first, both ticks, Cancel | Node pinned (`node.set_firmware`) and restarted | M3 Changing a node's build | Linux pass, Mac pass, Windows pass. Says what restarts, which build is newest and which runs now. |  |
| P15 | Firmware chip on a node: Real firmware / Channel only, Download, Use another instead, Every build on this machine… | `sim.kind` and the pin agree | M3 Where firmware comes from | Linux pass, Mac pass, Windows pass. |  |
| P16 | Test a branch or PR: repository, branch or #number, each choice, Fetch and build, Copy full log, Cancel | Built and placed as chosen (`firmware.build_result`) | M3 Testing a branch or pull request | Linux pass, Mac pass, Windows pass. Works: 24 seconds from branch to running. A second try still shows the first try's error while it builds. Fixed: Cleared when a build starts. |  |
| P17 | Same, with a branch that does not build | The compiler's own error, and what to try | M3 When a build fails | Linux pass, Mac not run, Windows pass. A missing branch or repository is refused in git's own words. Fixed: Names the file and line that did not compile. A branch or repository that is not there is said too. |  |

## Q. System

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| Q1 | Simulation: Fast / Full chain, correction, seed, In step / Free running, Full speed / Half speed, Set realism… | Each agrees with its verb | settings | Linux pass, Mac pass, Windows pass. Every switch agrees with the session. |  |
| Q2 | Ground: Allowed / Flat ground only, cache size, Fetch buildings, coverage detail, GPU / Processor | `terrain.allow`, `terrain.cache`, `coverage.resolution`, `gpu.state` | settings | Linux pass, Mac pass, Windows pass. |  |
| Q3 | Look: text size steps, Guided / Full at start, Reset layout | Kept across a restart | settings | Linux pass, Mac pass, Windows pass. |  |
| Q4 | Windows: Gather windows, Close the extra windows, Stay above / Stack as usual | As said (`ui.keep_above`); refused in words where the desktop will not allow it | M3 Windows beside the main one | Linux pass, Mac pass, Windows pass. |  |
| Q5 | Manual: Open the manual, Keep a copy on this machine, Update the copy | Opens; the copy works with the network off | M3 Help and the manual | Linux pass, Mac pass, Windows pass. |  |
| Q6 | Licences and credits: search | Every bundled and downloaded part listed with its terms | M3 Licences | Linux pass, Mac pass, Windows pass. |  |
| Q7 | This computer: every row of `setup.check`, its Download, Do it, Licence, Remove (confirm), Done | Rows equal `setup.check`; a licence is shown before a SoftDevice is fetched | resources | Linux pass, Mac pass, Windows pass. Works, but is written for developers. Fixed: One plain line a row, the rest under More. |  |
| Q8 | This computer, Linux VM rows | qemu-system-x86_64 and linux-vm marked needed only when a bench has a Linux build | M3 A build for a Linux board | Linux pass, Mac pass, Windows pass. On Linux it tells people to set two environment variables. Fixed: Gone. |  |
| Q9 | Updates: Allow checks, Stable / Development, Check now, Download, What's new, Show the folder, Turn checks off | `update.status` agrees; nothing is asked before Allow | release-channels | Linux pass, Mac pass, Windows pass. |  |
| Q10 | Windows and layout: a node in its own window, Open, Bring every window forward | As said | M3 Windows beside the main one | Linux pass, Mac pass, Windows pass. |  |
| Q11 | Saved arrangements: name, Keep, Go to, ×, Back to how it starts | `view.list` agrees | M3 Windows beside the main one | Linux pass, Mac pass, Windows pass. |  |
| Q12 | Save the log for a bug report…; Open the log folder | File written; folder opens | debugging | Linux pass, Mac pass, Windows pass. Asks for a full path. Fixed: As G11. |  |
| Q13 | Start-up script: write, Run it now | Each line runs as a verb; a bad line says which | scripting | Linux pass, Mac pass, Windows pass. No way to find it. Search offers Firmware and boot. Fixed: Search finds it: "this computer". |  |
| Q14 | History: Copy as a script, tick rows, Refresh | The copied script replays the same changes | scripting | Linux pass, Mac pass, Windows pass. Opening Settings fills the history with things nobody did. Fixed: Reads are left out. |  |
| Q15 | Project and session: Save, Save as…, yours and example lists, Open a file… | As section C | fixtures | Linux pass, Mac pass, Windows pass. |  |

## R. Search and verb forms

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| R1 | Search a plain phrase from each mode's word list | The right panel or flow is the first hit | M3 Guided and Full | Linux pass, Mac pass, Windows pass. 15 of 18 plain phrases land well. "rename", "meshtastic" and "flash" do not. Fixed: Words added. |  |
| R2 | Search a node's name: select it; dim the others | As said | none | Linux pass, Mac pass, Windows pass. Finds a node on the map in front. |  |
| R3 | Browse everything, by area; Back to search; Close search | Every verb reachable | reference-control | Linux pass, Mac pass, Windows pass. Fixed: Trying again found Escape did not close the search once Browse everything was pressed: fixed. |  |
| R4 | Open the form of every public verb | Form opens, example values fill, optional settings fold | reference-control | Linux pass, Mac pass, Windows pass. Every public verb can be found by name. |  |
| R5 | Run a form with a missing value | Refused, naming the value | reference-control | Linux pass, Mac pass, Windows pass. |  |
| R6 | Show me where | The control that does the same is pointed at | none | Linux pass, Mac pass, Windows pass. Show me where does nothing: the page errors, for every action tried. Fixed: Goes there. |  |

## S. Emulated boards, one at a time

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| S1 | Heltec V3, repeater and companion | Boots, shows its screen, hears and relays a native node | emulation | Linux pass, Mac pass, Windows pass. Heltec V3 passes every check. |  |
| S2 | Heltec V3: Wi-Fi companion, its web page, Bluetooth companion | A client attaches each way | emulation | Linux pass, Mac pass, Windows pass. A client attaches over Wi-Fi and over Bluetooth, and messages go both ways. Shown on Z1 and K17. |  |
| S3 | RAK4631 | Boots; legacy DFU update over Bluetooth completes and the new build runs | emulation | Linux pass, Mac not run, Windows pass. RAK4631 passes every check and takes a Bluetooth update. |  |
| S4 | Heltec T114 | Boots, screen live; update completes | emulation | Linux pass, Mac not run, Windows pass. T114 passes every check. |  |
| S5 | XIAO nRF52 | Boots; update completes | emulation | Linux pass, Mac not run, Windows pass. XIAO nRF52 passes every check. |  |
| S6 | SenseCAP Solar | Boots; power readings from the board's own parts | emulation | Linux pass, Mac not run, Windows pass. SenseCAP Solar passes every check. |  |
| S7 | A SoftDevice-and-bootloader package, then an application | Both stay on the board across a build change; restore puts the maker's back | emulation | Linux pass, Mac not run, Windows pass. Repeated on the current emulator. |  |
| S8 | A secure bootloader and a signed package; then an unsigned one | First accepted, second refused by the bootloader | emulation | Linux pass, Mac not run, Windows pass. Repeated on the current emulator. |  |
| S9 | A non-Arduino nRF52 build (mesh-rs) | Boots and logs; defmt reads whole with Symbols | emulation | Linux pass, Mac not run, Windows pass. Rust MeshCore boots on the T114 and logs. |  |
| S10 | T-Deck | Recorded as it stands: where it stops and why | what-it-does-not-do | Linux not run, Mac pass, Windows pass. The official build passes every check, on the Mac. |  |
| S11 | A Linux build beside two native nodes, 30 minutes, same seed twice | Hears and is heard; both runs identical | M3 A build for a Linux board | Linux pass, Mac pass, Windows pass. Thirty minutes, twice, on the emulated board. |  |
| S12 | Boards in step, and free running, with one ESP32 and one nRF52 | Clock ratio as the manual states | M3 Boards in step | Linux pass, Mac not run, Windows pass. A T114 at 1.0x both ways. Not tried with two boards at once. |  |

## T. Across everything

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| T1 | Every refusal met above | Says why, in the manual's own words | none | Linux pass, Mac not run, Windows pass. Each refusal in section X says why. The two left there need a phone or this computer's Bluetooth switched off. |  |
| T2 | Escape on every pop-up, menu and dialog | Closes it and nothing else | none | Linux pass, Mac pass, Windows pass. |  |
| T3 | Window at 1280×720, 1920×1080 and the smallest it allows | Nothing cut off, no control unreachable | none | Linux pass, Mac pass, Windows pass. Nothing off screen from 1024x640 to 1920x1080. |  |
| T4 | Text size at each step | Nothing overlaps | settings | Linux pass, Mac not run, Windows pass. Nothing cut off at 90, 115 and 130%. |  |
| T5 | Every panel with nothing to show | Says what would fill it, never blank | none | Linux pass, Mac pass, Windows pass. |  |
| T6 | Network off, throughout | Each thing that needs it says so; nothing hangs | what-it-does-not-do | Linux pass, Mac not run, Windows pass. Nothing hangs offline, but import, buildings, manual and sources show raw network errors. Fixed: One set of plain words for every download. |  |
| T7 | Same seed twice on a native-only network | Identical events (`events.dump`) | concepts | Linux pass, Mac not run, Windows pass. The radio results are identical. The words "already had this message" sometimes appear on a first hearing, and differ between runs. Fixed: Messages carried this computer's clock, so two alike in one second were taken for one. They carry the run's clock now: 9 of 9 runs identical. |  |
| T8 | An hour's run with the window open, 58 nodes | Memory steady, view still updating, no error in the log | none | Linux pass, Mac not run, Windows pass. An hour at real time with the window open: 81,867 events, no page errors, answers in 0.02 s. Memory went from 248 to 363 MB, rising through the second half, so a longer run is worth doing. |  |
| T9 | Two benches open, both playing | Each keeps its own clock and numbers | M3 Field and Breadboard | Linux pass, Mac pass, Windows pass. |  |
| T10 | A script changing the bench while the window is open | The window follows; unsaved dot shows | scripting | Linux pass, Mac pass, Windows pass. A script set 2x; the window kept showing 8x. Fixed: Follows the session's speed. |  |
| T11 | Tab through each panel with the keyboard | Every control reachable and named | none | Linux pass, Mac pass, Windows pass. A row in the nodes table could only be clicked, and some controls had no name. Fixed: Every control in 72 views has a name and answers the keyboard. |  |
| T12 | Every reading on screen | Comes from a verb; none drawn where the session has no value | architecture | Linux pass, Mac pass, Windows pass. The load sweep reported the messages offered as those carried: it ran no firmware. The scoreboard's figures were the page's own. Fixed: Both come from the session, and the sweep runs real firmware. |  |

## U. The manual, page by page

Each page read against the build: every step followed as written, every
picture compared with the window, every verb named tried.

| # | Page | Result |
|---|------|--------|
| U1 | index, getting-started, first-simulation, guided | Linux pass, Mac not run, Windows pass. Rewritten for this window. |
| U2 | meshbench-3 (every section, every picture) | Linux pass, Mac not run, Windows pass. The three missing pictures are in. |
| U3 | concepts, what-it-does-not-do, rf-simulation, rf-chain, waveform, timing | Linux pass, Mac not run, Windows pass. Read line by line. |
| U4 | firmware-library, firmware-development, firmware-integration, native-vs-emulated, emulation, board-view | Linux pass, Mac not run, Windows pass. Read line by line. |
| U5 | importing, fixtures, studies, experiments, results, testing, testing-repeaters | Linux pass, Mac not run, Windows pass. Experiments and testing repeaters still describe the older window. Fixed: Rewritten for this window. |
| U6 | settings, resources, release-channels, tools, sdr-observer, debugging | Linux pass, Mac not run, Windows pass. Debugging and settings still describe the older window. Fixed: Rewritten for this window. |
| U7 | scripting, cookbook, reference-control, reference-cli, reference-go, reference-js, reference-python | Linux pass, Mac not run, Windows pass. Read line by line. |
| U8 | architecture, app-development, agent-skills, quality-gates, golden-vectors, repositories | Linux pass, Mac not run, Windows pass. App development mentions old menus twice, with no note. Fixed: Rewritten for this window. |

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
| V1 | **A newcomer picks a site.** Fresh install, Guided. Open Fife strict, "Will a repeater here work?", try a hilltop, then a valley floor, then the hilltop with the Big kit | Three different answers that make sense against the terrain; the valley hears fewer; removing a site leaves the network as it was (`nodes.list` count unchanged) | guided | Linux pass, Mac not run, Windows pass. Hill reaches 7 of 12 sampled nodes, valley 4. |  |
| V2 | **Fill a hole in coverage.** Full, Build, Coverage: network coverage, find the gap, ask the planner where the next node should go, place it there, recompute | The gap is visibly smaller; the planner's suggestion says why; both directions are reported for the new node's links | studies | Linux pass, Mac not run, Windows pass. Gaps and best site both work out. Which suggestion to take is not said. Fixed: Says why the first is best and where a new mast would stand, with Put a repeater there. The planner had been pricing every node as the first one, and could plan over links that are not there: fixed. |  |
| V3 | **Bring in a real network and trim it.** Import from a live feed, choose a study area by searching a place, prune outside it, save, reopen | Only nodes inside the area remain; positions with large uncertainty say so and do not get confident answers; the saved file reopens identically | importing | Linux pass, Mac pass, Windows pass. Your live network, trimmed to Fife. |  |
| V4 | **Model against the air.** With an imported network: Compare, Against the real network. Fetch what was heard, compare, read which links the model has too kind | Residuals per link with direction; the summary says the model is a best case; nothing is silently "corrected" | studies, results | Linux pass, Mac pass, Windows pass. 146 receptions matched. The model was 8.1 dB too kind on the middle link. |  |
| V5 | **A link that only works one way.** Give one end of a link a low-power board and the other a high mast. "Why can't these two hear each other?" | The verdict says which direction fails and by how much; the map does not draw it as a working link; the two budgets differ | guided | Linux pass, Mac not run, Windows pass. Fails one way by 18 dB, closes the other by 10. |  |
| V6 | **A directional antenna pointed wrong.** Put a yagi on a repeater, aim it at a neighbour, read the link; turn it 90 degrees, read it again | 20 dB or so lost off the boresight, in both the link budget and the coverage picture; the aim is shown on the map | M3 | Linux pass, Mac not run, Windows pass. Cannot be done: no yagi can be chosen. Fixed: As F8. |  |

### Traffic, regions and airtime

| # | Job | A pass looks like | Docs | Result | Docs ok |
|---|-----|-------------------|------|--------|---------|
| V7 | **Why did my message not arrive?** Send a channel message across four or more hops on a busy network until one is lost. Find it in Events, open the packet, follow it node by node | The node where it died and the cause (collision, receiver busy, under the floor, not forwarded) are named without reading a log | debugging | Linux pass, Mac pass, Windows pass. Causes are named in Events when there are any. A guided route to them is missing. The Packet view counted the sender among the nodes reached. Fixed: A lost message shows where it stopped. The count matches the lists beside it. |  |
| V8 | **A relay that is bad one hop along.** On a Breadboard, three repeaters in a row; pin the middle link to a few dB below the floor one way. Send repeatedly, then pin it just above | Loss follows the pinned figure; the scoreboard shows the retries' airtime; the link reads "No link" below zero, never "Barely" | M3 Field and Breadboard | Linux pass, Mac pass, Windows pass. Loss follows the pinned figure. |  |
| V9 | **A region tree.** Set a parent region and two child regions across a network, give repeaters the scopes in the order the firmware wants, send a scoped flood from each child and an unscoped one | Scoped floods stay inside their region and its parent; a repeater that declines says nothing on the air but Events says "not forwarded" with the region as the reason | M3, fixtures | Linux pass, Mac not run, Windows pass. Regions hold. Nothing says why a repeater did not pass a message on. Fixed: Says why beside each node: the region, a set route, what kind of node it is, or that its firmware does not say why. |  |
| V10 | **Flood requests eating airtime.** Schedule a flood request from a companion every few minutes for a simulated day on Fife strict. Read the scoreboard for the two busiest repeaters | Airtime and duty per node, with the share that was relayed floods; the busiest repeaters are the high sites; the numbers match `nodes.stats` | first-simulation | Linux pass, Mac not run, Windows pass. 49x faster than life; airtime and duty for each node. |  |
| V11 | **One-byte path hashes colliding.** Two repeaters whose keys share a first byte, on different sides of the network. Send a direct message that routes via one of them with path hash 1, then with 2 | With one byte the route shown or taken is ambiguous and the window says so; with two it is not. Changing the setting is one control, not a console session | M3 | Linux pass, Mac not run, Windows pass. One control sets the path hash size. Nothing warns that one byte can be ambiguous. Fixed: Says so beside the choice. |  |
| V12 | **Change every repeater at once.** Run, Change many nodes: set an advert interval on all repeaters, then on a filtered set only | The count changed is stated before and after; a node that refused is listed with its reply; the filter matches what the map highlights | M3 | Linux pass, Mac pass, Windows pass. A wrong kind of node is answered with "no node is running firmware". Fixed: Names the kinds it takes. |  |

### Firmware

| # | Job | A pass looks like | Docs | Result | Docs ok |
|---|-----|-------------------|------|--------|---------|
| V13 | **Is my change better?** Add a second repeater build (a release one version apart). Guided, "Is my firmware change better?", then open the full results | A verdict that says whether the difference beats the spread across seeds; the same arms and numbers in Compare, Experiment; with one build in the library the flow says how to get a second rather than stopping | guided, experiments | Linux pass, Mac not run, Windows pass. Two releases, three seeds each, with a spread. |  |
| V14 | **Test somebody's pull request.** Firmware library, test a branch or PR: build it, put it on every repeater of a small network, run the same traffic as the release | The dialog names the build and how many nodes are starting on it, and closes only when they are; a build that fails shows the compiler's own error | M3 Testing a branch or pull request | Linux pass, Mac not run, Windows pass. As P16. |  |
| V15 | **A behaviour change across versions.** Run one scoped flood and one unscoped flood on the same Breadboard under an older release and a newer one | The difference in what was forwarded is visible in Events and in the experiment's delivered column, per build | experiments | Linux pass, Mac not run, Windows pass. |  |
| V16 | **A fork's firmware, from its web flasher.** Add a firmware source by address, pick a build for a board, put it on a Breadboard device | The build knows its board and role; one that cannot run here says why before anything is downloaded | M3 Where firmware comes from | Linux pass, Mac pass, Windows pass. 21 projects. |  |
| V17 | **Firmware that is not MeshCore.** Load a build of another firmware for an emulated Heltec V3 or an nRF52 board and boot it beside two native nodes | It boots unmodified, its radio is heard by the natives, and nothing in the window assumes MeshCore's console; a defmt console reads as text when the build names its ELF | M3 | Linux pass, Mac pass, Windows pass. Meshtastic, and MeshCore in Rust, boot beside MeshCore nodes. The Rust one's screen was dark. Fixed: The screen is lit. |  |
| V18 | **A build for a Linux board.** On Windows or macOS: pick a Linux build for a node. On Linux: the same | The small Linux VM is offered as a download with its size, starts once per bench, and the node runs; on Linux it runs directly. No command to type on any of the three | M3 A build for a Linux board | Linux pass, Mac pass, Windows pass. The same program, the same traffic: directly on Linux, in the virtual machine on the Mac. |  |
| V19 | **A board that keeps crashing.** Put a build on the wrong board | The window says the board is restarting and why it thinks so, offers the fix, and does not leave a node "running" that is not | M3 When a board keeps crashing | Linux pass, Mac pass, Windows pass. As K3. |  |

### Real things plugged in

| # | Job | A pass looks like | Docs | Result | Docs ok |
|---|-----|-------------------|------|--------|---------|
| V20 | **A phone app over Bluetooth.** Guided, "Connect my phone app", Bluetooth, on an unmodified phone: pair, see contacts, send to another simulated companion and get a reply | The phone finds the node by name, pairing asks for the passkey the window shows, the message crosses the simulated mesh and the reply returns. Messages tab stands aside while the phone holds the node | guided, app-development | Linux cannot here, Mac cannot here, Windows cannot here. Needs a phone in hand. |  |
| V21 | **A desktop app over Wi-Fi and over serial.** The same companion on its TCP port, then on a virtual serial port | Each connects with the address or port the window shows, copied not retyped; disconnecting frees the node for the next | app-development | Linux pass, Mac pass, Windows pass. A real client over Wi-Fi was answered; the serial port exists. |  |
| V22 | **Flash a board from the web flasher.** A blank emulated board as a USB device, flashed from the browser flasher, then booted | The browser sees a board on a cable; the flash completes; the board boots the image that was flashed. Where the system cannot do this, the window says so up front | M3 | Linux cannot here, Mac cannot here, Windows pass. Linux needs a package this computer lacks; macOS cannot attach one. |  |
| V23 | **Update a repeater over the air.** OTA a new image to an emulated nRF52 repeater from a companion, first over a clean hop, then with a lossy relay in between | Progress in the window; the repeater restarts on the new version (`nodes.stats` version); over the lossy hop it finishes, slower, and says how many blocks were resent | M3 | Linux pass, Mac not run, Windows pass. A clean hop, then a lossy relay: 35 packets, 8 sent again, all three checks passed, and it restarted on the new version. At a worse loss still the updater gave up, and said so. |  |
| V24 | **Watch it in Wireshark and an SDR program.** Start a capture into Wireshark; attach an SDR program to an observer | Frames arrive dissected, not as raw UDP; the SDR shows the chirps at the right frequency; both say what to install if the tool is missing | tools, sdr-observer | Linux pass, Mac not run, Windows pass. Frames arrive named in Wireshark: "MeshCore GRP_TXT". The radio stream was served, not opened in a program. |  |

### Power

| # | Job | A pass looks like | Docs | Result | Docs ok |
|---|-----|-------------------|------|--------|---------|
| V25 | **Will a solar repeater get through winter?** A solar board at a northern latitude with a small panel and battery, under the traffic from V10. Compare, Power and solar: a year | The day it goes flat, or that it does not, with the panel and battery that would change the answer; weather is the place's measured year, and the page says so | M3 A year on solar | Linux pass, Mac not run, Windows pass. The year on solar is not finished. Fixed: As I7, for both repeaters side by side. |  |
| V26 | **What does a setting cost in battery?** The same node at two advert intervals and with two builds | Charge per day for each, from the emulated hardware's own draw, not from a guess; a board with no power model says so rather than showing a figure | M3 Going flat | Linux pass, Mac not run, Windows pass. Compared across two settings. |  |

### Long and awkward

| # | Job | A pass looks like | Docs | Result | Docs ok |
|---|-----|-------------------|------|--------|---------|
| V27 | **The big network, for an hour.** Scotland and Ireland, all firmware up, 64x for a simulated day, switching modes and tabs throughout | The window stays responsive; memory settles; the clock and Events keep up or say they are behind | getting-started | Linux pass, Mac not run, Windows pass. 376 nodes up, 401 MB, answers in 0.06 s. |  |
| V28 | **Offline.** Do V1 and V13 with the network cable out, after one earlier session online | Everything already fetched works; anything that needs the network says what it wanted and how big it is, and nothing hangs | M3 When something has not been downloaded | Linux pass, Mac not run, Windows pass. Nothing hangs, and what could not be fetched is said in plain words. |  |
| V29 | **Interrupted.** Close the window during a download, during firmware start-up and during an experiment; reopen each time | No half-file is used as whole; the bench comes back as it was drawn; no emulator or firmware process is left running (check the process list) | resources | Linux pass, Mac not run, Windows pass. A cut download is never used, and a kill leaves nothing running. Tried during an experiment too. |  |
| V30 | **Two people's files.** Save a Field and a Breadboard, send both to another machine with a fresh install, open them | They open, ask for the downloads they need, and run to the same picture; a build that only existed locally is named as missing | fixtures | Linux pass, Mac pass, Windows pass. Saved on Linux, opened on the Mac: same nodes, the same link to the last digit, and it asks for the builds it lacks. |  |
| V31 | **The same job from a script.** Repeat V1, V7 and V13 with the Python or Node client only | The same numbers as the window gave, to the digit shown; anything the window knew that a verb could not answer is a failure of the row | scripting | Linux pass, Mac not run, Windows pass. An experiment's verdict, the scoreboard's windows and the sweep's figures could not be had from a script. Fixed: Each is an answer now, and equal to the window's to the digit. |  |
| V32 | **Somebody who has never seen it.** Hand the installer to a person who knows mesh radio but not MeshBench, with only: "find out whether a repeater at your house would help" | They get an answer without being told where anything is. Write down every place they hesitated | getting-started, guided | Linux cannot here, Mac cannot here, Windows cannot here. Needs a person who has never seen it. |  |

## W. Installing, upgrading and removing

Every row from Bare, on the system named. The installer is all that is
installed: CLAUDE.md's "The installer is all anybody installs", tried from the
first double-click.

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| W1 | Windows 11: run the `.msi`, compact | Installs without a console window; MeshBench in the Start menu with its icon; opening it shows the Guided start screen; no desktop icon unless asked for | getting-started | Linux cannot here, Mac cannot here, Windows pass. Needs a Windows computer. |  |
| W2 | Windows 11: the bundled `.msi` | As W1, and an emulated board boots with no emulator download offered | getting-started | Linux cannot here, Mac cannot here, Windows cannot here. Needs a Windows computer. |  |
| W3 | Windows 10 with no WebView2 | Says WebView2 is needed and where it comes from, rather than nothing happening | getting-started | Linux cannot here, Mac cannot here, Windows cannot here. Needs a Windows computer. |  |
| W4 | Windows: the `.zip`, unpacked to a folder with a space in its path and to a memory stick | `meshbench3.exe` opens the window; the README names it; nothing is written beside the executable | getting-started | Linux cannot here, Mac cannot here, Windows pass. Needs a Windows computer. |  |
| W5 | macOS, Apple silicon: the `.dmg`, dragged to Applications, opened from Launchpad | The first-open warning is the one the install notes describe; the window opens; the Dock shows the MeshBench icon and one entry, not two | getting-started, install notes | Linux cannot here, Mac partly, Windows cannot here. Installs and starts from the disk image. macOS rejects it as unsigned, as the install notes say. |  |
| W6 | macOS: `brew install --cask meshbench`, then `meshbench-bundled` | Each installs and opens; the second replaces the first rather than sitting beside it | getting-started | Linux cannot here, Mac cannot here, Windows cannot here. Needs a published release. |  |
| W7 | Ubuntu 22.04 and 24.04: the `.deb` by double-click and by `apt install ./file.deb` | WebKitGTK arrives as a dependency; MeshBench in the launcher with its icon; the running window groups under that launcher entry | getting-started | Linux pass, Mac cannot here, Windows cannot here. Ubuntu 22.04 and 24.04. |  |
| W8 | Debian 12, Fedora and one rolling distribution, with no WebKitGTK: the AppImage | Opens; the map's tiles load (its own TLS module); a file dialog opens; fonts are the brand's, not a fallback | getting-started | Linux pass, Mac cannot here, Windows cannot here. Debian, Fedora and Arch with no WebKit. It opened, but no emulated board would start on Debian or Ubuntu 24.04: the chip model needed a newer system. Fixed: An ESP32 and an nRF52 board start on Debian 12, Debian 13 and Ubuntu 24.04. |  |
| W9 | AppImage started from another directory with a relative path to a saved network | The file opens: the working directory the person was in is honoured | reference-cli | Linux pass, Mac cannot here, Windows cannot here. A network given by a relative path opens nothing and says nothing. Fixed: Read from the folder it was started in, unpacked or mounted. |  |
| W10 | Linux: the plain `.tar.gz` on a machine without WebKitGTK 4.1 | `meshbench3` says what is missing in words; `meshbench` still runs headless | getting-started | Linux pass, Mac cannot here, Windows cannot here. Raw loader errors. Fixed: start-meshbench.sh names what is missing and the command for it. |  |
| W11 | Every system: `meshbench3 -version` and `meshbench -version` after install | The same version, matching the installer's file name | reference-cli | Linux pass, Mac pass, Windows pass. On a clean Ubuntu the meshbench command will not start: a library is missing from the package's list. Fixed: Both libraries are in the list. Tried on a clean Ubuntu 24.04. |  |
| W12 | Every system: first start from Fresh, offline | The window opens and says what it could not fetch and how big it is; nothing hangs, and going online later needs no restart | M3 When something has not been downloaded | Linux pass, Mac not run, Windows pass. Opens offline, hangs on nothing, and says what it could not fetch. |  |
| W13 | Every system: first start from Fresh, online, press Play | A1 and A2 pass here, on the installed build, not on a developer build | getting-started | Linux pass, Mac pass, Windows pass. |  |
| W14 | Display at 100%, 150% and 200%, and on a second monitor at a different scale | Sharp text at each; nothing cut off; dragging the window across monitors keeps it readable | none | Linux cannot here, Mac cannot here, Windows cannot here. Needs a person at real screens. |  |
| W15 | A user name with a space and a non-ASCII letter in it | Caches, settings and saved files all work; an ESP32 board, an nRF52 board and a Linux build start; every path the window shows is the real one | none | Linux pass, Mac not run, Windows pass. "Càirn" saved under a folder called "Àna Bö". |  |
| W16 | A user without administrator rights | Installs per-user where the installer offers it; every in-app download and the Linux VM work without a password prompt, or the window says in words which one cannot | getting-started | Linux pass, Mac not run, Windows cannot here. |  |
| W17 | Upgrade: install the previous release, use it to state Used, then install the candidate over it | Settings, downloads, saved Fields and Breadboards survive; one copy installed, not two; the previous release's window is no longer what the launcher opens | release-channels | Linux pass, Mac not run, Windows cannot here. From 0.5.0: the saved network and the settings both survive. |  |
| W18 | Upgrade from inside: System, Updates, on the previous release pointed at the candidate's channel | Finds the candidate, fetches it beside the running build, and the next start is the candidate | release-channels | Linux cannot here, Mac cannot here, Windows cannot here. Needs a published release. |  |
| W19 | Downgrade: the previous release over the candidate, on a Used machine | Either opens the candidate's saved files or says it cannot and why; never corrupts them | none | Linux pass, Mac not run, Windows cannot here. 0.5.0 opens a file the candidate saved. |  |
| W20 | Remove: the system's own uninstall on each system | The application and its launcher entry are gone; the person's saved work, caches and settings are left, as the installed notes say | getting-started | Linux pass, Mac not run, Windows cannot here. |  |
| W21 | Remove everything: after W20, delete the directories in the table at the top | The machine matches Bare: no process, no file under the listed paths, no launcher entry, no Bluetooth or USB device left registered | resources | Linux pass, Mac not run, Windows cannot here. Leaves two folders the notes do not mention. Fixed: Listed in Getting started. |  |
| W22 | Install again after W21 | Indistinguishable from W1, W5 or W7: nothing remembered | none | Linux pass, Mac not run, Windows cannot here. |  |
| W23 | Two versions side by side: the installed candidate and an unpacked archive of the previous release, started in turn | Each runs; they share the cache without one breaking the other's builds, or the window says the cache is from a newer version | none | Linux pass, Mac not run, Windows pass. |  |

## X. When it goes wrong

Break it on purpose, as described, then judge it against "What a failure owes
the person". The Fix column is the one-press way out that should be there.
**Suspect** marks something the code suggests will fail; it has not been tried.

### Downloads and the network

| # | Break it | They should see | Fix offered | Docs | Result | Docs ok |
|---|----------|-----------------|-------------|------|--------|---------|
| X1 | No network, fresh install, press Play | That the build could not be fetched because this computer is offline, not a host name or a socket error | Try again | M3 When something has not been downloaded | Linux pass, Mac not run, Windows pass. "Could not reach GitHub; is it offline?" with Try again. The model for the rest. |  |
| X2 | Pull the network halfway through a build, a board image and an emulator | How far it got; what was waiting is still waiting | Try again, and the run then starts by itself | same | Linux pass, Mac not run, Windows pass. "The connection dropped part-way through; trying again usually works." Emulators show a raw web address. Fixed: As A5. |  |
| X3 | GitHub refuses (rate limit) or answers with an error | That GitHub is refusing for now and when it is worth asking again | Try again; carry on with what is here | same | Linux pass, Mac not run, Windows pass. Tells people to set GITHUB_TOKEN. Fixed: Says GitHub is limiting this computer, and when to try again. |  |
| X4 | A download arrives damaged (serve a wrong file through a proxy) | That the file was not the published one and was thrown away; the bad file is never used later. Suspect 2: the text is "checksum mismatch: got …" | Download it again | resources | Linux pass, Mac not run, Windows pass. The first report was wrong. Fixed: Not a fault, looked at again. |  |
| X5 | Disk fills during a download, a save, an export and a capture | How much was needed and how much is free; the previous save is intact. Suspect 1, 2: nothing checks free space | Open Downloads and setup to remove things; choose another place | resources | Linux pass, Mac not run, Windows pass. The save survives. The download says so in raw words, and a setting that was not saved claims it was. Fixed: Says the disk is full, and that a setting was not saved. |  |
| X6 | A network that needs a proxy or a sign-in page | That something answered in place of GitHub, not "invalid character '<'" | Try again | tools | Linux pass, Mac not run, Windows pass. A sign-in page gives "EOF". Fixed: Asks whether the network has a sign-in page. Every download uses the same words. |  |
| X7 | Map tiles, buildings, weather or terrain server down, one at a time | Which one, and what still works without it; results say what ground they used | Try again; carry on flat, said on every result | M3 | Linux pass, Mac not run, Windows pass. Raw network errors. Fixed: As T6. |  |
| X8 | Import and live feed: a wrong address, a site that is not a feed, a feed with no nodes | Which of the three it was | Correct the address in place, text kept | importing | Linux pass, Mac pass, Windows pass. As F3. Fixed: As F3. |  |

### Firmware and boards

| # | Break it | They should see | Fix offered | Docs | Result | Docs ok |
|---|----------|-----------------|-------------|------|--------|---------|
| X9 | Delete a build that nodes are pinned to, then Play | Which nodes, which build | Download it; Use another instead | firmware-library | Linux pass, Mac not run, Windows pass. Names the nodes and the build. Talks of "half a mesh". Fixed: Plainer words. Trying again found no way on from a build that is published nowhere: it now offers one that is already here. |  |
| X10 | A build that crashes at once, native and emulated | That it crashed, how often, the last thing it said, in the node's own panel and on the map | The known fix; otherwise go back to the build that worked | M3 When a board keeps crashing | Linux pass, Mac pass, Windows pass. As K3. |  |
| X11 | A crash with no known fix | A plain sentence and where to go next. Suspect 3: it only points at the console | Go back to the last build; Copy a report | same | Linux pass, Mac not run, Windows pass. A crash with no known fix only points at the console. Fixed: Go back to the last build, and Copy the report. |  |
| X12 | A companion image on a repeater, an ESP32 image on an nRF52 board | Refused before it starts, naming what the file is and what the board needs | Show builds for this board | M3 Where firmware comes from | Linux pass, Mac not run, Windows pass. An ESP32 image is accepted for a RAK4631, and an nRF52 image for a Heltec V3. Fixed: Refused, with what the file is. |  |
| X13 | A damaged, empty or renamed file through Browse… | What is wrong with the file | Choose another | firmware-library | Linux pass, Mac not run, Windows pass. "Not an image MeshBench recognises." |  |
| X14 | A pull request that does not build; a branch that does not exist; a repository that is private | The three told apart; for a build failure, the compiler's own first error at the top | Copy full log; change the branch in place | M3 When a build fails | Linux pass, Mac pass, Windows pass. As P17. Fixed: As P17. |  |
| X15 | An emulator missing, removed while in use, or blocked by antivirus | Which emulator, which boards need it | Download it; Run on this computer instead | emulation | Linux pass, Mac not run, Windows pass. Names the emulator, with Download beside it. Running on this computer instead is not offered: it would be a different build, not a mend. |  |
| X16 | Kill a node's process, the emulator, and the Linux VM from outside while running | The node shows stopped, with why; the others carry on | Start it again | M3 | Linux pass, Mac not run, Windows pass. Kill a node's program or its emulator and the node still reads running. Start answers "already running". Fixed: Reads as stopped, with why, and Start starts it. Trying again found it missed while paused: fixed too. |  |
| X17 | A third emulated board on a bench that takes two | Why the limit is there, and which board went back | Swap: choose which one stays | M3 Running a node on a real board | Linux pass, Mac pass, Windows pass. The limit is written on the panel. A third board leaves one stuck at "Reading its screen". Fixed: Says why there is no screen. |  |
| X18 | A firmware start that never finishes | After 90 seconds, which nodes did not come up. Suspect 3: the Guided flow says so with no button | Start those again; carry on without them | guided | Linux pass, Mac not run, Windows pass. Says 90 seconds passed, with no button (read in the code, not forced). Fixed: Start them again, or Show me why. |  |
| X19 | An update over Bluetooth stopped halfway; a wrongly signed package | The board is still usable, or how to get it back; the refusal in words, not an opcode. Suspect 2 | Resume; Put the maker's back | M3 | Linux pass, Mac not run, Windows pass. Stopping is safe, and a wrongly signed package is refused by name. |  |

### Phones, ports and other programs

| # | Break it | They should see | Fix offered | Docs | Result | Docs ok |
|---|----------|-----------------|-------------|------|--------|---------|
| X20 | Bluetooth off, absent, or permission refused (macOS asks once) | Which of the three | Open the system's Bluetooth settings; Use Wi-Fi instead | app-development | Linux pass, Mac pass, Windows pass. Linux gave a raw system error when Bluetooth was off. Tried against a stand-in Bluetooth service, so this computer's own stayed on. Fixed: Says whether it is off, missing or stopped, and what to do. The Mac no longer closes. |  |
| X21 | Two nodes offered over one computer's Bluetooth | Which node has it now | Stop that one and serve this one | app-development | Linux pass, Mac not run, Windows pass. |  |
| X22 | Wrong pairing number typed on the phone; phone walks away mid-message | What the phone will show, and what to do on it | Show the number again; Connect again | app-development | Linux partly, Mac not run, Windows cannot here. A wrong PIN is well explained from the bench. The phone's side was not seen. |  |
| X23 | Plug in over USB on a machine without USB/IP | What cannot be done here and what can. Suspect 3, and against the installer rule: it names a package to install by hand | Fetch it; Use Wi-Fi or a serial port instead | app-development | Linux pass, Mac pass, Windows pass. As K18. Fixed: As K18, and Use a serial port instead. |  |
| X24 | A TCP port already taken; a firewall in the way (Windows asks) | The port, and the program holding it if known | Use another port | app-development | Linux pass, Mac pass, Windows pass. A port asked for is ignored and another is used. Fixed: Used, or refused with why. |  |
| X25 | Two apps attach to one companion | Who holds it | Drop them | app-development | Linux pass, Mac pass, Windows pass. |  |
| X26 | Wireshark, an SDR program or a debugger not installed | What it is for and where it comes from | Save to a file instead | tools | Linux not run, Mac pass, Windows pass. |  |

### Files, settings and the window itself

| # | Break it | They should see | Fix offered | Docs | Result | Docs ok |
|---|----------|-----------------|-------------|------|--------|---------|
| X27 | Open a file that is damaged, empty, not a network, or written by a later MeshBench | Which of the four; the bench that was open is still open | Check for updates (later version); choose another | fixtures | Linux pass, Mac not run, Windows pass. A later version is explained well and the open bench stays. Others say "not a fixture: invalid character". Fixed: Plainer words. |  |
| X28 | Open a file naming a build or board image this computer has not got | Exactly what is missing | Download; Use another instead | fixtures | Linux pass, Mac not run, Windows pass. Names the node and the build, offers others. "Half a mesh" again. Fixed: As X9: "Use main, already here" put the node on it and played. |  |
| X29 | Save to a read-only folder, a full disk, or a memory stick pulled out | That it was not saved; the unsaved dot stays | Save somewhere else | fixtures | Linux pass, Mac not run, Windows pass. Refused in raw words. Fixed: Says it is not allowed to write there, and to save somewhere else. |  |
| X30 | A damaged settings file | That settings could not be read and are at their defaults; the old file is kept. Suspect 1: it is printed to a terminal the person never sees | Start with fresh settings | settings | Linux pass, Mac not run, Windows pass. A damaged settings file is reported only to a terminal, then overwritten. Fixed: Said in the window, and the old file is kept. |  |
| X31 | Kill MeshBench mid-run, start it again | That it did not close properly; the bench as last kept; no nodes left running from before | Restore; Start clean | M3 | Linux pass, Mac pass, Windows pass. After a kill, nothing is left running on Linux. On the Mac the Linux virtual machine kept running with MeshBench gone. The unsaved bench is lost and nothing is said. Fixed: After a kill the virtual machine ends in about 6 s, and the next start offers the unsaved work back. |  |
| X32 | Start a second copy while one is open | Either both work, or the first comes forward and says so | Bring the open one forward | M3 | Linux pass, Mac not run, Windows pass. |  |
| X33 | The page itself fails (throw in a panel from the inspector in a development build) | The panel says it failed, and the rest of the window lives. Suspect 1: nothing catches it, so a blank or frozen window | Reload the window, bench kept | none | Linux pass, Mac not run, Windows pass. Nothing catches a panel that fails (read in the code, not forced). Fixed: The panel is taken down and not the window, with Reload. |  |
| X34 | Any refused action, with the person looking elsewhere for ten seconds | The reason is still there. Suspect 1: every message fades after 2.8 s, 5 s with a button, failures included | Close; Copy | none | Linux pass, Mac pass, Windows pass. A failure fades after a few seconds, then the status line loses it too. Fixed: The first fix stacked messages over buttons. They now have a strip of their own at the foot of the window. |  |
| X35 | Five things fail at once (network pulled with five downloads going) | One message that names all five. Suspect 1: a new message replaces the one before | Try them all again | none | Linux pass, Mac not run, Windows pass. A new message replaces the last (read in the code, not forced). Fixed: Stacked. |  |

### Asking for something that cannot work

| # | Break it | They should see | Fix offered | Docs | Result | Docs ok |
|---|----------|-----------------|-------------|------|--------|---------|
| X36 | Play an empty bench; a bench of observers only | That there is nothing to run, and what to add | Add a repeater; Open a network | guided | Linux pass, Mac pass, Windows pass. Play on an empty bench says playing. Fixed: Says there is nothing to run, with Add a repeater. |  |
| X37 | Watch a message travel with no companions, and with one | What is missing. Suspect 3: "Place one first" has no button | Add a companion here | guided | Linux pass, Mac pass, Windows pass. "Place one first" with no button. Fixed: Has the button. |  |
| X38 | Compare builds with none, and with one | How to get a second. Failed as D11 | Get another release, then carry on in the same step | guided | Linux pass, Mac pass, Windows pass. As D11. Fixed: As D11. |  |
| X39 | Message two nodes with no path between them | That no route exists, and which gap is the nearest to closing, not only "Not at … yet" | Why can't these two hear each other? | guided | Linux pass, Mac pass, Windows pass. Still searching after five seconds for a node with no path. Fixed: Says there is no link, and the nearest two sides come. |  |
| X40 | A message that is lost on the air | After a sensible wait, that it was lost, where, and why | Send it again; Show where it died | guided, debugging | Linux pass, Mac not run, Windows pass. "Not at Bo yet", for as long as anybody waits. Fixed: After a minute, says it was lost, and shows where it stopped. |  |
| X41 | An experiment with no senders, no time, or one arm; a sweep that would take hours | What is missing; how long it will take, before it starts | Fill it in for me; Fewer runs | experiments | Linux pass, Mac pass, Windows pass. Says nobody sends. No estimate of how long it will take. Fixed: Shows the time left. |  |
| X42 | Coverage, routes or links over flat ground because terrain was refused | On the result itself: this is the kindest answer, and why | Download the ground and work it out again | studies | Linux pass, Mac pass, Windows pass. Says bare earth, in small print. Fixed: On the result. |  |
| X43 | A form filled with letters for a number, a height of 9000, a comma for a decimal point, a blank | Beside the field, before sending, with what it takes | The nearest value that works | none | Linux pass, Mac not run, Windows pass. Accepts latitude 560, 900 dBm, a 9,000 m mast and a blank name. Fixed: Limits on the verb and beside the field. |  |
| X44 | Reset, Delete, Clear, Wipe and Close, each pressed by accident | Asked first, or undone in one press. B10 failed: Reset does neither | Undo | M3 | Linux pass, Mac pass, Windows pass. Reset, Delete and Clear all act on one click. Fixed: As B10, K21 and N6. |  |

### The help itself

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| X45 | Search the manual for the exact words of ten of the messages above | Each is found, with the way out beside it | all | Linux pass, Mac not run, Windows pass. Raw messages are not in the manual. Fixed: Listed under When something goes wrong. |  |
| X46 | "Save the log for a bug report" after a failure | One file, with version, system and the failure in it, and no position, key, password or message text the person did not agree to send | M3 | Linux pass, Mac pass, Windows pass. A log is written, with no keys or positions. It has no version in it, and has the person's user name. Fixed: The first line says which build. |  |
| X47 | Show ten of the messages to somebody who does not know MeshBench: "what happened, and what would you press?" | Eight of ten right first time | none | Linux cannot here, Mac cannot here, Windows cannot here. Needs a person. |  |

## Y. Gaps in the sections above

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| Y1 | Place, rename, move and delete a node from its form, by keyboard alone | `nodes.list` agrees; delete asks or can be undone | M3 | Linux pass, Mac pass, Windows pass. Forms open filled with example values, so typing adds to "West Lomond". Enter does not run the form. Fixed: Examples are hints; Enter runs it. |  |
| Y2 | Select several nodes: change, move and delete them together | All of them and only them; the count is stated first | M3 | Linux pass, Mac pass, Windows pass. |  |
| Y3 | Undo after each kind of change: place, delete, move, build, radio, import | One step back each time, or the window says this one cannot be undone before it is done | M3 | Linux pass, Mac pass, Windows pass. Deleting or placing one node stops every node's firmware, while the window says it is playing. No undo. Fixed: The firmware comes back, and a delete can be undone. |  |
| Y4 | Names: 32 characters, emoji, Gaelic and Cyrillic letters, two the same, a leading space | Drawn whole or cut with "…"; two the same refused; saved and reopened unchanged | none | Linux pass, Mac not run, Windows pass. Emoji, Cyrillic and 32 characters survive. A blank name is allowed. Fixed: As X43. |  |
| Y5 | Sleep the computer mid-run and mid-download; wake it | Clock and downloads carry on; phone and USB connections come back or say they dropped | none | Linux cannot here, Mac cannot here, Windows cannot here. Would put your computers to sleep. |  |
| Y6 | No usable GPU; a GPU driver that fails | Same answers, slower, and it says which is in use | settings | Linux pass, Mac not run, Windows pass. The same answer to the last digit with and without the graphics card. |  |
| Y7 | The slowest machine claimed to be supported: 8 GB, two cores | Fife strict runs; a network too large for it is warned about before it starts | getting-started | Linux pass, Mac not run, Windows cannot here. 20,000 nodes starts 200 million measurements that cannot be stopped. Fixed: Warns first, and can be stopped. |  |
| Y8 | Wayland and X11; a second monitor unplugged with a popped-out panel on it | Windows open where they can be reached | M3 Windows beside the main one | Linux cannot here, Mac cannot here. Needs a person at real screens. |  |
| Y9 | Screen reader, contrast, reduced motion, and the map in the three common kinds of colour blindness | Controls named; links and node kinds told apart without colour | none | Linux pass, Mac pass, Windows pass. 29 small grey texts are too faint (3.1 to 3.3, wants 4.5). Fixed: Lightened. |  |
| Y10 | A trackpad (pinch, two-finger pan); keyboards where `/` or `?` needs Shift | Every gesture and shortcut has a way that works | none | Linux cannot here, Mac cannot here, Windows cannot here. Needs a person at a trackpad. |  |
| Y11 | A system set to another language, decimal comma, 12-hour clock and a non-UK time zone | Numbers are read and written the same way throughout; files move between machines unchanged | none | Linux pass, Mac pass, Windows pass. Saving kept the nodes and lost the planned messages, checks, study area and seed. Fixed: All of it is kept. One file on Linux, on Linux set to German and New York time, and on the Mac gave the same run, event for event. |  |
| Y12 | Watch the network from a fresh start, touching nothing | Only what the manual says is asked for; no update check before Allow; no name, position or file sent anywhere | settings | Linux pass, Mac not run, Windows pass. Only terrain is fetched, but unasked. As A6. Fixed: As A6. |  |
| Y13 | Windows SmartScreen and Defender, macOS Gatekeeper, on the real downloaded installer | What the person will see is in the manual, with a picture | getting-started | Linux cannot here, Mac partly, Windows pass. macOS rejects the unsigned application, as the notes say. |  |
| Y14 | Every progress display over ten seconds | Says what it is doing and how far along; can be stopped; stopping leaves nothing half-done | M3 | Linux pass, Mac not run, Windows pass. As F5 and F12. Fixed: As F5. |  |
| Y15 | Every technical word a newcomer meets in Guided (dBm, SNR, hop, flood, companion, seed) | Explained where it appears | guided, concepts | Linux not run, Mac not run, Windows not run. Needs a reader new to the subject. |  |
| Y16 | A network and settings saved by the older window | Open here with nothing lost | fixtures | Linux pass, Mac not run, Windows pass. |  |
| Y17 | `meshbench workbench` and MeshBench open together | No fight over the cache, ports or settings | getting-started | Linux pass, Mac not run, Windows pass. |  |
| Y18 | A file made to do harm: a path with `..`, a huge number of nodes, a script in a node's name | Refused or drawn as plain text | none | Linux pass, Mac not run, Windows pass. Names holding scripts and paths do no harm. A 5,000 letter name is accepted. Fixed: Up to 64 characters. |  |

## Z. Virtual Bluetooth and Wi-Fi, and other people's firmware

### Bluetooth and Wi-Fi, on Linux and macOS each

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| Z1 | ESP32 board, Bluetooth companion: the workbench connects as a phone would, pairs, sends and receives | Connected with the board's own PIN; a message arrives over that link (`bluetooth.connect`, `companion.state`) | M3 | Linux pass, Mac not run, Windows pass. Heltec V3 pairs with the PIN on its own screen. Messages sent over the link did not reach the air in the time watched. Fixed: Commands went to the serial port, which that build does not listen to. They go over the link now: opens in 1.4 s, messages both ways. |  |
| Z2 | nRF52 board, Bluetooth companion: the same | As Z1 | M3 | Linux pass, Mac not run, Windows pass. RAK4631: the same. Fixed: As Z1: opens in 1.8 s. |  |
| Z3 | Wrong PIN; then the right one | Refused in words, then connects without restarting the board | M3 | Linux pass, Mac not run, Windows pass. "Wrong PIN: it does not match the one on the board's screen." |  |
| Z4 | Disconnect, reconnect, restart the board while connected | Says it dropped; reconnects; no second connection left behind | M3 | Linux pass, Mac not run, Windows pass. Reconnects. One reconnect in five was refused as a wrong PIN. Fixed: Not seen again: 23 reconnects of 23 opened, after the fix for Z1. |  |
| Z5 | ESP32 Wi-Fi companion joins the bench's network | An address, and a client reaches its companion port (`wifi.state`) | M3 | Linux pass, Mac pass, Windows pass. Passed when tried again. |  |
| Z6 | Bench Wi-Fi name or password changed under a joined board | The board drops and the panel says why; joins again when put right (`wifi.set`) | M3 | Linux pass, Mac pass, Windows pass. Passed when tried again. |  |
| Z7 | A board that makes its own access point (web update page) | Its page opens from the window | M3 | Linux pass, Mac pass, Windows pass. The board's own page opens: "Hi! I am a MeshCore Repeater." |  |
| Z8 | Connect › Network with two boards, one of each kind | Each listed with its own state; one failing does not hide the other | M3 | Linux pass, Mac not run, Windows pass. Both listed, each with its own state. |  |
| Z9 | A native node advertised on this computer's own Bluetooth | A second device finds it by name and connects; stopping it removes it from the air | app-development | Linux pass, Mac pass, Windows pass. On a Mac, pressing Phone, over Bluetooth closes the application at once. Proven by adding the missing text, after which it does not. Fixed: The text is in the bundle. The application stays open. |  |

### Custom MeshCore and Meshtastic builds

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| Z10 | Meshtastic's current release on every board it publishes for | Boots, draws its screen, no restart loop; or the reason it cannot, per board | M3 Where firmware comes from | Linux pass, Mac pass, Windows pass. The T-Deck looked fine and had frozen at its first second, and the T-Beam stopped at four, so "it drew a screen" was too weak a check. Four boards were refused until probed. On all six nRF52 boards it ran but showed nothing. Fixed: Runs on all 22 boards tried, its own clock still going after a minute. The emulator gained sound, newer Bluetooth, the supply channel and the RAK3112's memory. |  |
| Z11 | Every custom MeshCore project with a release, on Heltec V3 | Boots, radio up, heard by a native node | same | Linux pass, Mac pass, Windows pass. 14 of 15 projects publish a full image. 12 run as they are; two hit the known restart loop. The fix was proven on one of them. |  |
| Z12 | The same on RAK4631 | same | same | Linux pass, Mac not run, Windows pass. 12 projects on RAK4631: 11 boot, one silent. |  |
| Z13 | The same on Heltec T114 | same | same | Linux pass, Mac not run, Windows pass. 13 projects on T114: 11 boot, two silent. |  |
| Z14 | The same on LilyGO T-Deck, touch firmware included | same | same | Linux pass, Mac pass, Windows pass. Every full image boots on the T-Deck. One failed its own check on the first start and ran on the second. Fixed: Starts first time. |  |
| Z15 | Three custom projects on each other supported board | same | same | Linux pass, Mac pass, Windows pass. Three projects on each of the five boards refused before. Twelve builds run; the other three are the application only, and are refused with the reason. Fixed: As P13. |  |
| Z16 | A build with no profile here, or for another board | Refused before it starts, saying what it is for | same | Linux pass, Mac not run, Windows pass. Unrecognised files are refused. As X12 for the wrong board. Fixed: As X12. |  |
| Z17 | ZephCore (MeshCore on Zephyr) from Sources: a companion over Bluetooth on five ESP32 boards and a RAK4631 | Pairs with the PIN on its screen; its messages arrive over that link | M3 Where firmware comes from | Linux pass, Mac pass, Windows pass. |  |
| Z18 | An emulator older than this build wants, then Update in Resources | Says which boards it affects; one press fetches the new one, and the boards run on it | M3 Resources | Linux pass, Mac pass, Windows pass. |  |

## AA. By hand: the breadboard

Real pointer movement and real button presses, at real coordinates; nothing is clicked by asking the page to.

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| AA1 | Drag a part from the shelf to a point | Lands under the pointer | guided | Linux pass, Mac pass, Windows pass. |  |
| AA2 | Let a part go over the panel, the top bar or the foot | Goes back to the shelf | guided | Linux pass, Mac pass, Windows pass. It was added all the same. Fixed: Goes back. A click still adds it. |  |
| AA3 | Right-click a part on the shelf | Nothing is added | none | Linux pass, Mac pass, Windows pass. It was added. Fixed: Only the left button takes a part. |  |
| AA4 | Press Escape while dragging a part, or one already on the bench | Called off, and back where it was | M3 Windows | Linux pass, Mac pass, Windows pass. The part was dropped anyway. Fixed: Called off. |  |
| AA5 | Reach a shelf part with Tab and press Enter | Added | guided | Linux pass, Mac pass, Windows pass. Nothing happened: the shelf took only a pointer. Fixed: Added. |  |
| AA6 | Click a shelf part three times | Each in a free place | guided | Linux pass, Mac pass, Windows pass. |  |
| AA7 | Zoom with the wheel at a point | 50% to 400%, the point stays under the pointer | M3 | Linux pass, Mac pass, Windows pass. |  |
| AA8 | At 50% zoom, drop a part far out, then nudge it | Stays where it was put | none | Linux pass, Mac pass, Windows pass. It jumped back inside a fixed frame. Fixed: Kept inside what the bench shows, at any zoom. |  |
| AA9 | Drag a part past the edge | Stops at the edge, still reachable | none | Linux pass, Mac pass, Windows pass. |  |
| AA10 | Drag a part with the middle or right button | Does not move | none | Linux pass, Mac pass, Windows pass. The middle button moved it. Fixed: Only the left button moves it. |  |
| AA11 | Drag two parts onto one spot | Can be pulled apart | none | Linux pass, Mac pass, Windows pass. |  |
| AA12 | Draw a link by its handle; let go over nothing | Links two parts; over nothing, nothing | guided | Linux pass, Mac pass, Windows pass. |  |
| AA13 | Drag a link's strength to its end and beyond | Follows, and stops at full scale | guided | Linux pass, Mac pass, Windows pass. |  |
| AA14 | Open a part's menu in every corner of the bench | Whole, and a click away closes it | M3 | Linux pass, Mac pass, Windows pass. |  |
| AA15 | The same in a small window | Whole | M3 | Linux pass, Mac pass, Windows pass. It ran past the foot of the window. Fixed: Placed by its own measured size; scrolls where it cannot fit. |  |
| AA16 | Drag an instrument's socket to another node | Wired to it | M3 Instruments | Linux pass, Mac pass, Windows pass. |  |
| AA17 | Drag the socket off into space | Taken off | M3 Instruments | Linux pass, Mac pass, Windows pass. |  |
| AA18 | New bench › Empty breadboard over a full one | Offers it back | M3 Saving | Linux pass, Mac pass, Windows pass. The old bench went with nothing said. Fixed: Undo brings back every part, link and instrument. |  |
| AA19 | Add three boards by clicking | None covers another | none | Linux pass, Mac pass, Windows pass. A board's picture was laid over the one before. Fixed: Each is given room for its picture. |  |
| AA20 | The window reloads with an unsaved bench | Its tab and parts are still there | M3 Field and Breadboard | Linux pass, Mac pass, Windows pass. The tab was gone, and an "empty" new bench brought the old parts back. Fixed: The tab comes back with every part. |  |

## AB. By hand: the map

A shipped network, moved and clicked as a person would.

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| AB1 | With Move, click a node away from its centre | Does not move | M3 | Linux pass, Mac pass, Windows pass. It jumped to the pointer. Fixed: A click moves nothing. |  |
| AB2 | Move a node held by its edge | Lands under the hand; can be undone | M3 Saving | Linux pass, Mac pass, Windows pass. It landed off by where it was held, and a move could not be undone. Fixed: Lands where it is put, with Undo. |  |
| AB3 | Let a node go over a panel | Goes back | none | Linux pass, Mac pass, Windows pass. It was moved out of sight behind the panel. Fixed: Goes back. |  |
| AB4 | Press Escape while moving a node | Called off | M3 Windows | Linux pass, Mac pass, Windows pass. It was moved anyway. Fixed: Called off. |  |
| AB5 | Turn the wheel over a node or a link | The map zooms | none | Linux pass, Mac pass, Windows pass. Nothing happened wherever a node or link lay. Fixed: Zooms. |  |
| AB6 | Drag the map starting on a node | The map moves, the node is not picked | none | Linux pass, Mac pass, Windows pass. The map would not move. Fixed: Moves. |  |
| AB7 | Shift-drag a box, letting go outside the map | Selects what is inside | M3 | Linux pass, Mac pass, Windows pass. |  |
| AB8 | Hover each route found | Drawn on the map | M3 Routes | Linux pass, Mac pass, Windows pass. |  |
| AB9 | Double-click a node, then open ground | Zooms on the ground only | none | Linux pass, Mac pass, Windows pass. |  |
| AB10 | A node's menu at the edge of the map | Whole; Escape closes it | M3 | Linux pass, Mac pass, Windows pass. |  |
| AB11 | Measure a distance with two clicks | Distance and bearing | M3 | Linux pass, Mac pass, Windows pass. |  |
| AB12 | Scroll a panel beside the map | The panel scrolls, not the map | none | Linux pass, Mac pass, Windows pass. |  |
| AB13 | Go to the bench and back while coverage is being worked out | Nothing goes wrong behind the page | none | Linux pass, Mac pass, Windows pass. The page kept drawing on a map that had gone, and logged an error. Fixed: The map is left alone once it has gone. |  |

## AC. By hand: every control

Each visible button, box and list, asked whether a pointer at its middle would reach it, at 1500 by 1000, 1100 by 700 and 900 by 600.

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| AC1 | All 38 pages of Full, at three window sizes | Every control can be clicked | none | Linux pass, Mac pass, Windows pass. In a small window the map's buttons lay over each other; with coverage drawn, its note covered the node-kind buttons at any size; the counts under the map ran into the tabs. Fixed: Laid out by the size of the map, and the notes push the buttons up. |  |
| AC2 | Every Settings page, at three sizes | The same | settings | Linux pass, Mac pass, Windows pass. |  |
| AC3 | The breadboard and every tab of a node, at three sizes | The same, and every part in view | M3 | Linux pass, Mac pass, Windows pass. At 900 by 600 parts were left outside a bench that had shrunk, and the run time ran into itself. Fixed: The bench shows every part when it is made smaller. |  |
| AC4 | Press Play 2 to 7 times quickly | The button and the run agree | none | Linux pass, Mac pass, Windows pass. |  |
| AC5 | Double-click New bench, then a template | One bench, once | none | Linux pass, Mac pass, Windows pass. |  |
| AC6 | Drag to select text in a dialog and let go outside it | The dialog stays, and the text | none | Linux pass, Mac pass, Windows pass. |  |
| AC7 | Drag the phone off the corner of the bench | Can still be taken hold of and closed | M3 | Linux pass, Mac pass, Windows pass. Its bar and close button went out of reach. Fixed: Stays in reach. |  |
| AC8 | Turn a solar panel's compass by hand | Follows, and stops when let go | M3 Instruments | Linux pass, Mac pass, Windows pass. |  |
| AC9 | 440 random clicks, drags, wheels and keys on the bench and the map | Nothing falls over | none | Linux pass, Mac pass, Windows pass. |  |

## AD. By hand: emulated boards

Set up, started and used with the mouse alone.

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| AD1 | Heltec V3: click its PRG button | Its screen changes page | M3 The board's own screen | Linux pass, Mac pass, Windows pass. It was only in Overview, with no screen beside it. Device told an ESP32 board to fetch a bootloader it does not use. Fixed: Buttons sit under the live screen, and the wrong advice is gone. |  |
| AD2 | Hold PRG, moving off the button | Held until it is let go | M3 The board's own screen | Linux pass, Mac pass, Windows pass. Every press was a quarter of a second, so a long press could not be made. Fixed: Held for as long as the mouse is. |  |
| AD3 | T-Deck with a touch firmware: click a button on its screen | The firmware takes the touch | M3 The board's own screen | Linux pass, Mac not run, Windows pass. A click on the screen did nothing; a touch had to be typed as numbers. The live picture now and then showed as broken. Fixed: Click the picture to touch it. The picture is always whole. A sleeping screen says which button wakes it. |  |
| AD4 | T-Deck: click a box on its screen and type | The letters arrive | M3 The board's own screen | Linux pass, Mac not run, Windows pass. There was no way to type on it. Fixed: Click the screen and type. |  |
| AD5 | RAK4631: press its button | Taken, with nothing refused | M3 The board's own screen | Linux pass, Mac not run, Windows pass. |  |

## AE. By hand: search answers, boot settings, sizes and windows

AE16 is on real windows; the rest use pages side by side as windows.

| # | Try | Expect | Docs | Result | Docs ok |
|---|-----|--------|------|--------|---------|
| AE1 | Search for `nodes.list` and run it; Copy; Escape | A table, a row per node, name first; Copy takes all of it; an empty list says None | M3 What a command answered | Linux pass, Mac pass, Windows pass. It said only that it had run. Fixed: The answer is shown. |  |
| AE2 | Type in a command's form while nodes start and stop | What was typed stays | M3 What a command answered | Linux pass, Mac pass, Windows pass. It was emptied. Fixed: Only another command starts the form again. |  |
| AE3 | Boot settings: loop detection, a region from the study area, a command of your own, and each taken back | `node.provisioning` lists each, then does not | M3 Boot settings | Linux pass, Mac pass, Windows pass. Had no control, and the region never reached a node. Fixed: Both. |  |
| AE4 | Boards nobody has seen start: Let them run, Hold back | `sim.unverified_wiring` agrees | M3 Boot settings | Linux pass, Mac pass, Windows pass. Had no control. Fixed: In Simulation. |  |
| AE5 | Where terrain is kept: move it, and back | The tiles and the page both follow | M3 Boot settings | Linux pass, Mac pass, Windows pass. Had no control. Fixed: In Map and ground. |  |
| AE6 | Wipe what nodes remember while they run | Refused before it is pressed, saying to stop them | M3 Boot settings | Linux pass, Mac pass, Windows pass. Had no control. Fixed: In Simulation. |  |
| AE7 | Fault injection: send bytes of my choosing | The firmware's answer shows under them | none | Linux pass, Mac pass, Windows pass. The answer was only in a script. Fixed: Shown. |  |
| AE8 | Drag each edge; far too far; reload; double-click; a small window | Follows, stops, is remembered, goes back; nothing off the page | M3 Panels and windows | Linux pass, Mac pass, Windows pass. No edge moved. Fixed: Three do. |  |
| AE9 | Events in a window of its own; click one | Live, and the packet opens there | M3 Panels and windows | Linux pass, Mac pass, Windows pass. Could not be done. Fixed: ⧉ on the tabs. |  |
| AE10 | The map in a window: pick a node in either; right-click, Link to another node… | Picked in both; the steps start in the main window | M3 Panels and windows | Linux pass, Mac pass, Windows pass. Could not be done. Fixed: ⧉ on the map. |  |
| AE11 | Two nodes' windows, both on Console | Each its own node | M3 Panels and windows | Linux pass, Mac pass, Windows pass. The second emptied the first. Fixed: Each reads its own. |  |
| AE12 | A breadboard node's window: send from it | Sent and heard | M3 Panels and windows | Linux pass, Mac pass, Windows pass. Could not be done. Fixed: On its More tab. |  |
| AE13 | Type `region put zed` at a repeater, then Ask it | Regions shows zed | none | Linux pass, Mac pass, Windows pass. The answer was never recognised. Fixed: Read as a console writes it. |  |
| AE14 | Widen the panel, keep an arrangement, reset, Go to | The width comes back | M3 Panels and windows | Linux pass, Mac pass, Windows pass. Sizes were not kept. Fixed: Kept. |  |
| AE15 | Stop the nodes, Wipe every node, Cancel, then for real | Asks; Cancel leaves it; then says what it wiped | M3 Boot settings | Linux pass, Mac pass, Windows pass. After a reset every node was still said to be running. Fixed: Said truly. |  |
| AE16 | Three windows open: keep, close, move, Go to; one kept off every screen | Same size and place; the one off screen stays where it can be reached | M3 Panels and windows | Linux pass, Mac pass, Windows pass. Windows were not kept, and one made again grew by its title bar. Fixed: Both. |  |
| AE17 | Every panel, page and node tab at a window 1500 wide, one experiment set up: look for a control past its panel's edge, or squashed | None | M3 Panels and windows | Windows pass. On each system. |  |

## AF. What Windows found

| # | Do | Expect | Manual | Notes |  |
|---|---|---|---|---|---|
| AF1 | Refuse the firewall's question, serve a node over Wi-Fi, then **Let phones in** | The Connect tab says phones are kept out; one permission prompt; a phone connects | MeshBench on Windows | Windows pass. Windows only. |  |
| AF2 | Drop a board on a bench already playing, with its emulator or SoftDevice not there | Offers the download; the board starts by itself; the clock keeps going | M3 When something has not been downloaded | Windows pass. On each system. |  |
| AF3 | Watch a build with a node running it, then build again | Taken, and the node restarts on it | Auto-reload on change | Windows pass. On each system. |  |
| AF4 | With a VPN connected, serve a node over Wi-Fi | The address is the local network's, not the VPN's | MeshBench on Windows | Windows pass. On each system. |  |
| AF5 | Start MeshBench, a node and each emulator | No terminal window at any point | MeshBench on Windows | Windows pass. Windows only. |  |
| AF6 | End MeshBench from the task manager with a board running | No emulator is left | none | Windows pass. On each system. |  |
| AF7 | Blank board: RAK4631, Heltec V3, T-Beam, Xiao S3, each flashed from the web flasher | Each lists as a named port, is written, and starts | USB and Bluetooth | Windows pass. Windows and Linux. |  |
| AF8 | On a computer with no git, no compiler and no checkout: **Test a branch or PR**, MeshCore's `dev`, a pull request by number, a branch that does not exist | The box says what the first build downloads; the tools arrive with their size counting up; the nodes run that build, named for the branch, and not the published one of the same name; the missing branch is said in words | Resources lists Build tools and takes them away again | Windows pass. | |

## AG. Full mode as a tool

Full has one window: menus and workspaces on top, a row of tools under them,
the map with a strip below it, properties on the right with an Info box at
their foot, and the timeline. Where a row in B to R names the rail, the mode
row or the dock, this is where the thing is now: the rail's tools are the row
under the menus, a mode is a workspace, and the dock's tabs are the panels
under the map.

### The window itself

| # | Try | Expect | Result |
|---|-----|--------|--------|
| AG1 | Open every tool in every workspace | Each has its own panel and is named; none blank | Linux pass, Mac pass, Windows pass. |
| AG2 | Go over every control in every panel | Each has a name a screen reader can say | Linux pass, Mac pass, Windows not run. |
| AG3 | Point at every control | The Info box describes it | Linux pass, Mac pass, Windows not run. |
| AG4 | Right-click every control | A menu answers | Linux pass, Mac pass, Windows not run. |
| AG5 | Copy as script line, on every control that runs a command | The copied line names the verb and what was typed | Linux pass, Mac pass, Windows not run. |
| AG6 | Every panel at 1500 and at 1100 pixels wide | Nothing spills out | Linux pass, Mac pass, Windows not run. |
| AG7 | The ≡ menu of every panel | Help, script commands and its own window | Linux pass, Mac pass, Windows not run. |
| AG8 | Search for every tool, and for ones that moved | Each is found | Linux pass, Mac pass, Windows not run. |
| AG9 | Everything outside the panels | Each has a name | Linux pass, Mac pass, Windows not run. |

### Menus, workspaces and the strip

| # | Try | Expect | Result |
|---|-----|--------|--------|
| AG10 | Open each menu in the bar | Every line does something | Linux pass, Mac pass, Windows not run. |
| AG11 | Edit: select all, then none | The selection follows | Linux pass, Mac pass, Windows not run. |
| AG12 | File: save, save as, open, open recent | The network comes back as it was | Linux pass, Mac pass, Windows not run. |
| AG13 | Edit: undo and redo | The change goes and returns | Linux pass, Mac pass, Windows not run. |
| AG14 | Network: add a node, import, study area | Each opens its tool | Linux pass, Mac pass, Windows not run. |
| AG15 | Network: recompute links | The amber line at the foot goes | Linux pass, Mac pass, Windows not run. |
| AG16 | Run: play, pause, one step | The clock agrees | Linux pass, Mac pass, Windows not run. |
| AG17 | Run: run to a time | It says so, and stops there | Linux pass, Mac pass, Windows not run. |
| AG18 | Run: physics, checkpoint, record | Each takes | Linux pass, Mac pass, Windows not run. |
| AG19 | View: fit, layers, labels | The map and the strip agree | Linux pass, Mac pass, Windows not run. |
| AG20 | View: map style | The map changes | Linux pass, Mac pass, Windows not run. |
| AG21 | View: text size | It changes, and comes back | Linux pass, Mac pass, Windows not run. |
| AG22 | A layer from the menu, then from the strip | Both show the same state | Linux pass, Mac pass, Windows not run. |
| AG23 | Window: a panel under the map | It comes to the front | Linux pass, Mac pass, Windows not run. |
| AG24 | Window: each tool by name | Each opens | Linux pass, Mac pass, Windows not run. |
| AG25 | Window: map in its own window | It opens, and follows the first | Linux pass, Mac pass, Windows not run. |
| AG26 | Help: manual, shortcuts, licences, what is new | Each opens | Linux pass, Mac pass, Windows not run. |
| AG27 | The ? key | The list of shortcuts | Linux pass, Mac pass, Windows not run. |
| AG28 | Search, by its box and by Ctrl K | Results open the place, not only the page | Linux pass, Mac pass, Windows not run. |
| AG29 | Every single-key shortcut | Each does what the list says | Linux pass, Mac pass, Windows not run. |

### Properties and the timeline

| # | Try | Expect | Result |
|---|-----|--------|--------|
| AG30 | Choose a node on the map, in the list and on the timeline | All three agree | Linux pass, Mac pass, Windows not run. |
| AG31 | Fold and unfold groups, then reload | Remembered | Linux pass, Mac pass, Windows not run. |
| AG32 | Name, place, height | Each takes and the session agrees | Linux pass, Mac pass, Windows not run. |
| AG33 | Type a number in every blue value | The session holds it | Linux pass, Mac pass, Windows not run. |
| AG34 | Drag a blue value; arrows; Escape | Follows, steps, and lets go | Linux pass, Mac pass, Windows not run. |
| AG35 | Right-click a value: Reset; then the group's Reset | The value goes back; the group goes back to how it was when the node was opened | Linux pass, Mac pass, Windows not run. |
| AG36 | Power | Battery, panel and draw, and a year | Linux pass, Mac pass, Windows not run. |
| AG37 | Rename to a name in use | Refused in words | Linux pass, Mac pass, Windows not run. |
| AG38 | Regions | Set and read back | Linux pass, Mac pass, Windows not run. |
| AG39 | Wipe | Asks first, and says what goes | Linux pass, Mac pass, Windows not run. |
| AG40 | Console, output, serial port | Each fills | Linux pass, Mac pass, Windows not run. |
| AG41 | Messages from a companion | Sent, or says who is out of reach | Linux pass, Mac pass, Windows not run. |
| AG42 | Radio presets | Each named, and the session takes it | Linux pass, Mac pass, Windows not run. |
| AG43 | Connect | Every way in is listed with its address | Linux pass, Mac pass, Windows not run. |
| AG44 | Device | What it is told at boot | Linux pass, Mac pass, Windows not run. |
| AG45 | Choose a link | Both directions, with the verdict first | Linux pass, Mac pass, Windows not run. |
| AG46 | Right-click empty map | Place a node here fills in the spot | Linux pass, Mac pass, Windows not run. |
| AG47 | Choose several nodes | One panel for all of them | Linux pass, Mac pass, Windows not run. |
| AG48 | The strip: zoom, fit, scale | The map follows | Linux pass, Mac pass, Windows not run. |
| AG49 | The strip: which nodes | The filter says what it is doing | Linux pass, Mac pass, Windows not run. |
| AG50 | The strip: map style | Three, each drawn | Linux pass, Mac pass, Windows not run. |
| AG51 | Save a picture of the map | Asks where, and refuses half a path | Linux pass, Mac pass, Windows not run. |
| AG52 | Timeline: how much time is shown | The ruler changes | Linux pass, Mac pass, Windows not run. |
| AG53 | Drag the playhead ahead | It runs to there, and the line stays under its marker with a scroll bar showing | Linux pass, Mac pass, Windows not run. |
| AG54 | Find a row on the timeline | Only its rows are left | Linux pass, Mac pass, Windows not run. |
| AG55 | The dot on a row | Stops and starts that node | Linux pass, Mac pass, Windows not run. |
| AG56 | Click a bar or a tick | Opens Packet | Linux pass, Mac pass, Windows not run. |
| AG57 | Every panel under the map | Each shows | Linux pass, Mac pass, Windows not run. |
| AG58 | Record | File, Wireshark, log | Linux pass, Mac pass, Windows not run. |
| AG59 | The transport over the timeline | Clock, speed and the firmware chip | Linux pass, Mac pass, Windows not run. |

### Every tool, used

| # | Try | Expect | Result |
|---|-----|--------|--------|
| AG60 | Select and arrange | Keep, Remove, and Undo after it | Linux pass, Mac pass, Windows not run. |
| AG61 | Measure | A distance and a bearing | Linux pass, Mac pass, Windows not run. |
| AG62 | Move nodes | The session has the new place | Linux pass, Mac pass, Windows not run. |
| AG63 | Study area | Found, added, removed | Linux pass, Mac pass, Windows not run. |
| AG64 | Terrain and buildings | Says what is under each link | Linux pass, Mac pass, Windows not run. |
| AG65 | Coverage, and each planning question | Drawn in the colours its key gives, with Add up | Linux pass, Mac not run, Windows not run. |
| AG66 | Schedule and pass conditions | Added, and each removed by its × | Linux pass, Mac not run, Windows not run. |
| AG67 | Clock | Runs to a time | Linux pass, Mac not run, Windows not run. |
| AG68 | Change many nodes | Every node answers | Linux pass, Mac not run, Windows not run. |
| AG69 | Checkpoints | Kept under a name, and gone back to | Linux pass, Mac not run, Windows not run. |
| AG70 | Packet | What every node did with it | Linux pass, Mac not run, Windows not run. |
| AG71 | Link budget | Both directions, and the full budget | Linux pass, Mac not run, Windows not run. |
| AG72 | Routes | Drawn on the map | Linux pass, Mac not run, Windows not run. |
| AG73 | Scoreboard | Sorted by each column | Linux pass, Mac not run, Windows not run. |
| AG74 | Capture | Recorded to a file, and stopped | Linux pass, Mac not run, Windows not run. |
| AG75 | Experiment | Runs, and warns what not to trust | Linux pass, Mac not run, Windows not run. |
| AG76 | Load sweep | Four rates | Linux pass, Mac not run, Windows not run. |
| AG77 | Network and fault injection | Each acts on the node named | Linux pass, Mac not run, Windows not run. |
| AG78 | Project and session | Saved and opened | Linux pass, Mac not run, Windows not run. |
| AG79 | Scripts and session commands | Run from the panel | Linux pass, Mac not run, Windows not run. |

### Preferences, themes and docking

| # | Try | Expect | Result |
|---|-----|--------|--------|
| AG80 | Open Settings from the menu | It is only there | Linux pass, Mac not run, Windows not run. |
| AG81 | Point at every setting | The Info box describes it | Linux pass, Mac not run, Windows not run. |
| AG82 | Change one, close, open | Kept | Linux pass, Mac not run, Windows not run. |
| AG83 | Every theme and accent | The window follows | Linux pass, Mac not run, Windows not run. |
| AG84 | Words in every theme | Readable | Linux pass, Mac not run, Windows not run. |
| AG85 | The logo in every theme | Still the logo | Linux pass, Mac not run, Windows not run. |
| AG86 | Dock panels anywhere, off | No drop places | Linux pass, Mac not run, Windows not run. |
| AG87 | Turn it on | The same arrangement, now movable | Linux pass, Mac not run, Windows not run. |
| AG88 | Drag a panel to each edge | It lands there; in a narrow column Events is a list | Linux pass, Mac not run, Windows not run. |
| AG89 | A different arrangement in each workspace | Each keeps its own | Linux pass, Mac not run, Windows not run. |
| AG90 | A panel's ≡ with docking on | Move to, Panels, Reset this workspace | Linux pass, Mac not run, Windows not run. |
| AG91 | Every tool with docking on | Opens docked | Linux pass, Mac not run, Windows not run. |
| AG92 | Reload | The arrangement is kept | Linux pass, Mac not run, Windows not run. |
| AG93 | Reset | Back as it started | Linux pass, Mac not run, Windows not run. |
| AG94 | Start with settings saved by an older build | Opens, and keeps what still means something | Linux pass, Mac not run, Windows not run. |

### The breadboard

| # | Try | Expect | Result |
|---|-----|--------|--------|
| AG100 | Open an empty one | Says it is empty; no properties until something is chosen | Linux pass, Mac not run, Windows not run. |
| AG101 | Search the parts tree | Finds a part by its board's name | Linux pass, Mac not run, Windows not run. |
| AG102 | Add by click and by drag | Both land | Linux pass, Mac not run, Windows not run. |
| AG103 | Choose a part | Its properties open | Linux pass, Mac not run, Windows not run. |
| AG104 | Drag a link and set it to Weak | Drawn weak | Linux pass, Mac not run, Windows not run. |
| AG105 | Lay out a chain, play, send an advert | Every node hears it | Linux pass, Mac not run, Windows not run. |
| AG106 | Add five instruments to one node | None covers another, each reads | Linux pass, Mac not run, Windows not run. |
| AG107 | Save it, open it from the tree | Parts and instruments return | Linux pass, Mac not run, Windows not run. |
| AG108 | Zoom, menus and right-click | Each answers | Linux pass, Mac not run, Windows not run. |

### When something is wrong

| # | Try | Expect | Result |
|---|-----|--------|--------|
| AG120 | Import from an address that is off, not a mesh site, and not an address | Three different plain answers | Linux pass, Mac not run, Windows not run. |
| AG121 | A study area that does not exist | Says what to try | Linux pass, Mac not run, Windows not run. |
| AG122 | Open a network that is not there | Names the ones that are | Linux pass, Mac not run, Windows not run. |
| AG123 | A node stopped by hand | Start is beside the words | Linux pass, Mac not run, Windows not run. |
| AG124 | Compare to a real network that is off | Says it could not be reached | Linux pass, Mac not run, Windows not run. |
| AG125 | Change many nodes with nothing running | Start is in the panel | Linux pass, Mac not run, Windows not run. |
| AG126 | Record into a folder that will not take it | Says which folder, and nothing records | Linux pass, Mac not run, Windows not run. |
| AG127 | Settings › Resources | Says what each download is for | Linux pass, Mac not run, Windows not run. |

### Guided

| # | Try | Expect | Result |
|---|-----|--------|--------|
| AG130 | The Start screen | Six goals | Linux pass, Mac not run, Windows not run. |
| AG131 | Open each goal | Its first step is explained | Linux pass, Mac not run, Windows not run. |
| AG132 | Watch a message travel | Arrives, or says where it stopped | Linux pass, Mac not run, Windows not run. |
| AG133 | Why can't these two hear each other | A verdict each way | Linux pass, Mac not run, Windows not run. |
| AG134 | Will a repeater here work | What it would hear | Linux pass, Mac not run, Windows not run. |
| AG135 | Back to Full | The workspaces return | Linux pass, Mac not run, Windows not run. |

### One board of each kind

| # | Try | Expect | Result |
|---|-----|--------|--------|
| AG140 | An nRF52 board with a Bluetooth companion | Starts, and hears the others | Linux not run, Mac not run, Windows not run. |
| AG141 | Connect to it over Bluetooth | A wrong number is refused; the one on its screen opens, and a message crosses | Linux not run, Mac not run, Windows not run. |
| AG142 | An ESP32 board with a Wi-Fi companion | Starts, and hears the others | Linux not run, Mac not run, Windows not run. |
| AG143 | Its Wi-Fi | Joins the bench's network, and its companion port answers | Linux not run, Mac not run, Windows not run. |
| AG144 | Its USB | Shows up as a serial port. Not on macOS, which has no USB/IP client | Linux not run, Mac not run, Windows not run. |

### A machine that has never run it

| # | Try | Expect | Result |
|---|-----|--------|--------|
| AG150 | First start | Guided, six goals, no message | Linux pass, Mac not run, Windows pass. |
| AG151 | The firmware chip | Names the builds that are missing, and Download gets them | Linux pass, Mac not run, Windows pass. |
| AG152 | Start on a node with no build | Offers it, Not now leaves it, Download and start starts it | Linux pass, Mac not run, Windows pass. |
| AG153 | Play after that | Asks nothing more | Linux pass, Mac not run, Windows pass. |
| AG154 | Settings | Opens without a complaint | Linux pass, Mac not run, Windows pass. |

### The real window

| # | Try | Expect | Result |
|---|-----|--------|--------|
| AG160 | Every menu, a panel in its own window, docking by the mouse | As in the browser | Linux not run, Mac not run, Windows not run. |
| AG161 | Close it and open it | The arrangement returns | Linux not run, Mac not run, Windows not run. |

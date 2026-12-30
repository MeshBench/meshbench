# Changelog

Notable changes to MeshBench, newest first.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and
the version numbers follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

**The 3 in MeshBench 3 is the third interface, not a promise of stability.** The
interface may change between releases, and this file is the only notice: there
is no deprecation period behind it. Three things are the
exception, because a mismatch there is refused at runtime rather than guessed
at: the control protocol number, the rule that a client and the workbench it
drives are the same release, and the fixture format, which refuses a file
written by a later build. [`docs/compatibility.md`](docs/compatibility.md) says
what each of those promises, and what has to be true before stability is
promised.

**The 0.0.x entries below were reconstructed from the commit history.** Those
four releases shipped with identical installation notes and no record of what
had changed in them - which is the gap this file exists to close.

## [Unreleased]

MeshBench 3, the redesigned interface, over the same session the workbench and
headless mode drive; emulated boards treated as hardware, with Bluetooth,
Wi-Fi, virtual USB, blank boards for web flashers and power measured from what
the chip and the processor did; the chip model at virtual-sx1262 v1.9.0 and
Espressif's QEMU fork at -37.

### Added
- **Flash wear**, on an emulated board's Device page: how much of each chip's rated
  life is used and how long it would last at this pace. Also a chart reading and
  `board.wear`
- **Cut power**, on an emulated board's Device page: its power goes without
  warning, and a page it was erasing is left half done, as a real chip leaves it.
  A script can time the cut to the next save, with `node.cut_power`
- **Spread of starts**, in Boot settings: the time node starts are spread over
  (`stagger_ms`). It was kept and never used
- **Links that work**, in Against the real network: how many links that really work
  the model agrees with, and how many it says work that were never heard. It
  counts the packets an observer missed, and offers the extra loss that gets as
  many wrong each way
- **Traffic**, in Import a network: an import can carry the real network's own
  packets, up to the last 24 hours of them from its CoreScope site, so it is as
  busy as the real one (`traffic.fetch`)
- **An antenna's measured pattern**, from its maker's `.msi` or `.pln` file:
  **From a file** under Type in a node's Antenna settings
- **A long run no longer fills the memory.** It keeps its newest 2 million events
  and lets the oldest go: **Run history**, in Settings, or `events.keep`. Counts,
  scores and checks still cover the whole run
- **Noise floor**, on a node's radio: how noisy the place it stands in is, as the
  real node reports it. A noisy site hears less and is heard as well as before
  (`node.noise`)
- **An import from CoreScope brings the noise of its sites**, from the noise
  floors its observers report. With five or more, the other nodes are given the
  middle one.
- **Region names**, in Import: regions to look for when a CoreScope site does not
  list its own. Reading its traffic now says how many messages carry a region
  nobody has named; before, it named none and said nothing
- **Interference**, on an emitter's panel: how much of the time it is on, and how
  long each burst lasts (`node.emitter`)
- **An emulated nRF52 board can switch itself off and wake again**: when its
  battery recovers, when USB goes in, or on a button. The bench says when a
  board is switched off.
- **Set charge and Console cable in**, on a Breadboard battery: start from a
  nearly empty cell, or run with no USB, and the board's firmware reads it
  (`node.power` with `charge_pct` and `console_cable`)
- **Edit on every firmware build**, downloaded or not, and from a node's
  **More firmware** too: its board, type, bootloader and whether it needs a
  card, in one place. What is set goes with later releases of the same program.
- **Boards, on every firmware source**: the names it publishes under and the
  board each one is, any of them changeable, with room to add more. A file whose
  name does not say what it is can be given a board and a type there.
- **Any web page that links to firmware can be a source**, not only one laid out
  as mesh-rs's is.
- **Coverage detail in the Coverage panel**, from 240 to 3840 squares, with the
  size of a square on the ground, and **Area** to draw only what is on screen.
  **Stop** ends a coverage being worked out.
- **Hide and Show** for coverage, in the panel and under the map.
- **Study area** is a layer of the map: its dashed outline starts off.
- **More firmware**, beside a node's build, opens the Firmware page on every
  build there is for its board and role, whoever publishes it. **Use on** the
  node downloads it where it has to and puts it on. **Change build** has it too.
- **mesh-rs** is a firmware source, read from its own downloads page. Its
  nRF52 builds arrive as update packages with the bootloader and SoftDevice
  they need, and a node pinned to one starts behind that bootloader, as the
  board does. Its T-Deck companion runs too, Bluetooth included
- **A build can name the bootloader it needs, on every emulated board**:
  **Bootloader** on a build under Firmware, or **Choose bootloader…** in a node's
  Device controls, takes a `.zip` or a `.hex` for an nRF52 and a `bootloader.bin`
  for an ESP32, and every node given the build starts behind it. Auto-reload
  watches it too, and a board flashed over USB with a bootloader and then a
  firmware is kept as both (`node.bootloader_use`, `firmware.update` with
  `bootloader`)
- **A running nRF52 board is flashed over virtual USB**, as an ESP32 already was:
  a flasher resets it into its bootloader and sends a firmware or a bootloader.
  **Flash over virtual USB** is beside **Choose bootloader…**, on a node and in a
  build's details. `nodes.stats` answers `flashed` for a board running what was
  written to it that way
- **Any firmware source can be edited**, those that come with MeshBench included:
  its address, name, note and whether its pre-releases count
  (`firmware.source.edit`). **Put back as it came** undoes it. A publisher's web
  page can be added as a source beside a repository and a folder
- **The arrow keys roll a T-Deck's trackball**, and Shift+Enter clicks it, with
  the board's screen clicked first. Arrow buttons beside the screen do the same
- **The Firmware page works on whichever bench it was opened from**, and **Nodes
  on** picks any other that is open. Its list, its counts and **Use on…** were
  always the network in front, never a Breadboard
- **A PIN a board shows only while it pairs** can be typed when it appears:
  press **Connect** with no PIN, as on a phone (`bluetooth.connect` with `ask`,
  then `bluetooth.pin`)
- **A build whose Bluetooth MeshBench does not know** says so on its Bluetooth
  card, with what to do instead. It used to have no card, and could stop without
  a reason
- **Ctrl-click selects several nodes**, on the map and in every list of them, and
  takes one out again. What the panel shows is set on all of them at once: build,
  regions, preset, antenna and height, starting and stopping, and a command typed
  at every console. `nodes.antenna`, `radio.preset`, `nodes.regions` and
  `fleet.send` take a list under `nodes`
- **Line of sight along a chain of nodes**, as one drawing: the ground from the
  first to the last, a line from each mast to the next, and where it is blocked
  or only just clears. Asked for, never drawn by itself; `link.chain` and
  `link.chain_result` answer the same, and `link.result` answers `grazing` for a
  line that only just clears. Routes between two selected nodes wait to
  be asked for too
- **The bench clock**: the date and time a run stands for, beside Play, with the
  time since the start, UTC and the local time at a chosen place. The nodes'
  clocks, GPS, message stamps and the sun on every panel follow it, and it can
  be moved forward during a run (`sim.clock`)
- **Alphas**, on the development channel: `X.Y.Z-alpha.N`, with clients to match.
  The version running is shown above the update controls
- **A Breadboard skill for coding agents**, which places nodes, sets the links,
  sends a message and puts firmware on an emulated board. The skills open the
  window and ask first, and run without one only when somebody wants that
- **Open a recording in Wireshark**, from Record under the map, from Explain,
  Capture, and from the message when a recording stops. It loads the dissector
  and the columns, which opening the file from the desktop does not.
  `capture.open` does it from a script.
- **Undo and redo** for changes to a network or a Breadboard, from the Edit menu
  or Ctrl Z and Ctrl Shift Z, naming the change (`edit.undo`, `edit.redo`). A
  script's changes undo too
- **Duplicate** a node or a Breadboard part, with Ctrl D (`nodes.duplicate`), and
  remove what is selected with Delete
- The timeline, events, packets and scoreboard are under the Breadboard as they
  are under the map
- **What is connected** lists every app, port, phone and network on every node, on
  the map and the Breadboard, with **End** for each (`connect.list`)
- An ESP32 build made with PlatformIO loads as `pio run` leaves it: where
  `bootloader.bin` and `partitions.bin` are beside `firmware.bin`, the three are
  joined, on import, on a reload and in a folder that is followed. Its board and
  application are read from the folder it was built in
- A program PlatformIO built for a computer, always called `program`, takes its
  application from the folder it was built in, so MeshCore's Linux repeater
  imports without being told what it is
- A load sweep says at which rate the mesh stops keeping up, and draws how many
  nodes each message reached. It drew total deliveries, which go up with the rate
  even while most messages are lost
- An experiment can try any firmware setting at several values from its panel, not
  only from a script: how long repeaters wait, the most hops, or **Another
  setting…** by the name the console gives it
- **Import a network** from a Beacon server or from a CSV, KML, KMZ or GPX file of
  positions, as well as from CoreScope (`import.file`)
- Networks, firmware, positions and areas open by dropping the file on the window
- **Save…** writes everything a node printed to a file (`node.output_save`)
- **Focus** on a node of the map, as on a device of the Breadboard
- A light theme
- Right-click the map to **add** a repeater, companion, room server or observer in
  one step, named and ready to run
- An empty network can be started over a hill or a small village, not only a place
  with an outline
- Empty panels say why they are empty and have the button that fills them
- **Focus on one device** on the Breadboard: its screen, buttons, console,
  output, USB port, debugger and every reading fill the bench, with a picker for
  the next device. Escape goes back
- A device on the Breadboard has a USB port of its own: **Give it a USB port**
  and **Plug it in**, on a board running anything, not only a blank one. The bench
  shows the port's name, such as `/dev/ttyACM0`, on the device
- A board's screen on the Breadboard can be touched and typed on where it stands
- A companion on a board can run its Bluetooth image or its USB one, picked in
  **Build**, and either can be downloaded there
- `node.debug` with `show` answers whether a node can be debugged without
  turning it on, and a second debugger is given a port of its own where 3333 is
  taken
- **Full is laid out as a tool.** A menu bar, the modes as workspaces, one row
  of tool icons, a strip of map controls under the map, and a timeline with a
  row for every node and a playhead to drag. An Info box at the foot of the
  panel describes whatever is under the pointer, in place of notes on the
  panel. Guided is the last workspace in the row and keeps its explanations
- A node is one list of folding groups in Full: drag a value to change it, click
  to type it, right-click it for its script line, and **Reset** puts a group back
- **Colour themes** and an accent colour, in Settings, Interface
- **Dock panels anywhere**, in Settings, Interface: drag a panel by its tab to an
  edge of the window or into another group, with an arrangement for each mode.
  It is off until it is turned on
- The breadboard's parts are a tree to search and fold in Full, and Settings is
  laid out as preferences there
- **Testing a branch or pull request needs nothing installed.** The first build
  downloads the build tools, one compiler with everything in it, and a branch on
  GitHub is fetched without git. It used to need git, bash, a compiler and a
  checkout of the build sources, which no installer brings. **Build tools** in
  Resources removes them again
- **Get USB driver**: on Windows, plugging in a virtual board offers the signed
  driver it needs, fetches it and opens its installer. After that a board plugs
  in without an administrator
- **Let phones in**: where Windows Firewall is keeping phones out, a node's
  Connect tab says so and puts it right after one permission prompt.
  `firewall.state` and `firewall.allow` do the same from a script
- A blank board offers everything it needs as one download, and **Start another
  board** begins the next while the last keeps running
- The scoreboard sorts by any column
- A running board's screen can be touched and typed on: in a node's Device tab,
  click the picture to touch a board with a touch panel, and type where it has a
  keyboard. Its buttons sit underneath and are held for as long as the mouse
  holds them, so a long press reaches the firmware as one. `board.touch` takes
  `picture` for a point on the drawn screen, and `board.profiles` names the
  boards with `touch` and a `keyboard`
- Running a command from the search box shows what it answered: a table where
  that is a list, with **Copy** for the whole of it. It used to say only that
  the command had run
- The panels change size: drag the edge of the tool list, the side panel or the
  tabs under the map, or use the arrow keys on it. Double-click puts one back
- The map, each tab under it, and a breadboard node have windows of their own.
  What is picked on the map in one window is picked in the other
- A saved arrangement keeps the panels' sizes and the windows open beside the
  main one, and opens them again where they stood. Wayland desktops place
  windows themselves, so there only the size comes back
- **Boot settings** in Settings: what every node is told when it starts, from
  names and regions to loop detection and commands of your own, and **Send to
  them now** for the nodes already running
- Settings has controls for boards nobody has seen start, for wiping what nodes
  remember, and for where terrain is kept. A companion that disagrees with its
  node's radio settings offers **Use the node's settings**, a raw command shows
  what the firmware answered, and **Ask it** reads a node's regions back
- Moving a node on the map, and starting a new breadboard over one with parts
  on it, can be undone from the message that says so
- The Firmware page starts from what the network runs, one line per build with
  the newer release and an Update beside it, then every build that exists for a
  device: pick a board, and filter by what it does (Repeater, Companion, Room
  server, Other), by who publishes it, by Bluetooth or USB, or by what is
  already here. `firmware.fleet`, `firmware.devices` and `firmware.shelf`
  answer the same to a script
- **The Station G2 runs**, with its screen and button
- Resources is a page of its own in Settings, filtered by board, by kind and by
  what is on this computer, and `resource.list` names the boards each row is for
- ZephCore, MeshCore on Zephyr, is among the firmware sources. Its nRF52
  builds run, and its Heltec V3, V4, Tracker V2, LilyGo T3S3 and T-Beam ones,
  the companions over Bluetooth among them
- The installers carry the MeshBench window (`meshbench3`) and open it: the Start menu entry on Windows, the application on macOS, the launcher entry from the deb and the AppImage. `meshbench` beside it stays the command line, and `meshbench workbench` still opens the older window. The deb asks for WebKitGTK 4.1; the AppImage carries its own, with the helper programs and TLS module it needs, so it starts on a desktop that has none; on Windows it is drawn by WebView2. No release build had included the window before, nor the Linux VM's guest agent, which both binaries now embed.
- A console of defmt binary records reads whole when the build names the ELF
  it was made from: the build's **Symbols** (`firmware.update` `symbols`)
  give the format strings, so each record shows as its timestamp, level and
  the line as written, numbers included. Without it the console still shows
  each record's text.
- An emulated nRF52 board keeps its bootloader and SoftDevice when its build
  changes, as a real one does, so an update that replaces them (a
  SoftDevice-and-bootloader package sent over Bluetooth, then any application
  after it) stays on the board. `node.bootloader` says which it holds and
  where they came from; `node.bootloader_restore` puts the maker's back. Both
  are on the node's Device tab, which also says which update protocol the
  bootloader speaks.
- `bluetooth.update` speaks Nordic Secure DFU as well as the legacy protocol,
  so a board behind a secure bootloader (mesh-rs's fleet bootloader) takes a
  signed package, and the bootloader checks its signature on the emulated
  CryptoCell. It puts the board into update mode the way an application asks
  to be, through GPREGRET and a soft reset, rather than typing `start ota`,
  so it works whatever the board runs; and it refuses a package made for the
  other protocol by name.
- Your own builds by Browse, one file or a whole folder: System > Firmware >
  **Browse…** and **Browse a folder…** read every file before anything is
  imported (`firmware.inspect`) - UF2 family, ESP32 chip and partition table,
  ELF machine, Intel HEX, update packages, programs for this computer - and
  show which board and application each is, whether it runs there and why
  not, and the nodes on the bench it fits, the first file in the table having
  a node where two fit it. **Import** (`firmware.import_many`) imports the
  ticked ones and can pin them; Intel HEX and ARM ELF images are stored as
  UF2. The old **Import my build…** button sent no role and was always
  refused.
- **Auto-reload on change** for an imported build (`firmware.watch`,
  `firmware.watching`, `firmware.reload`): when the file it came from
  changes and settles, the build is taken again and the running nodes on it
  restart, so a firmware being built is on the bench when its build finishes.
- A build for this machine can be a program made for a Linux board with an SX1262 on spidev, run unmodified: its settings (Linux program in its details, or `firmware.update linux`) give its command line, with the node's radio and wiring filled in, and the lines its radio uses; virtual-sx1262's preload library answers its radio and keeps its clock in step with the run. A node can carry its own command line and wiring for such a build (Own wiring in its Device tab, or `node.linux`), kept in the fixture. MeshCore's Linux port runs beside meshcore-native nodes and hears and is heard by them, and the same seed gives the same run. The library comes with the chip model, from virtual-sx1262 v1.8.0.
- On Windows and macOS a build for a Linux board runs in a small Linux virtual machine, one for the bench, started the first time a Linux node needs it: QEMU's x86_64 build from our fork (using the Windows hypervisor where it is on) and an image put together on the computer from Ubuntu 26.04's kernel and C runtime and the chip model's preload library. Setup offers both as downloads and says which nodes need them; a build's details say where it runs. Its traffic is the same, transmission for transmission, as the same build run directly on Linux.
- **MeshBench 3** (`cmd/meshbench3`), a Wails and Svelte window: Guided and
  Full modes, the Field map and the Breadboard, node tabs, the System screen,
  checkpoints and history. Every number it shows comes from a verb, so a
  script reads what the window shows.
- **The firmware library reads builds from MeshCore's releases, the forks,
  web-flasher manifests and a folder of builds**, each knowing its device and
  whether it runs here. Change build per node,
  for this computer or an emulated board.
- **Bluetooth on the emulated nRF52, ESP32 and ESP32-S3 boards.** The
  workbench connects as a phone would, or this computer's own adapter
  advertises the board to a real phone (BlueZ, WinRT, CoreBluetooth). A
  repeater takes a MeshCore update over Bluetooth through its maker's
  bootloader. A board that asks for Secure Connections pairing gets it.
- **Wi-Fi on the ESP32 boards**: the board's own access point and web page,
  or the bench's network and its companion port (`wifi.set`).
- **Virtual USB**: a board plugged in over USB/IP as a serial device, and blank
  ESP32 and nRF52 boards (RAK4631, Heltec T114, XIAO nRF52840, SenseCAP Solar
  P1) that flasher.meshcore.io or `adafruit-nrfutil` flashes as it would a
  real one. **Enter DFU mode** reaches the firmware, which restarts into its
  bootloader within a second.
- **Power, RAM and storage from the emulated hardware**: the radio's time in
  each physical state, the processor's executed instructions, RAM high-water
  and how full each flash and card is (`node.power`, `node.channels`).
- **System › Simulation › ESP32 clock › Half speed** (`emu.esp32_half_speed`)
  runs an in-step ESP32 about twice as fast; power is priced at the rate it
  ran, and the firmware's own work takes twice as long.
- **Test a branch or PR** (Breadboard › Start from): fetches and builds a
  MeshCore branch or pull request, and puts the bench on it once every node
  runs the build (`firmware.build_ref`).
- **`packet.journey`**: who relayed a message, who heard it and stayed quiet,
  and who never heard it. **`test.record`** keeps a script's own checks with
  the session and writes them beside the capture. **`companion.raw_reply`**
  reads what the firmware answered a raw command.

- `nodes.undelete` puts back what the last delete took, and deleting a node or
  clearing a bench offers **Undo**. `node.rename` renames a node on the map,
  and its name, antenna and gain are on its panel.
- A network, or a bench, that was not saved when MeshBench stopped is offered
  at the next start, and a save that fails offers **Save it somewhere else**.
- A crash with no known fix offers the build the node ran before
  (`node.previous_firmware`) and a report to copy.
- `plan.routes` answers `gap` when there is no route: the nearest two nodes
  either side of the break, which the map shows.
- `bench.serve` takes a `port`; `bluetooth.state` says how long an update has
  left (`left_s`).
- Measuring a network's links can be stopped, from Events and jobs.
- The archive for Linux carries `start-meshbench.sh`, which starts MeshBench or
  names the libraries this computer lacks and the command that installs them.
- Five more emulated boards pass the board probe and are offered: the T-Beam
  SX1262, T-Beam 1W, Station G3, Heltec Wireless Paper and Vision Master E213.
  Meshtastic's nRF52 builds run on all six nRF52 boards it is published for.

### Changed
- **The emulators carry a newer chip model** (virtual-sx1262 v1.9.0, QEMU -36).
  A board's firmware reads the noise around it, and an ESP32 board is told how
  strong each packet was and when one failed. Native builds of MeshCore 1.19.0
  have it too: delete one on the Firmware page and download it again
- **`provisioning.set` refuses `advert_hops`**, which sent a command MeshCore does not
  have. `flood_max_advert` is the limit it has
- **Results are called an estimate, not a best case.** The excess loss that stands
  in for trees and buildings makes some links too weak: 41 of 91 heard for real in
  Italy came out too weak to work
- **`meshbench workbench` and the clients' `launch` open MeshBench 3**, with its
  flags: `-view`, `-play`, `-fixture`, `-seed` and `-control-socket`. The flags
  that only the MeshBench 2 window had are refused, and `-seed` and
  `-list-fixtures` are new to `meshbench3`. The network opened when none is
  named is `fife-strict`
- **The MeshBench 2 window is no longer built or shipped.** Its source is on the
  `meshbench-2` branch. Its board view, which compared a board's declared wiring
  with what the firmware left in the chip, has no equivalent in MeshBench 3
- **MeshCore nodes are told the network's radio settings when they start.** They
  ran on whatever their build came with, so a preset changed the sums and not the
  radios. **Tell it the network's radio settings**, in Boot settings, turns it
  off (`provisioning.set` with `set_radio`). A published companion image on a
  board is left to the app that connects to it (#830)
- Every node in the Fife, Scotland and Ireland networks runs MeshCore 1.19.0
  rather than 1.17.1
- Guided and Full wear one theme. Standard is grey in both, and MeshBench is the
  purple of the logo
- A run starts at midnight on 21 December 2026 unless its clock is set, and a
  solar panel's day is the bench clock's rather than its own
- A device in focus is drawn as large as fits, with nothing to scroll
- **`meshbench` on its own opens MeshBench 3** where it is installed.
  `meshbench workbench` still opens the older window
- **Live feed** in Run is called **Against the real network**, as in Compare: they
  are one panel
- What went wrong stays on screen until it is closed, stacked beside any other.
- Failures that reach the network say what happened in plain words, the same
  way for every download.
- A node cannot be given a position, power, height or name that makes no sense,
  and firmware built for another chip is refused at import.
- The Breadboard has no flood button. Traffic starts from a node's own
  firmware, and **Send an advert** is on its panel.
- This computer, in Settings, says what each thing is for in a line, with the
  detail under **More**.
- **The Breadboard keeps its bench**: a build or link change restarts only
  what it has to, the companion's app link reconnects by itself, settings a
  restart would lose are shown, a reload keeps the drawing, and a failed build
  keeps the compiler's own words.
- **Chip model virtual-sx1262 v1.8.1** (ABI 1.10): the part's time in each
  physical state, a SetRxDutyCycle that sleeps, and GetRssiInst reporting the
  air now rather than the last frame heard. Its Linux library loads on glibc
  2.36 and later, which covers Ubuntu 24.04 and Debian 12.
- **QEMU v9.2.2-meshbench-sx1262-33**: lockstep under `-icount`, the power
  record, a classic ESP32 that comes back from a software reset, the ESP32-S3's
  USB OTG port, the second analogue converter of both chips, Wi-Fi on Windows,
  and a serial port that web flashers' newer stubs start on.
- **The board checks have a Console column**: a command typed at the board is
  answered, or the check fails and says why. The columns are in plain words.
- **An emulated nRF52's SPI devices follow the pins they are wired to.** The
  radio and the colour panel answer whichever SPI controller the firmware
  points at their clock pin, not only the one the board's own firmware uses,
  so a Heltec T114 image that drives its SX1262 from SPIM2 reaches the radio.
  The pins are in the board profile (`RadioSCK`, `PanelSCK`); a board without
  them keeps one device per controller.
- **A board's bootloader is only booted under an image built for its
  SoftDevice.** An image linked for another SoftDevice boots on its own, as
  on a board whose firmware installed its own bootloader: Heltec's T114
  bootloader is built for s140 6.1.1, and pairing it with the 7.x an image at
  0x27000 needs left the board waiting in DFU mode.

### Fixed
- **Flash takes as long to erase and write as it does on the chip**, on nRF52840
  and ESP32 boards and on the external flash of the SenseCAP Solar P1 and XIAO
  nRF52840. A companion saving a long contact list now stops listening while it
  does, as a real one does.
- **An nRF52840 board that uses a memory address its chip does not have crashes**, as
  a real one does, and its note names the address. It used to read zero and carry
  on
- **Nodes stopped while a network is still starting stay stopped** when a setting is
  changed. All of them came back on
- **The comparison with the real network used the weaker direction of a link for both.**
  Each reception is now compared with its own direction
- **One node that would not start left every other node untold.** The rest ran
  with no name, clock or regions, so they dropped every scoped message
- **Two imported nodes whose names differ only in punctuation both start.** They
  shared one folder, and the second was refused
- **A repeater somewhere loud measures its noise floor right.** It started up
  before it was told the level of its channel, and stuck near -120 dBm
- **Both RF modes lose the same packets to damage before the data.** Waveform
  mode refused a header whose checksum passed, and lost a packet to one bad
  preamble symbol; calculated mode forgave a lost sync word
- **Interference that comes and goes** spoils the packets it lands on, rather
  than being averaged into a steady hum that harmed none
- **Calculated mode counts collision damage as the coding does**: one lost symbol
  in each block is repaired, not one in the whole packet
- **Waveform mode carries SF5 and SF6.** Every frame at those settings was sent
  as a bare preamble, and nobody received one
- **Calculated mode has a receiver clipping.** The setting did nothing there. A
  signal loud enough to clip the receiver now costs a weaker one as much as in
  waveform mode
- **Radios a little off frequency hear each other, and ones too far off do not.**
  Two radios set 1 kHz apart were deaf to each other, and a crystal could be any
  distance out for nothing. Both now follow the SX1262's limit, a quarter of the
  bandwidth
- **A receiver follows one packet at a time, and the right one.** On a busy mesh
  it could forget what it had been receiving, and then decode two packets at
  once or lose one to a packet it never had. A node that had just finished
  sending was also held by packets it had been deaf to
- **Waveform mode hears no further than the chip's data sheet says.** It was up
  to 1.1 dB too good at SF10 to SF12, and 0.35 dB too deaf at SF7
- **Crystal error costs nothing, as on a real radio.** With it switched on,
  waveform mode lost up to 4 dB, and at some offsets SF10 could not lock onto a
  strong signal
- **An echo is the same in both directions.** A link with one switched on faded
  differently each way
- **Echo, fading and receiver loss work in calculated mode**, which ignored them
- **Firmware measures the noise that is really there.** Its noise floor and its
  interference threshold read the chip's idea of a quiet channel, or the last
  packet's strength, whatever was around it. They now read the power in the
  node's channel: its own noise, interference sources, and every network on the
  air. Needs the next chip model, ESP32 emulator and native builds
- **Calculated mode lost far too many packets on a busy mesh.** Two packets at
  once destroyed each other unless one was 6 dB stronger; measured on real
  receivers it is 1 dB. A collision with only the start of a packet's long
  preamble was fatal too, and is harmless. In a test of relays talking over each
  other it now delivers as many packets as waveform mode, where it managed a
  little over half (#827)
- **A node with no noise figure hears as well as the rest.** Turning on the
  receiver's gain boost, as MeshCore does, did nothing for it, so it was 2 dB
  deafer than every other node (#827)
- **Local noise hides a busy channel.** Listen-before-talk ignored interference
  sources, so a node beside a noisy mast still heard everything coming
- **Coverage, link budgets and the waterfall use each board's own noise
  figure** rather than 6 dB for all of them
- **Networks on different settings now interfere with each other**, in both RF
  modes. Another spreading factor, an overlapping channel or a loud signal
  beside the channel did nothing at all before, so UK Meshtastic could sit right
  on top of MeshCore for free. The waterfall and SDR observers show them too.
  Interference sources outside the channel now count as well
- **An SDR observer draws another network at its true width and place**, not
  squeezed onto its own channel
- **Calculated mode was too harsh on weak links.** It lost half the frames at
  the level where a real radio loses one in a hundred, and hops add up. It now
  follows the curve measured in waveform mode, so coding rate and packet length
  change the reach too (#827)
- **SF10, SF11 and SF12 reach as far as they should in calculated mode.** It
  dropped everything more than 10 dB under the noise, where they still work
- **A node finds the channel busy, or its receiver taken, by a frame too weak to
  read**, as a real one does. The limits for SF5 and SF6 were wrong and are fixed
- **Emulated boards know how well they heard a packet.** An nRF52 board is told
  about packets that arrived damaged, so its error count moves and its firmware
  can react. An ESP32 board is told that and the signal strength too, once its
  emulator is next updated; until now every link looked the same to it
- **Networks on one channel are kept apart by their sync word**, in both RF
  modes. Every frame went out with MeshCore's and no receiver looked at it, so
  a MeshCore and a Meshtastic radio on the same settings received each other.
  They still fill the channel and collide. A radio on inverted IQ hears only
  others that are, and a receiver waits by its own preamble setting. An emulated
  ESP32 board counts as MeshCore's until its emulator is next updated
- **Waveform mode lost good frames near the limit.** It could start reading one
  symbol late, on up to one frame in seven at the weakest signal that decodes
- **Meshtastic on an emulated RAK4631 has working random numbers and
  encryption.** The crypto engine's random number generator never gave the
  firmware any, so setting a region for the first time crashed the board and
  lost the setting. The nRF52 boards that use the same engine have it too (#831)
- **Time on air, overlap and range follow what a node's radio is really set
  to**, preamble included, and not only the network's settings. A node moved with
  `set radio`, `tempradio` or an app was still charged for the network's
  bandwidth and spreading factor (#830)
- **A companion answers after stray text on its serial port.** Bytes that were
  not a frame could be read as the length of one, and everything sent after them
  was swallowed. The same fault is gone from the Bluetooth connection to a phone
  (#829)

- On Windows, firmware builds from a folder with `[` in its name.
- Topographic and satellite tiles, and the heights the hills are drawn from, are
  kept on this computer once fetched, for a month or until the site can be
  reached again. Ground already looked at draws with no network. **Settings >
  Resources** has their size, under **map tiles**, and removes them.
- A square of the topographic map drawn in another style, at Haddington for one:
  OpenTopoMap sends some tiles empty. One is made from the four beneath it.
- Hills were sometimes drawn over the sea, in squares on the map. WebKit, which
  draws the page on Linux and macOS, now and then gives one map tile another's
  picture. Tiles are read another way, which it gets right.
- A map tile that did not arrive left a square at another zoom until the map was
  moved. It is asked for again, up to four times. **Map squares missing** says
  when some are given up on, where **No background map** was shown over a map
  that was there. **Try again** asks for only those.
- The map no longer turns grey once its hills load. They are shaded from terrain
  heights, on all three map styles.
- The **Coverage** button under the map hides coverage. It did nothing.
- Coverage of a whole network reaches 60 km round every station. It stopped in a
  straight line at the study area's border.
- **Coverage of this view** covers the view, not the whole network.
- A map zoomed with the buttons stays where it was put when a panel changes size.
- With only a Breadboard open, downloading a firmware or a resource, building a
  branch and stopping a download said "nothing is open on this bench"
- A bundled Mac download no longer says it is a compact one with emulators to fetch
- A node moved just as its links finished measuring could keep the links of the
  place it left, until something else changed: the older result arrived last
- A script told it was subscribed could miss an event sent at that moment, and
  wait for it for ever
- `mesh-rs`'s companion runs on the emulated T-Deck. The
  emulator did not know how firmware on `esp-radio` calls the Bluetooth
  controller, could not copy to or from external memory by DMA, did not report
  the end of what a peripheral sent, and never said the sound output had run
  out, so the board stopped at its first notification tone. None of it is
  particular to `mesh-rs`
- A board that asks for pairing before it is ready to answer is asked again,
  and one that gives itself a private Bluetooth address gets one
-- Changing a network starts only the nodes that were on. It started every node
  when any had been.
 Backspace on an emulated T-Deck typed an "a" in firmware that reads the
  keyboard's raw matrix, wadamesh among them
- **The update channel can be changed from the window.** The button for early
  releases asked for a channel the session does not have, and the panel showed
  the channel of the last check rather than the one chosen
- **One pre-release installs over another on Windows**, and a finished release
  over its own pre-release on Debian and Ubuntu
- **A command typed in a Breadboard console finds a contact by the name on
  screen.** `msg Bob hello` was refused as an unknown contact while `contacts`
  listed Bob
- A Breadboard screenshot taken from a script answers the path the picture is at.
  The folder in the answer did not exist
- **A bad packet's result can be read where it was sent.** Fault injection said
  the node's Console showed it, and nothing did: a repeater only counts what it
  threw away. **Ask its counts** asks, and shows its answer.
- **Bytes to a companion suggests a command, not a whole frame.** The framing is
  added, so the example it showed was read as another command, and an answer it
  had no name for was shown as a number.
- **Ground that has been downloaded is all used.** Now and then the last few
  squares under the links were skipped, and the network went on saying part of
  its ground was missing.
- **Emulated boards and Linux builds start on Windows in developer mode**, or
  where MeshBench runs as an administrator. A fetched emulator was found by a
  link with no `.exe` on it, which Windows cannot start.
- **Connecting an app to a node that is not running** says to press Play first,
  and the Info box names a two-line button by its first line.
- **Guided steps name their button.** Sending a message is **Send**, placing a
  repeater **Place it** and starting a comparison **Run both**, not Next.
- **"Download failed" goes when it is tried again.** It stayed across the window
  after the download had landed and the run had started.
- **A proxy that refuses in its own words is named as the proxy.** The window
  showed the request's address and the bare status instead.
- **A submenu stays open while the mouse is on its way to it.** Cutting across
  the next line shut it.
- **Arrangements are in the Window menu.** Keep the one on screen from any mode,
  and go to a kept one from there. Docking comes back with it: one kept with
  panels docked and gone to with docking off left every panel where it was.
- **File, Save a copy…** writes the network to a file anywhere on the computer,
  to send to somebody or keep with your code. The network stays open as it was.
- **A check made in the window works in a pipeline.** `meshbench test` knew only
  four kinds of check, by other names, so one made under Schedule and checks and
  saved failed there as an unknown assertion. Both now ask the same judge.
  `delivered` counts the nodes that heard something in both; `meshbench test`
  used to count deliveries, so a floor higher than the number of nodes needs
  lowering.
- **`meshbench test` repeats what is scheduled to repeat.** A message sent every
  minute went out once unless something else was scheduled after it.
- **`meshbench test` no longer says PASS when it checked nothing.** It says
  NOTHING CHECKED, and still exits 0.
- **A copied history does what you did, when you did it.** History's Copy as a
  script made every call at once: messages sent minutes apart all went in the
  first instant, and three runs became one. The script now waits for firmware,
  sends each message at its own moment and runs for as long as you did.
- **Going back to a checkpoint stays on the same network.** It took the
  checkpoint's name instead, so its tab was renamed, its checkpoints were listed
  as another network's, and the same moment could not be gone back to twice.
- **A traffic generator with no recorded day says to choose one.** Its **Play
  the day** button could be pressed and sent nothing.
- **Signal readings in Wireshark are in dB and dBm.** The packet list showed
  12.8 dB as 128. A filter is now `msim.snr < 0`, not a number ten times it,
  and a recording's From and Received by columns give the node numbers rather
  than being blank.
- An nRF52 board asked to restart into its bootloader, or to reboot, no longer
  hangs now and then: the emulator kept the interrupt mask the old program had
  set, and the bootloader stopped at its first call (Renode
  `meshbench-20261227-f3f5fcd`)
- A board given a new bootloader over Bluetooth says it has no firmware and what to
  do about it, rather than that it started a new build (`needs_firmware` in
  `bluetooth.state`)
- An ESP32 board is told its Bluetooth is encrypted after its own key is
  acknowledged, never before
- **Previous** and **Next** in the Packet view step to the packet beside the open one,
  and say so when there is none
- An open packet that is a relay's copy says who it was relaying, and names the
  message's own sender under **Sent by**
- A row opened in the Timeline counts what the node sent and heard, rather than 0
- A board's Bluetooth card gives one time left for an update, and its text the
  width of the panel
- A build chosen while a board is still starting is the one it ends up running.
  The board stayed on the build before it, and MeshBench named the new one
- **Computer, over a serial port** says which port it opened, as the network one
  says its address
- A companion offered to an app on the network or a serial port stays offered.
  Sending from another companion on the Breadboard, or looking at its Messages,
  took the port back while the app was between connections
- **Open web page** on a board's own Wi-Fi opens the page the board says it
  serves. After `start ota` it opened a repeater's greeting, which has no link to
  the update page
- A program built for a Linux board imports on Windows and macOS. The import
  table turned it away as a program for Linux, though both run one in the Linux
  virtual machine, and it now arrives with **Linux program** ticked
- **Go back to** on the Breadboard keeps the build it went back to. The part's
  **Build** still named the one that crashed, and the next change to the bench put
  that back on the board
- A node given another build while the run plays goes on hearing the mesh. It could
  send and answer its console, and was never offered another message
- Values typed for an experiment's setting stay as typed. The defaults came back
  over them every few seconds
- Starting an experiment says the seeds may agree only where one companion sends.
  It said so for every one, and then the seeds differed
- An experiment's verdict leads with how far the message got, where the arms
  differ on it. It gave whichever figure moved most, so a setting that reached a
  third more of the mesh was reported as a rise in redundant relays. It also
  counts a difference that holds seed by seed, as the line under it does
- **Auto-reload on change** restarts the nodes on the map and on the
  Breadboard. Whichever took the new build first could leave the other's on the
  old one
- A build imported, deleted or fetched in **Settings > Firmware** is in the
  Breadboard's **Build** list straight away, not only after the window is opened
  again
- An empty network opens over the place it was started for, not the whole country
- The first node placed on an empty map had no firmware, so Play was refused
- **Advert** on a companion was refused until something connected to it
- Messages that reached a companion with no phone on it were not shown when one
  connected
- A companion's **Messages** stayed empty after adding a node, a replay or a reset,
  because the chat was still connected to the node as it was before
- **Last send** and the packet view name the nodes no copy of a message reached,
  where the list said nobody had missed it
- **Get the hills** on a coverage map downloads the ground missing under it and
  draws it again. **Use the real hills** did nothing there
- **Height** in a node's Antenna group raises or lowers the antenna
  (`height_m` in `nodes.antenna`). It could be set only when placing the node
- **Aim at** in a node's Antenna group picks the node to turn towards, and the
  group follows an undo or a script that changes the antenna
- Downloading the hills measures the links again over them, as its button says
- Downloaded buildings are listed by source, date and whether they are for this
  area, not by a folder name; places found for a study area say where they are
- An instrument added to a breadboard lands in the nearest clear spot in view, and
  no longer on top of a node
- The data recorder keeps every channel from the start, so one ticked later, or a
  preset chosen later, shows the whole run and not only what came after
- Start-up lines are typed again after a run is reset while a board was still
  coming up, rather than stopping with "no firmware running"
- Play no longer gives up with "already running in another MeshBench window"
  when the bench was changed while a board was still starting
- A build chosen while a bench is still being put together is no longer reported
  as a failed firmware change
- Compare two firmwares offers the latest two releases together when they are
  not downloaded yet, rather than one build for both repeaters
- A node's year on solar runs at the current its run measured, says in a
  sentence whether it lasts, and runs again when the battery or panel changes
- **Weak points** (Network, and Explain) lists the repeaters whose loss would
  cut other nodes off, worst first, and shows which on the map
- The study area is outlined on the map, its name brings it all into view, and
  how far around it still counts is set beside it
- Moving a node measures its links again by itself, as every other change does
- One node's coverage is drawn again when the node is moved, raised or re-aimed
- **Count the buildings**, beside the answer in Will a repeater here work? and in
  Coverage. It fetches the houses around the nodes, or leaves them out again
- Turning buildings on or off measures the links and draws the coverage again.
  The map kept the answers from before until something else changed
- Removing a node takes its coverage off the map with it
- After a planning question, **Get the hills** draws that question again, not a
  map of reach
- Coverage says how much of the ground is reached as a percentage, not a count
  of cells (`gap_pct` and `single_point_pct` in `coverage.totals`)
- An experiment's verdict compares with the first build chosen, not the first by
  name, and holds each figure to how much its own runs vary. It could call a
  change real while the line beside it said luck
- **Correct** in Against the real network could be pressed twice and add the same
  difference twice. The comparison now follows the corrected links by itself
- Keys typed at a question no longer act on the window behind it
- Reading nodes from a Beacon server asked for its web page rather than its API
- A selection stays on its node when nodes before it are taken away

- **A serial port for a node opens on a Mac.** It was refused with
  "inappropriate ioctl for device".
- **A board that restarts keeps its boot lines.** It could print them before
  MeshBench was listening, most often on a Mac, and Output stayed empty.
- **Rates start again when a board restarts**, rather than going below nothing.
- **"Did not start" goes once the node is running**, rather than staying until
  it is closed.
- **The Packet panel says "Nothing sent yet"** when nothing has been, rather
  than showing a packet from nobody.
- **History holds what was done**, without the window's own reads of the
  scores, the firmware shelf and the wiring setting, and Help names it as what
  it is instead of "What is new".
- **Connected now follows the app that is connected.** A node's Connect
  controls read who was attached once, when they were opened, so a phone that
  connected afterwards still read as "no phone connected yet" and there was no
  Drop them button. They ask again for as long as they are open
- **The Firmware page knows a node's connection.** A node running a companion
  build for Bluetooth was listed as "Not on this computer, and nobody publishes
  it" with the build downloaded and running. Builds are matched by how they
  connect, and each row says which it is
- **A node's Board row names the board it is emulating**, not the one it was
  given before
- **Starting an nRF52 board no longer makes Windows ask about Renode.** The
  board's console listened on every address the computer has; it now listens on
  this computer only, which also keeps its command line off the network
- A yagi given only a gain answered a beamwidth and a front-to-back of nought
  while it was worked out with 50 degrees and 20 dB. `node.antenna` answers
  those
- **A node dragged on the map no longer spoils the network it came from.** The
  links measured from the new place were kept on disk as the links of the
  layout before the move, so opening that network again, in any later session,
  ran it on them: a repeater with a clear 29 dB path could be out of reach.
  Measurements kept by earlier builds are measured again, once.
- **Terrain downloaded after a network was measured counts.** A pair refused
  because its ground had not arrived stayed refused, through Recompute and
  through switching downloads on.
- **Updating or removing an emulator a board is running from leaves it whole.**
  On Windows it was deleted file by file until one was refused, and the reason
  was a path and "Access is denied". It now stays as it was and says to stop
  the boards that use it.
- **Comparing two builds from Guided no longer says "Pick a test"** where there
  is nothing to pick: the step shows what will be run.
- **Keeping a copy of the manual with no network says the computer is offline**
  rather than what the socket answered.
- **The question about missing downloads stays open if a check on them fails.**
  It read a check with no answer as nothing missing, and started the run.
- **A build is called the newest only once its publisher has been asked.** On a
  new computer the one build there was read "The newest release" beside "Not
  checked yet". It now says it has not been checked, and Guided's **Get another
  release** looks for the others as it opens the page.
- **Builds of MeshCore's branches that are there to download are listed under
  MeshCore.** Somebody with no build of their own was shown "Your own builds".
- **A board put on a playing bench in a fresh install starts by itself.** The bench
  offers its image, then its emulator and radio stack, and starts it, while the
  parts already running carry on. The clock used to stop, and the emulator was
  never offered. A board put down while the list of builds is still being read
  waits for it instead of becoming an ordinary node.
- **Connecting to a board in a paused run says the run is paused**, with Play
  beside it, rather than waiting without a word or blaming the firmware.
- **An emulator a board is running on cannot be removed from under it on Windows.**
  It was moved aside, half deleted, and answered with the name of a library. It is
  left whole, and the answer says to stop the boards that use it.
- **ZephCore's ESP32 boards start on Windows.** The emulator worked out the
  board's slow clock in 32 bits there, a dozen times too short, and firmware that
  waits by it waited for ever.
- **ZephCore on a XIAO ESP32-S3 can use its radio.** Its build is for the
  Wio-SX1262 kit and was offered for the plain XIAO S3, whose radio is wired to
  other pins: it started, and neither sent nor heard a message.
- **A slow computer gets to use a board's Bluetooth.** Connecting waited by the
  clock on the wall, so a computer that emulates a board at an eighth of its pace
  gave up before the board's radio was up. It waits in the board's own time.
- **A network opens with nothing left over from the last one.** The clock, the
  timeline, the scoreboard and coverage stayed on screen until play was pressed.
- **An nRF52 build whose first wait is one tick starts.** The emulated clock
  gave no ticks until the first long sleep, so such a build stopped for good
  before it had said anything.
- **Half a download is no longer listed as a build.**
- **The download notice names things plainly:** a repeater rather than
  simple_repeater, the radio chip rather than virtual-sx1262.
- **The board shelf tells an unread list from an empty one.** With no internet, or
  GitHub refusing, it said no board had a build; it now says the list has not
  been read, and opening it asks again.
- **Licences names everything that ships.** Wails, MapLibre, Svelte, OpenFreeMap
  and the libraries used only on Windows or macOS were missing from the list.
- **A phone connected over Bluetooth to MeshBench on Windows is heard.** It could
  find a node and connect, but nothing it sent reached the node.
- **Bluetooth switched off in Windows no longer closes MeshBench.** Offering a
  node to a phone then crashed it. It says Bluetooth is off, how to turn it on,
  and that Wi-Fi works instead; and it asks each time, so Bluetooth switched
  off later is noticed too.
- **Serving a node on a port another program has on this computer is refused
  on macOS and Windows too.** Both let two listeners share it, and an app here
  then reached the other program. A node whose firmware is not running is no
  longer reported as a port that is not free.
- **A node already running in another MeshBench window is said to be**, with
  what to do about it, in place of the path of its folder.
- **A Bluetooth connection lost to a board stopping or restarting says that**,
  and to connect again, in place of "the board's air is closed".
- **An emulated nRF52 board running a Bluetooth companion no longer restarts by
  itself after a few minutes.** A timer that fired at the moment the processor
  went to sleep was handled late, and Nordic's radio software resets the chip
  when that happens to it. Needs the new Renode, offered under Resources.
- A board's power is averaged from when it started, not from when its power was first looked at
- A comparison offers only builds that are on this computer. On a new installation it said
  there was one, where there were none, and offered no way to get two
- Going back to the start lets go of the run before it. Its whole record stayed in memory
  until the next Play
- A long run needs less memory: the record of who heard what takes about 60% less, for
  the same answers
- Run and Export on an experiment's setup page keep their size, where the note beside them
  squashed one and pushed the other off the panel
- The licences page says that the Nordic SoftDevice is downloaded on request, where it
  said MeshBench never does, and credits Zig
- `project.open` and `-fixture` open a network of your own by the name it was saved
  under, as they do a shipped one
- Changing the build of a running board no longer reports it as having stopped
  answering, and the new build is no longer left out of the run when that happened
- A node on the Breadboard has its own Linux wiring, kept with a saved board; the
  control was looking for the node on the Field map and never appeared
- A node placed on the map takes its neighbours' build and no longer one
  neighbour's own Linux wiring with it
- A node on the Breadboard offers a build of your own whatever it is called; only
  ones with "repeater" or "companion" in the name were listed
- The Breadboard offers every board there is a build for: where a node was set to
  a build not on disk, it stopped looking before the published list had arrived
- Set up says before an experiment is run when an emulated board means its runs
  could not be compared, and names the board (`experiment.state` answers it too)
- Offering a second node over this computer's Bluetooth names the node that has
  it, where on Windows it gave the computer's own name
- Every window carries the MeshBench icon and, on Windows, a dark title bar
- A board whose emulator was closed from outside is no longer explained by
  whatever routine line the emulator had logged last
- On Windows the window prints to the terminal it was started from, so
  `meshbench3 -version` answers, and a crash started from the Start menu is
  written to `meshbench-error.log` in MeshBench's cache folder
- A build of your own called `dev` or `main` is the one that runs. MeshBench
  looked for the published build of that name first, and ran it or stopped there
- Testing a branch says how many nodes are running on it only once they are
- `node.regions` reads what a repeater answers. It never recognised the answer
  as a console writes it, and blamed the firmware
- A reset no longer leaves every node said to be running
- Two node windows each keep their own console; the second emptied the first
- Typing in a command's form is kept while the network changes
- A region named after the study area, and sending under it, reach the nodes
- A drag let go in the wrong place, or with Escape pressed, puts the thing
  back: a part from the shelf, a part on the bench, a node on the map. Only the
  left button drags, a click with Move no longer shifts a node, and a node lands
  where it is put however it was held
- The map zooms and moves with the pointer over a node or a link
- The shelf works from the keyboard
- In a small window, or with coverage drawn, the map's buttons and notes no
  longer lie over each other, and menus stay inside the window
- Boards added to the bench keep clear of each other, and a bench made smaller
  still shows every part
- A window that reloads keeps the tab of an unsaved breadboard
- An emulated ESP32 board is no longer told to fetch a bootloader it does not
  use, and `node.bootloader` refuses one as it says
- `board.screenshot` puts its picture in place whole, so a window reading it
  never meets half of one
- `board.press` checks the pin of a board chosen on the breadboard, as it did
  for one the network names
- The **Debugger** switch on a node's Device page works on a native node, where it
  was always refused, and goes back when the session says no; on a Mac the
  command it gives is `lldb`
- **Watch live in Wireshark**, on a computer without Wireshark, says what it is
  and offers to record to a file instead
- A downloaded emulator is noted with its release, and an older copy than this
  build expects is said to be one, with **Update** beside it on Resources and an
  offer when a run would use it (`outdated` and `installed` in `resource.list`,
  `update` in `run.needs`). It was listed as the newest whatever it was, so
  updating MeshBench left the old emulator behind
- Typed commands are answered on the LilyGo T3S3 and T-Beam 1W, the Station G3,
  the Heltec Wireless Tracker, Tracker V2, E213, E290 and Wireless Paper, and
  the XIAO S3 boards. Their firmware talks on the chip's USB port, by one of two
  controllers, and each was listened to on another wire or had no such
  controller
- Firmware started by MCUboot runs on an ESP32-S3 board that has PSRAM. The
  flash and the PSRAM both answered the first read, so no image was found
- MeshCore 1.19.0 starts on the T-Beam 1W, which reads a temperature sensor on
  the chip's second analogue converter before its radio
- The LilyGo T3S3 has the 2 MB of PSRAM its chip carries, not 8
- An emulated nRF52's SPI controllers raise their interrupts, and its I2C, SPI
  and analogue blocks take the registers Nordic's own drivers write. A firmware
  that sleeps through a transfer reached its radio once and never again
- The XIAO nRF52840 has the 2 MB flash chip Seeed fits to it
- A node's settings wait until an emulated ESP32 echoes what is typed. Typed
  while it was still starting, they could hang a firmware that takes the serial
  port by interrupt
- A crash reported by Zephyr is counted and named as Espressif's is, with its
  one-press fix, and the fix types the node's settings again afterwards
- A node changed to another board no longer keeps the last board's bootloader,
  and a board left without firmware by an update that stopped part way says so
- A build that nodes are running can be downloaded again
- **Two messages with the same words are two messages in a fast run.** Each was
  stamped from the computer's clock, so two sent within one of its seconds were
  the same message, and every repeater dropped the second as already heard.
  They are stamped from the run's clock, which also makes a run repeat exactly.
- **A companion reached over Bluetooth takes what it is sent.** Everything
  after the opening went to the board's serial port, where a Bluetooth build
  has no companion. Commands go over the link, each after the last is answered.
- What went wrong is said in a strip along the foot of the window, which covers
  nothing. Stopping an experiment no longer reports its nodes as failed, and
  messages about a network's nodes go when another network is opened.
- A new experiment starts at none finished, and sending a message while one is
  running says so, with a button to stop it.
- Opening another network ends an experiment that was running on the last one.
- **Watch a message travel** waits for the firmware after a network is opened
  again, and a comparison counts the runs that have finished.
- A companion on 62.5 kHz is no longer read as 62, nor moved to it when another
  of its radio settings is changed. Taking up what a node says about its radio
  (`node.radio_adopt`) keeps the coding rate right.
- On the breadboard, clicking a link's label picks that link, not one crossing
  under it. An observer is shown as listening rather than not started.
- A node whose program ends while the run is paused shows as stopped at once,
  and starting the firmware starts it again.
- A background map that cannot be reached says so, with **Try again**, and
  coverage is drawn over plain ground meanwhile.
- What a study says when the ground is not down yet is in plain words.
- A site that refuses a download is named, with what it said and when it is
  worth asking again; so is a proxy that will not let it through.
- Changing a node's build while the mesh starts no longer says it failed when the node is up on that build.
- A saved recorder chart shows its first unit whole.
- **Copy as a script** in History writes calls that run again, and leaves out what only reads.
- **Find routes** uses the links the map draws, so it no longer plans a route over nodes with no link between them, or through a companion.
- **Find routes** says why the first is best and where each new mast would stand, and puts a repeater there.
- When a build cannot be downloaded, the notice offers one that is already here.
- **Run the year** on a map node fetches the measured sunshine for its place.
- A companion's **Scope** takes any region, and shows the one it has.
- A branch that does not build says which line of which file stopped it.
- A region named without its `#` is recognised in a message's scope, as MeshCore
  itself treats the two as one.
- **Heard, did not relay** says why for each node, where it is known: the kind of
  node it is, a set route, or a region it is not in (`packet.journey`,
  `not_relayed_why`).
- **A year on solar** is on for everybody. The light on a panel is checked month
  by month against PVGIS, the European Commission's solar service: a panel
  tilted south read up to a third low in midwinter, and now agrees within 8%.
  The average months used before a real year has come down gave half the winter
  light and half as much again in summer, and are now that service's record.
  `energy.enable` and `MESHBENCH_ENERGY` are gone, with nothing left to switch.
- Saving never writes one network over another that a script had closed.
- The RAK3112 has its 8 MB of RAM. Meshtastic's build for it stopped at start
  and restarted for ever.
- Firmware comes back after a node is placed, deleted or changed, and after
  going back to a checkpoint. A node whose program has died reads as stopped,
  and starts again.
- USB is plugged in on Linux without the `usbip` package.
- The Mac application asks for Bluetooth rather than closing. The Linux virtual
  machine ends when MeshBench does, however it ends.
- The Linux virtual machine boots the agent of the MeshBench that starts it. It
  went on booting the one from whichever MeshBench had fetched the image.
- The deb asks for every library the window needs, and an AppImage reads a path
  from the folder it was started in.
- A settings file that cannot be read is kept beside the new one, and said.
- The emulated nRF52840 reads as an nRF52840 (FICR part code 8, revision 2).
  It read as an unknown part, so a SoftDevice treated it as a chip without
  USB, never cleared the POWER USB events, and a bootloader that enabled their
  interrupt spent its life in that handler. Nordic's secure bootloader's USB
  now enumerates, and its serial DFU answers over the bench's USB device.
- The emulated CryptoCell gives its identity and SRAM window and runs its
  RNG's DMA, which Nordic's bootloader library and MeshCore's init need; its
  subtraction carry means "nothing borrowed", as Arm's runtime reads it; and
  its multiply-accumulate reads its addend as wide as its other operands.
  Every P-256 signature check failed before.
- A bootloader the MBR copies into place is kept with the board, not only one
  that changed the settings page.
- A pinned build boots behind Nordic's Secure Bootloader. The build is laid
  in flash as a programmer would lay it, and the bootloader is given the
  record `nrfutil settings generate` writes beside it - the application's size
  and CRC, built on the record the board already holds - where it was given an
  Adafruit bootloader's, which it cannot read, and so waited in DFU mode. A
  bootloader that does not name itself is told apart by its code alone, not by
  the records above it, which change with every update.
- An update over Bluetooth to a bootloader built on Nordic's SDK 11, such as
  the Heltec T114's own, asks for a receipt every eight packets, which is what
  its transport can hold. At ten, a bootloader that takes its time over each
  packet ran out of room part way and answered 10 03 06.
- Flash written one word at a time, as the MBR and a bootloader without its
  SoftDevice write it, runs at speed. Each write window compared and kept the
  whole megabyte, so copying a bootloader into place took longer than a
  board's start is allowed and the node was declared failed part way.
- A Bluetooth link survives an advert that arrives late, and the bench waits
  for the board's reset before it connects to the bootloader.
- POWER's EVENTS_POFWARN reads as zero rather than as a warning per read.
- **nRF52 firmware written in Rust with embassy now runs on the emulated
  boards** (mesh-rs on the SenseCAP Solar P1, XIAO nRF52840 and Heltec T114).
  Six gaps in the Renode models, none of which MeshCore's Arduino builds reach:
  - RTC1 has the part's four compare channels and an overflow event, which
    embassy-nrf's clock counts from; its timers never fired.
  - GPIO LATCH and DETECTMODE are modelled, so a wait on a pin through GPIOTE's
    PORT event finds the pin that fired (it waited for ever on the radio's
    BUSY line).
  - The CryptoCell's random number generator, which mesh-rs takes its boot
    entropy from and panics without.
  - The CryptoCell's CLK_STATUS reports the clocks that are enabled.
  - A modular PKA operation reads its operands at its own length plus the
    engine's 64 extra bits, never past the register. Read at the next entry in
    the size table, which mesh-rs leaves unset, the operand was one word, and
    every Ed25519 key it made came from 32 bits of its scalar.
  - The USB device controller's SHORTS register, which embassy-usb ends every
    control transfer through; enumeration stopped at the first descriptor.
- **An emulated nRF52 keeps all of its flash above the application across a
  restart**, not only MeshCore's 28 kB filesystem. A firmware that stores
  elsewhere (mesh-rs keeps a 256 kB store at `0xB3000`) found its format
  marker kept and its data gone, and reported its storage corrupt. A node's
  files kept by an earlier build of MeshBench load where they always did.
- **A node whose console carries binary log records is typed at in frames.**
  mesh-rs logs defmt records on its USB port and takes its command line only
  as companion frames, so every command, provisioning line and probe sent to
  it as text was dropped. MeshBench recognises such a console from what the
  node says, sends each command line as a `CMD_RUN_CLI_COMMAND` frame, and
  shows the log and the answers as text, with a line in the console saying
  so.
- **An emulated ESP32 or ESP32-S3 starts with its floating point unit on**, as
  the real chips evidently do. Builds that use it while starting, some forks' and every
  ZephCore companion for boards with native USB among them, stopped there and
  restarted for ever. The build setting and environment variable that turned it
  on by hand (`coproc_at_reset`, `MESHBENCH_QEMU_COPROC_AT_RESET`) are gone.
- **An nRF52 board running Zephyr keeps time.** Clearing the chip's real-time
  counter was reported as the counter wrapping round, so Zephyr's clock jumped
  days ahead and nothing it had scheduled was sent.
- **The original ESP32 boards run Zephyr.** They read as a revision 0 chip,
  which newer firmware refuses to start on, and now read as revision 3; a
  radio is reached from either of the chip's SPI controllers; and Bluetooth
  starts again after the firmware restarts itself.
- **A board that plays a sound carries on.** The ESP32-S3's sound hardware was
  missing, so firmware that plays a tune as it starts, Meshtastic on the T-Deck
  among it, waited for ever for the first note to finish. The sound goes
  nowhere, and a microphone hears silence.
- **Bluetooth runs on ESP32 firmware built on arduino-esp32 3.3**, which
  Meshtastic 2.8 uses. The T-Beam's build stopped a few seconds in without it.
- **Firmware whose bootloader writes to flash starts first time on ESP32.** The
  flash chip kept saying a write was allowed after one had finished, so the
  application failed its own check and restarted once on every fresh board.
- The screen lights on ESP32 firmware written in Rust, `mesh-rs` among it. The
  I2C bus never reported that the screen had answered.
- A download tried again, or both SoftDevices fetched in one session, no longer
  leaves a job that never finishes.
- A Play that fails while the mesh is coming up leaves its reason on screen
  until it is closed, rather than for three seconds.
- The question asked when a build is missing carries on by itself once the build
  has arrived. Starting one node no longer holds everything else up while it
  downloads: it says the build is not here yet.
- Serving a node over this computer's Bluetooth says, on Linux, whether
  Bluetooth is off, missing, or its service stopped, and what to do. It works
  again after the service restarts.
- A companion on Bluetooth is known by what the board advertises, so the card
  offers a PIN for ZephCore's builds, whose name does not say Bluetooth. A
  build with Bluetooth and no MeshCore companion says so.
- **The T-Beam is the V1.2**, with the AXP2101 power chip. Firmware written for
  that board alone found no power chip it knew and left the radio off.
- A name two contacts share means the one heard last. A node that was wiped or
  given another build keeps its name and gets a new key, and a login or a
  message went to the old one, where nobody answers.
- Building MeshCore from source no longer leaves its output in the temporary
  folder.
- The nodes table can be used from the keyboard, and every control has a name a
  screen reader can say.
- A node given another application's firmware becomes that kind of node. A
  companion put on a repeater build was still sent the phone's messages, and
  its console answered nothing.
- `nodes.scores` says who has been busiest over the last stretch of a run,
  `sweep.results` gives a sweep's averages and spread, and `experiment.results`
  gives its verdict. Only the window had them, and it worked them out itself.
- An experiment's results say what it found once it finishes, and what is wrong
  with the numbers when something is: a run that failed, or arms that cannot be
  compared. Two seeds of three is no longer called likely real.
- Reset works on a blank board.
- The coverage map charges the clutter loss every link and run is charged. It
  left it out, 25 dB by default, and painted service over ground the network
  does not reach. `meshbench link` and `meshbench coverage` take it as
  `-excess`.
- With buildings loaded, the Link view, a planned route to a new mast, the
  gaps and redundancy maps and every experiment count them, as the run does.
  Experiments use the radio realism settings too.
- The Packet view no longer counts the sender among the nodes its message
  reached.
- Save keeps the whole study. It kept only the nodes, so the scheduled
  messages, checks, study area, seed and calibration were gone when the
  network was opened again, and nothing said so. Changing any of them now
  counts as unsaved.
- `meshbench test` and `meshbench serve` run a file at the clutter loss the
  window gives it. They ran it with none, so one file's checks could pass in
  one and fail in the other.
- The load sweep runs every node's real firmware. It ran none, so nothing was
  relayed and it reported the messages offered as what the mesh had carried.
- An experiment on a network with no emulated board runs as fast as the
  computer can, about twelve times faster on 58 nodes, and one seed gives the
  same numbers every time.
- A command typed at a Linux build is answered once. It was followed by an
  empty line, answered with "Unknown command".
- **A board that keeps restarting without printing why is said to**, on its
  Overview and in `nodes.stats`. It used to read as running.

- **On Windows, starting MeshBench or a node opens no terminal window.** The
  emulators, the firmware and the tools behind them each opened one.
- **Emulated boards start on Windows.** An ESP32 board with Wi-Fi stopped at
  once, Renode could not be unpacked, and a half-unpacked one counted as
  installed, so an nRF52 board waited out its start on it. A tool is now put in
  place whole or not at all, and a failed emulator says why.
- **Virtual USB on Windows works with each chip's own driver**: the CP2102 on a
  Heltec V3 and the CH9102 on a T-Beam as well as a board's own port. The panel
  names the COM port the browser lists, and a board can be unplugged and plugged
  back in. A blank T-Beam answers a web flasher and can be kept.
- **Emulators end with MeshBench, however it ends**, on Windows and macOS as on
  Linux. One that crashed left them running.
- **Changing the network during a coverage study no longer stops MeshBench**, and
  a study that fails ends rather than staying at the last percentage.
- **A network that was partly running brings back what was up after a change.** It
  paused instead, and every node had to be started again.
- **A build that is running can be taken again on Windows.** Windows does not
  replace a running program, so Auto-reload never did anything there and said
  nothing. A watched build that still cannot be taken is now said.
- **A phone is given the address it can reach.** On a computer with a VPN the
  Connect tab showed the VPN's, and over Wi-Fi it could show `[::]`.
- **A board dropped on a bench that is playing offers what it is missing**, and
  starts by itself once that has landed. It failed with a line of internal names.
- **A board that is slow to start no longer stops the clock and the window.**
  `node.start` takes `wait`: false answers at once, and a start that fails is
  a warning.
- A start that fails gives its reason alone: "this board runs on SoftDevice
  s140 v6.1.1, which has not been fetched", without the names of the parts it
  came through
- `schedule.add` refuses a send with no command, and a word a companion has no
  command for. Both were taken, and failed each time they came round
- A board put on the bench shows its card and boot settings at once. It took
  being picked twice, and a message said there was no such node
- Opening MeshBench on a Breadboard alone shows it, rather than an empty map that
  said it was opening the network
- **Emulated boards start for an account whose name has a space or an accent in
  it.** A space stopped every nRF52 board, on any system, and on Windows an
  accent or another script stopped the ESP32 boards and the Linux VM as well
- On Windows a chip model fetched from Resources is used. It was never found, so
  only the copy that came with the installer worked
- On a Mac the menus and the search box name shortcuts with ⌘, as the keys are
  there. They said Ctrl
- The boards' list stops saying **Needs Renode first** once Renode is there, and
  the line is no longer cut off

### Known limits
- The phone side of Bluetooth advertising is still open in
  `cmd/meshbench3/PLATFORM-TESTS.md`. macOS cannot attach a USB/IP device.
- An emulated board runs on one processor core. On a laptop an ESP32-S3 in step
  can reach a tenth of real speed, and an update over Bluetooth to an nRF52
  board then takes about 20 minutes.

### Fixed

- On Windows, a new bench made straight after another could be left with one
  of its parts in the run and all of them drawn, and Play then named the rest
  as missing. A stopped node's logs stayed open, so a part of the same name
  could not have its old storage cleared. They are closed as the node stops,
  and a drawing the run refuses part-way is sent again.
- **A native node is started on its own radio.** It was started on the run's
  settings while the engine timed its transmissions by the node's, so a node
  set apart from the run gave up on each send before the engine said it had
  finished, and counted none as sent.
- **The Mac download opens on macOS 13 and 14.** It said it did, and its
  command-line half needed macOS 15.
- **nRF52 boards start from the Windows installer.** It left out a file Renode
  needs to find the rest of its own, so a RAK4631 never came up. The zip had it.

## [0.5.0] - 2026-12-11

The Seeed SenseCAP Solar P1 under emulation, with its QSPI flash and the
CryptoCell, so an nRF52 OTA update stages, applies and reboots; measured links
pinned in a fixture; `serve` in step with the wall clock; each frame's real
signal on emulated and native nodes, so a trace reads the links it crossed;
and the chip model at virtual-sx1262 v1.6.0.

### Added
- **A fixture can pin a measured path loss on a pair of nodes.** `links` names
  two nodes and the loss between them, `{"a": "Pole", "b": "West Lomond",
  "loss_db": 145, "note": "status last_snr, 20 samples"}`, and that pair runs on
  the figure instead of the terrain model, excess loss included. `serve`,
  `test`, the workbench, experiments and sweeps all honour it, and a pin naming
  a node the fixture lacks is refused when the file is opened.
- **The Link panel pins a measured link.** Cut through two nodes and the panel
  offers a measured path loss and where it came from; **pin** runs the pair on
  it and redraws the margins, and a pinned pair shows the measured figure beside
  the model's with **unpin** to put it back. The `link.pin` and `link.unpin`
  verbs do the same from a script, and a save writes the pins into the file.
- **The Seeed SenseCAP Solar P1 (`SenseCap_Solar`) runs under emulation.** Its
  published repeater-v1.17.0 image passes every column of the board probe, and
  the Board view lists its 2 MB QSPI flash in a new Storage row.
- **The nRF52840's QSPI controller and an external NOR flash chip.** An OTA build
  stages an update there and Stage0 copies it inward at the next boot by
  bit-banging the same pins; both paths reach one modelled chip, kept between
  runs of the same build.
- **The CryptoCell's hash and AES engines.** MeshCore v1.17 hashes and encrypts
  on the CC310, and the model had only its public-key unit: an nRF52 repeater
  booted and relayed but never answered a login. SHA-1, SHA-256, HMAC and AES
  ECB, CBC and CTR are modelled; `MESHBENCH_CC_TRACE` writes each operation to
  a file for checking against a known answer.
- **A node's chip is told when each frame it can hear starts**, not only when
  it ends, so a native node on virtual-sx1262 ABI 1.9 lands frames in its
  buffer as they arrive. A firmware that reads its radio late then finds the
  next frame's header behind the last one, as on silicon. Nodes that do not
  say they take it receive each frame whole, as before.

- **An emulated board says when its firmware's clock falls behind.** A Renode
  board running free ticks its radio on the engine's time and its CPU on the
  emulator's, which a busy host holds back: two SenseCAP Solar boards measured
  at 42-53% of the engine's time, so every relay delay, retry and timeout the
  firmware set took twice as long on the air, and a two-hop route looked deaf.
  The node window's Radio tab now has a "firmware clock" row - in lockstep,
  keeping up, or behind and marked - and `nodes.stats` carries
  `firmware_clock` (`lockstep`, `ratio`, `behind`). The fix for an affected run
  is `MESHBENCH_RENODE_LOCKSTEP=1`, which held both boards to engine time.

### Changed

- **The chip model is virtual-sx1262 v1.6.0 (ABI 1.9)**, which lands an
  announced frame in the buffer as it arrives. The Renode peripheral accepts
  it; its struct layouts are unchanged, and emulated boards do not take frame
  starts yet, so they receive each frame whole as before.
- **A fixture with pinned links is format 2.** Builds before this one refuse
  it, because they would drop the links without a word. A fixture without
  links is still written as format 1, so older builds keep opening it.
- **`serve` keeps simulated time in step with the wall clock** and plays the
  fixture's sends. A client's timeouts are wall-clock, so a mesh stepped as
  fast as the engine could made every timing a client measured a property of
  the machine. `-speed` sets simulated seconds per wall second; `-speed 0` is
  the old unpaced behaviour. A fixture that schedules sends at the served
  companion is refused.

### Fixed

- **`meshbench dev` builds a checkout against the RadioLib it pins.** A fork
  pinning a newer RadioLib than meshcore-native vendors failed inside the host
  variant; the pinned version (a release or a git commit) is now fetched once
  into the cache and used. `MESHCORE_RADIOLIB` points at a checkout instead.
- **An emulated nRF52 board comes back from a reboot the firmware asks for**
  (`reboot`, a watchdog, an OTA apply). Renode ran no reset macro, so the core
  stayed where it stopped; and the clock, SAADC, TWIM and temperature models
  kept an enabled interrupt through the reset, which fired before the driver
  had installed a handler and hard-faulted the boot. The macro also holds the
  board's idle-high inputs again, so a button does not read as held.
- **Emulated nRF52 flash programs as the part does:** a write only clears
  bits, so ones written over programmed bytes leave them. The bus replaced
  the whole word, which corrupted any record packed next to another (Stage0's
  OTA journal lost its job record, halted, and waited for the watchdog). The
  NVMC model applies the rule over each write window.
- **An emulated node whose serial socket takes more than ten seconds to appear
  is still reached.** Several Renode machines starting at once on a busy host
  can take that long, and the link used to give up for good: the node ran
  deaf, or provisioning stopped `serve` before the run began. It now waits
  up to two minutes.
- **An emulated or native node reads the RSSI and SNR the engine gave each frame
  it receives.** Before, every frame read the chip's defaults, so a trace or any
  firmware that ranks links by SNR saw every link at 0 dB. Needs a native build
  from meshcore-native with the matching bridge change; older ones are sent
  nothing new.
- **`link.pin` and `link.unpin` say which fields they need.** The reference
  listed both node names and `loss_db` as optional, though a call without them
  is refused.

## [0.4.1] - 2026-10-30

Custom firmware on ESP32-S3 boards: a Heltec V4's console answers, and a
node that decrypts no longer hangs the emulator.

### Changed

- **Every node window shows its own console.** A window on one node said
  another "has the console" and showed nothing until typed at; each window now
  follows its own node live, up to twelve at once, and one opened before the
  run fills in when its node boots.

### Fixed

- **A Heltec V4's console answers.** Its MeshCore build puts Serial on the
  ESP32-S3's USB port, and the board was wired to UART0, so typed commands
  went nowhere and nothing after the ROM banner was printed.
- **An ESP32-S3 board that decrypts no longer hangs.** The emulator's DMA
  never answered hardware AES, so a node decrypting a message - a repeater with
  channel filter rules, a companion, a room server - stopped relaying and its
  console went silent. QEMU moves to `sx1262-16`.

## [0.4.0] - 2026-10-30

Driving firmware from outside, and more boards running under emulation. A
script can hand a node's radio one frame, run a command on another node over
the air, or attach a debugger to a running node; a companion can be served
over Bluetooth; and nRF52 boards under Renode keep their flash, light their
lamps, draw the RAK4631's display and can run in lockstep with the engine.
Native nodes now see CRC errors and a busy channel, which the chip model had
hidden from them.

### Added

- **Serve a companion over Bluetooth.** `bench.serve` with `kind` `ble`, or
  **serve BLE** in the companion bench, advertises the node on this machine's
  adapter so a phone app finds it the way it finds a radio. Linux with BlueZ
  only. The node runs its USB build behind it, so this tests a client against
  a simulated mesh, not MeshCore's own BLE transport.
- **A build says whether it takes MeshCore's console commands.** A firmware
  that is not MeshCore is no longer sent provisioning it refuses line by line,
  and an experiment arm that would pin a setting onto one is refused before
  the run rather than producing cells that differ by nothing. `dialect` on
  `firmware.import`, `firmware.update` and `firmware.details`, and a switch
  in the build's window.
- **Renode boards can run in lockstep with the engine.** With
  `MESHBENCH_RENODE_LOCKSTEP=1`, an nRF52 board's CPU and chip advance one
  millisecond of virtual time per millisecond the engine asks for, with the
  machine's random numbers seeded from the node. Console input still arrives
  on the wall clock, so runs with emulated boards are still reported as not
  reproducible; see `docs/shortcomings.md` §3.2a.
- **Debug a node's firmware while the run goes on.** `node.debug`, and
  "Debug this node" on a node's row menu, say how to attach gdb or VS Code to
  a running node. A native node gets its process, binary and whether it has
  symbols, and a breakpoint now holds it rather than getting it marked down:
  the rest of the mesh carries on, and it rejoins when let go. An emulated
  board is restarted with QEMU's or Renode's GDB stub, optionally held at
  reset so boot can be stepped through. See `docs/debugging-firmware.md`.
- **Run a command on another node over the air.** `companion.cli` sends a
  command from a connected companion to a node it is logged in to, as
  MeshCore's remote admin does (`TXT_TYPE_CLI_DATA`). The node's own firmware
  runs it and answers the same way, and `companion.state` lists the answers as
  `cli_replies`. The companion command line has it as `cmd <contact>
  <command>`. A study can now provision a mesh the way an operator does,
  rather than over every node's serial port.
- **The RAK4631's display is drawn under Renode.** Its SSD1306 is on I2C,
  and the TWIM model answered every address with a NACK. The TWIM now carries
  devices registered at an address and moves each transfer's bytes through
  EasyDMA, and a new SSD1306 model sends the controller's memory to the board
  view. An address nobody claims is still a NACK. The published v1.17.1
  repeater draws its own boot screen.
- **An nRF52 board's lamps are watched.** Under Renode each declared lamp's
  output is followed and reported back, so the board view draws it lit or
  unlit and says how many times it changed, and `nodes.stats` carries `lamps`.
  A RAK4631 repeater's two LEDs flash three times at boot. ESP32 boards under
  QEMU still draw lamps as not modelled; that half needs the QEMU fork.
- **Two more boards emulate.** Heltec E290 and Heltec Wireless Tracker V2
  passed the board probe against v1.17.1 (build, boot, radio, transmit,
  receive and flood), so they are offered for emulation.
- **Script input at an instant of simulated time.** `console.type`,
  `console.cli` and the `companion.*` verbs that write to a node take `at_ms`:
  the call is held and runs when the run reaches that instant, so a script
  configuring a mesh while it plays lands every line at the same moment on
  any machine. Without it, a line typed at a playing clock lands wherever the
  clock happens to be when the call arrives, which is how a loaded host
  changed a native run's results. The Python, Go and JavaScript clients' console
  `send` take it too.

### Changed

- **A console command on a paused run says it is waiting for play.** The
  firmware answers `OK - Advert sent` whether or not the clock is running, and
  on a paused run nothing goes on the air until it plays. `console.type` and
  `console.cli` now add a line under the reply saying so, and return it as
  `paused`.
- **The Windows installer asks where to go and says when it has finished.**
  It is built by the WiX toolset again, now on a Windows runner, which is the
  only place WiX can build one: a Destination Folder page with a Change button,
  a completion page, the brand on both, and the install location in Apps and
  Features. Staging stays on Linux, and the tables are read back there before
  the release takes the installers.
- **`sim.state` says when the wall clock decided something.** `reproducible`
  is false, with the reason, once a node-writing verb ran at a playing clock
  without `at_ms`, a client outside the simulation wrote to a served
  companion, or a node was dropped for missing a tick's deadline.

### Fixed

- **The BLE peripheral speaks BLE's framing.** It passed the node's serial
  framing through and split it into 20-byte notifications, where a BLE client
  reads exactly one frame per notification. It also stopped five seconds after
  the node last said anything.
- **A board probe says when GitHub's rate limit stopped it.** Out of
  unauthenticated API allowance, it reported that the firmware catalogue
  could not be reached; it now says the allowance is used up, until when, and
  that `GITHUB_TOKEN` raises it.
- **Emulated nRF52 boards keep what they store.** The factory registers never
  said how big the flash was, so the SoftDevice refused every erase and write
  with `NRF_ERROR_FORBIDDEN`: the filesystem could not be formatted, and
  `IdentityStore::save()` failed on every boot. And Renode rebuilt flash from
  the image at every start, so nothing would have survived a restart anyway.
  The filesystem's pages are now kept in the node's directory and loaded back
  when the same build starts again. A preference set over the console
  survives a restart.
- **Menus close on Escape or a click outside them.** A dropdown stayed open
  until its title was clicked again or an item picked. A click outside now
  closes it without acting on whatever was underneath.
- **The Nodes panel shows its filter once.** The panel drew the table's
  filter in its own box and the table drew it again underneath, so typing
  showed the text twice with two carets.
- **Native nodes see CRC errors and a busy channel.** The chip model,
  virtual-sx1262 v1.5.0, answers the four-byte status reads RadioLib sends in
  full. Native MeshCore builds made on it no longer repeat a frame that failed
  its CRC as a good one, and listen-before-talk sees preamble and header
  detection. Emulated boards pin the same version.
- **Renode's chip binding is safe with a newer chip library.** Its
  `VsxState` and `VsxCounters` were laid out for virtual-sx1262 ABI 1.3 while
  the version check accepted any later minor, so a 1.4+ library wrote past
  the end of both. They now follow the 1.7 header, a library newer than that
  is refused, and the sizes are checked against C's on load. Renode nodes also
  report `irq_suppressed` from a chip that counts it.
- **A Linux tarball install knows it is one.** The updater recognised the
  tarball by a `radioserver` beside the binary, which no tarball has shipped
  since the chip became a library, so every tarball install reported itself
  as unpackaged and got a generic instruction instead of its own. It now looks
  for `VARIANT`.
- **Headless echoes every status line.** It printed the latest status line at
  each look, so several lines said close together lost all but the last, and
  a line said just before exit was lost. A failed update check left nothing in
  the log at all.
- **The compact macOS build carries the chip model and Renode's support
  files.** Both were added after the compact image was cut, so a compact Mac
  build could start no emulated board at all, and after fetching Renode still
  no nRF52 one. They now go in first, and the compact tree is checked by
  `verify-bundle.sh` like the other platforms' are.
- **A board's cached capability row names the emulator it ran under.** On a
  machine with both emulators set up, every nRF52 row was stamped with QEMU's
  binary, so upgrading Renode retired none of them and upgrading QEMU retired
  all of them. The fingerprint now follows the board, and also covers the chip
  library and, for Renode, our peripherals. Rows cached by an earlier build
  read as stale once.
- **Adding a scheduled send no longer repeats the ones already said.** Any
  `schedule.add` made every one-shot send whose moment had passed go out
  again.
- **A reset or new seed runs the schedule again.** The schedule remembered
  what it had fired across a rebuild, so the second run of a fixture was
  silent.
- **Scheduled sends fire during `sim.step`, `sim.settle` and a console
  reply's settle**, not only while playing, so one that falls due there is
  not held until the clock next plays.
- **One step moves the clock one step.** It moved nothing.
- **Closing the workbench no longer races a rebuild.** A signal or quit read
  and cleared the engine off the store's goroutine, so a close landing during
  a rebuild could miss the new engine and leave its firmware running. The
  engine is now handed over by the store before it is closed.
- **The Events panel shows its rows when docked in a side rail.** Its
  columns were wider than the rail, so the header wrapped a letter to a line
  and left room for one row. A panel too narrow for the full row now lays
  rows out the way the Inspector does.
- **The firmware library says "checking" until the catalogue answers.** A
  build not yet downloaded was marked unavailable while the catalogue was
  still being asked, and for good if it could not be reached, so a first run
  opened on a library of builds that looked unpublished. A row whose half of
  the catalogue is unreachable now offers a retry. `firmware.library` rows
  carry `checking` and `catalogue_down`.
- **GPU coverage no longer depends on the driver's trig.** The fold kernel's
  bearing cancelled two near-equal numbers, so a driver whose `sin` and `cos`
  are only as accurate as Vulkan requires, as on an Intel UHD 620, put a
  directional antenna's gain 0.9 dB out. The bearing, distance and elevation
  now use the kernel's own series.

## [0.3.0] - 2026-10-24

What a companion does beside flooding, and what a radio is told when a frame
goes wrong. A companion can now message, log in and ask for status the way a
phone does, and a receiver that locks onto a frame and loses it hears about it
as an SX1262 would, instead of hearing nothing.

### Added

- **A companion's command line does more than flood.** `msg`, `login`,
  `req_status` and `scope` work as meshcore-cli has them, typed in the
  companion's CLI tab or scheduled in a fixture. Each is answered in the
  transcript when the firmware takes it and again when the ack or reply
  arrives, with the simulated time; a message whose ack never comes says so
  once the firmware's wait is over. `-companion-mode Client|CLI|TCP` opens the
  companion window on that tab. (#753)
- **Each node's airtime and duty cycle from a script.** `nodes.stats` rows
  carry `airtime_ms` and `duty_cycle_pct`, the numbers the Scores panel
  already showed. (#754)
- **A frame the receiver locked onto and lost reaches its chip.** A collision
  in the header is a header error, a payload lost after a good header is a CRC
  error, and a frame the receiver detected but never locked onto is reported
  as that. Native firmware built from meshcore-native from this release takes
  them; older native, Renode and QEMU nodes are sent nothing new and behave as
  before. A collision's miss now says whether it hit the header. (#757)

### Changed

- **The published native firmware is rebuilt on virtual-sx1262 v1.4.0**, for
  repeater, companion and room server at v1.17.1 and v1.18.0. Its receiver
  takes only frames it was listening for: none that began while it was in
  standby, in CAD or transmitting, and its detection flags stay set until the
  firmware clears them, as silicon does. Results of runs with collisions in
  them move with it, and there is no switch back in this release.
- **`experiment.define` reads every setting an arm names** (`cad`,
  `loop_detect`, `path_hash_mode`, `rep_path_hash`, `spread_ms`, `set`) and
  refuses a field it does not know with `bad_params`. Before, everything past
  the label and versions was dropped, and the arm ran as the scenario had it.
  (#758)
- **`console.read` on a companion held by its session returns the
  transcript**, not the raw serial bytes. (#753)
- **Built with Go 1.27, so the macOS app needs macOS 13 Ventura or later.**
  (#767)

### Fixed

- **The speed control changes the speed.** Slower, faster and `sim.speed`
  only ever changed the label; a tick now covers its size in engine steps,
  bounded so the interface stays responsive on a large mesh. (#755)
- **`radio.preset` kept the preset's coding rate.** Every preset came out four
  too high (EU/UK Narrow became 4/12), and a companion refused it. A placed
  node joins the modem its nearest neighbours are on rather than the engine's
  own SF10 at 250 kHz, which nothing else used. (#756)
- **Import keeps to the study area it shows.** An opened network's areas were
  listed in the Import panel and not applied, a blank network kept filtering
  by the last one's, and of several places with one name the first was always
  taken. Places are now offered by their full name. (#766)
- **Typing in a question over the map.** Backspace and Delete reached the
  map instead of the field, and with a node selected asked to delete it; a
  space pressed play. (#766)
- **The lint ratchet fails when lint did not run**, instead of reading a
  missing linter as a clean tree and, with `--update`, erasing the baseline.
  (#760)
- **Board report cache keys stay inside the cache.** (#761)
- **A build's label lookup cannot hang**: the git call that names a local
  build has a deadline. (#763)
- **Every GPU kernel has a CPU twin and a comparison**, enforced, and a
  non-finite value is a disagreement rather than a pass. (#762)

## [0.2.0] - 2026-10-14

What the radio was told, beside what the mesh did. Two firmwares can flood a
network identically while one of them is blind to half of what its chip saw;
this release puts the chip's own counters where that difference can be read.

### Added

- **What each node's IRQ mask kept out.** `nodes.stats` carries
  `irq_suppressed`: events the chip raised that the firmware's IRQ mask kept
  out of the register, and absent rather than zero for a chip model that does
  not keep the count. The node window's Radio tab shows it as **IRQ
  suppressed**, directly under the masks, in amber above zero and as "not
  counted" for an older chip; **spurious detections** joins it under busy
  time. (#745, #749)
- **Every experiment cell records what each node's chip saw.** Each cell of
  `experiment.export` carries `chip`: interrupt reads, busy reads, busy time,
  spurious detections and suppressed events for every node, measured from the
  cell's own baseline as its delivery totals are, plus the mask and modem
  settings each chip ended on. `experiment.results` arm summaries carry the
  `irq_suppressed` and `busy_ms` means, and the sweep's **Results** table shows
  them as **IRQ suppressed** and **busy time**, beside **delivered**, as a dash
  where no seed's chip counted them. (#746, #749)

### Changed

- **The published native firmware is rebuilt on virtual-sx1262 v1.3.3.** Native
  builds are downloaded at runtime rather than shipped in this binary, so this
  reaches an existing install too. The chip model enforces the
  IRQ mask, raises HeaderValid once the programmed preamble, sync word and
  header have gone by rather than twelve symbols in, and raises HeaderValid
  alone for a LoRa header, so a firmware that rightly leaves the GFSK-only
  SyncWordValid out of its mask is no longer counted as missing every header.

## [0.1.0] - 2026-09-09

The first public stable release. It carries everything the 0.0.x line built -
the RF-accurate channel, real MeshCore firmware native and emulated, the study
and experiment verbs, the two release channels - and closes the batch of fixes
the pre-release passes found.

### Added

- **`node.regions` reads a running node's real region map.** A region set
  straight over a node's own console lands in the firmware and never in the
  model, so `nodes.list` reported none for a node that held one. `node.regions`
  asks the running firmware (`region list allowed`, `region default`), parses
  the reply, and writes the model; `nodes.list` also carries `default_scope`
  now.

### Fixed

- **The calculated noise floor fluctuates, so seeds move a run.** Calculated
  reception was a pure function of geometry, so every seed produced the
  identical run and a sweep's `rx_spread` - the figure every experiment delta
  is read against - was structurally zero. The floor now carries a per-reception
  Gaussian fluctuation (σ = 2 dB, tunable), so a link within a couple of dB of
  threshold decodes on one seed and misses on the next. The run stays
  reproducible, and the waveform path is untouched.
- **Regions applied to a running mesh stay in the view.** They reached the
  scenario and the firmware - the mesh relayed scoped traffic - but vanished
  from `nodes.list` within a tick, so the one place the manual says to read
  regions answered "none" on a mesh where every node held one. The snapshot's
  region columns are now re-projected from the scenario every readout, the way
  the scores and trails already are, so a row cannot drift from the scenario
  for longer than a readout.

## [0.0.11] - 2026-09-09

### Added

- **Two release channels.** A plain tag - `v0.0.11` - is the stable channel;
  a tag with a pre-release suffix - `v0.0.11-dev.3` - is the development
  channel, published as a GitHub pre-release and never offered to a stable
  build, because the release page's own redirect never names one. A build
  follows its own channel unless told otherwise: `update.channel` reads or
  changes it, and it is remembered in the settings file. A development build
  says "development build" beside its version in the status bar, since a
  screenshot is what reaches an issue. The apt repository and the Homebrew
  tap carry stable only. `dev cut` in Actions tags the next development build
  from `main` with one press; a stable tag stays a deliberate act by hand.
- **A pre-release is a release of its own.** The same-release rule between a
  client and a workbench compares the whole tag, so a stable client meeting a
  development workbench is refused as a mismatch rather than let through as
  though one end were a working copy.

- **`meshbench test` boots every node factory-fresh.** The same fixture,
  build and seed gave 350 deliveries on a fresh machine and 322 on every run
  after it, with an identical header, because the second run's nodes loaded
  what the first had stored. A test run now gets node storage of its own,
  removed afterwards, so the number depends on the fixture, the build and
  the seed alone; `-keep-node-storage` reuses the machine's storage as
  hardware would, and the header says which it did.
- **A development build has development clients.** The Python and Node
  clients are published beside a development build as pre-releases:
  `0.0.11.dev1` on PyPI, which pip installs only with the exact pin or
  `--pre`, and `0.0.11-dev.1` on npm under the `dev` dist-tag, so a plain
  install keeps resolving to stable. The Python client says the tag's
  spelling on the wire, and a development workbench's refusal says its
  client is a pre-release that has to be asked for.

- **A sweep records which build each arm ran.** Its results carried the arm,
  the seed and the measurements and nothing about the firmware, so two arms
  that came back identical could not be told from two arms that never switched
  build. Each run and each arm summary now carries `builds`: the firmware every
  role actually ran, as `{role, version, file, bytes}`. The file and its size
  tell two builds under one label apart, since `local-main` is rebuilt in
  place.

### Fixed

- **Every native node drew the same receiver noise.** The chip model's noise
  seed was never set, so every node ran one stream from one counter, and each
  node's RNG - its CSMA backoff and advert jitter - was seeded off it and
  correlated across the whole mesh. Each node now draws its own, keyed on its
  identity seed, so contention is between independent nodes. The native
  firmware binaries carry it from their release.
- **A native node's identity is keyed on its name, not its index.** Nodes were
  seeded by their position, so node 0 of every fixture with the same seed
  shared a keypair with node 0 of every other, and two fixtures opened in turn
  into one profile saw each other's nodes as themselves. The seed is now
  derived from the run seed and the node's name, so a node is the same across
  runs of one fixture and different from every other's.
- **Regions applied to a running node reach the node.** `nodes.regions` and
  `infer.apply` wrote the region set to the scenario and the map and typed
  nothing into the firmware, so a node whose firmware was already up relayed
  under whatever it booted with. The change now reaches a running node's
  console, and both verbs report how many running nodes were re-provisioned.
- **Waveform mode names a collision, and a passing CRC is a reception.** A
  frame whose CRC matched but whose FEC flagged a codeword was recorded as a
  miss whose detail read "CRC true"; it is accepted now, as MeshCore accepts
  it. And a miss above the noise floor with a stronger overlapping signal was
  left unclassified - waveform mode never named a collision the calculated
  model could not - so it now reads interference, from the interferer the
  summed window already held.

- **A build pinned to nodes of the wrong role is refused, not run as half a
  mesh.** `firmware.set` with a version and no role filter pinned a repeater
  build onto companions too, answered as though all took it, and the run
  started only the repeaters with nothing said. The build's role is now
  checked against each node's: `firmware.set` leaves a mismatched node alone
  and reports how many, `firmware.needed` counts it as still needing a build,
  and `firmware.start` refuses with the reason. A build whose role cannot be
  known, a local label, is pinned as before.
- **A companion shows the contacts it has learned.** A companion loaded its
  contacts at boot and reported none to every client, because the native
  build compiled two of MeshCore's files with different values of a
  contact-table size and they disagreed on where the count lived. Fixed in
  the firmware build; the companion binaries carry it from their next
  release.
- **Every native node on Windows shared one identity.** The bridge parsed
  `--seed` with `strtoul`, which saturates where a long is 32 bits, so every
  node whose seed was above 2^32 was seeded `0xFFFFFFFF`: 57 of 58 nodes,
  private key included, and no companion ever learned a contact. The seed
  now goes down as its low 32 bits, which is all the firmware ever read, so
  nothing changes on Linux or macOS and the published binaries are right
  without a rebuild.
- **A mesh with no regions applied floods, and the manual said it did not.**
  Skipping `infer.apply` was documented in a dozen places as a mesh that
  transmits everything and relays nothing. MeshCore relays every unscoped
  flood, adverts included, whatever a node holds; what a region-less mesh
  drops, silently, is scoped traffic, and nothing it originates is scoped in
  the first place. Every copy now says so. The same reading settles the
  permissive fixture: `region allowf *` changes nothing on a fresh node and
  never makes a scoped flood forward, which is why strict and permissive
  measured the same.
- **The screenshot sweep photographed the workbench under a popout's name on
  macOS.** The window chooser skipped every floating window of ours, and
  46 of 115 steps filed the main window under another window's name with a
  clean exit. The chooser tests size alone now, and on every platform a
  picture of another window that comes back at the workbench's own size is
  removed and reported rather than filed.
- **The emulator pin moves to `sx1262-15`, and ESP32 boards boot again.** The
  UART's `apb_freq` was a static qdev property, and the classic ESP32's clock
  handler sets it when the second-stage bootloader switches to the PLL - long
  after realize, where qdev aborts rather than refuses. Every ESP32 board on
  Linux, macOS and Windows died at hand-over on "Attempt to set property
  'apb_freq' ... after it was realized", with an empty console because the
  firmware had not printed a line yet. The property is now registered the way
  the two timer devices beside it always have been, and the fork's CI runs the
  binary against every device that clock handler writes to, on a pull request
  as well as on a tag.
- **A node dropped from a run says what the emulator said.** "Stopped
  answering and has been dropped from this run" is equally true of a board
  whose firmware hung and one whose emulator never got past reset, and the
  second one's reason was already on disk with nothing pointing at it.

## [0.0.10] - 2026-09-07

The last of the Windows pass, and the board status the published pages were
still getting wrong.

### Fixed

- **Wireshark opens where it is asked to, on every platform.** The launch was
  written for Linux: it named `lo`, which is Linux's word for the loopback
  interface. macOS calls it `lo0`, and Windows has none at all until Npcap
  supplies `\Device\NPF_Loopback`. Two of the three platforms this ships on
  were pointed at an interface that does not exist, and macOS had been broken
  quietly the whole time. The command handed back when the launch fails is now
  the one that would have worked.

- **A basemap cache that already holds watermarked tiles is left behind.**
  Fetching keyed and keyless tiles into separate directories fixed this going
  forward and did nothing for a machine that already had the problem: the keyed
  build still read the old shared directory, where tiles from before the split
  sit with nothing to tell the two kinds apart. Both sides move off it now. The
  old directory is left rather than deleted, because it is a cache the Resources
  page counts and offers to remove, and deleting somebody's files to reclaim a
  megabyte is the worse trade.

- **A node window answers with the tab it settled on.** `node.window` reported
  the tab that was *asked for*. A node whose board declares nothing was asked
  for Hardware and answered `Hardware` while drawing its console, and the
  reference promised that field was the tab the window actually opened on. The
  tab is now settled at open time from the same functions the frame draws
  through, so the answer cannot differ from what appears.

- **The board table says what the boards do.** The front page showed five
  boards as booting, transmitting, hearing and not forwarding, and was missing
  two boards entirely; the shortcomings page still carried a 20 August
  measurement saying one board of twelve passed. Ten of the twelve pass every
  column, and every one of them forwards somebody else's packet. Only
  `Station_G2` and `Heltec_v2` are blank, and those were never attempted.

### Added

- **The documentation site has a board table.** It had none, so the only
  statement about board status anywhere on it was a paragraph in a page about
  shortcomings. It is on
  [Emulating a board](https://meshbench.github.io/docs/emulation.html#which-boards-have-been-run),
  with what each column asks for and why rows are measured one board at a time.

### Infrastructure

- The two publishing jobs no longer upload a Go cache the lab runners already
  hold. The upload does not finish on that uplink, and it cancelled the 0.0.9
  documentation publish after the job had done all of its work, in a post step
  where nothing looks.


## [0.0.9] - 2026-09-06

Everything a full walk of the pre-release pass turned up on the released 0.0.8
binary, run against an empty profile so the application was met the way a new
machine meets it.

### Fixed

- **The refusal for a machine with no firmware says how many nodes it means.**
  It read "no firmware for 5 of 58 nodes ... and 52 more" - a sentence that
  disagrees with itself, because the count was the length of the shortened list
  rather than the number of nodes. The truth on a fresh machine is every node,
  so it understated the gap in the one direction that reads as ignorable. It is
  also the first thing anybody sees after pressing play.

- **Setup no longer opens in front of the map on every launch.** A machine with
  everything it needs, which had simply never answered the update-check
  question, was told "this machine is not set up yet" by the status bar while
  the page it had just opened said "nothing is broken". Both on screen at once,
  and one of them wrong. The page opens only for something that is actually
  blocking; the outstanding question is said in a line instead.

- **A study's terrain verdict asks about the ground the study walks.** It
  judged a grid across the bounding box while the fetch covers the tiles under
  the links, and on a coastal study a fifth of that grid is sea no profile
  crosses. Those tiles were never going to arrive, so the answer was stuck at
  "partial terrain" however much was downloaded. It can reach complete now, and
  a machine that has everything its links need is told so.

- **Three shipped fixtures carried the same study area twice**, byte for byte -
  fife-strict, fife-permissive and fem-e22, each with two identical copies of
  Fife. Everything that walked the areas walked it twice, and the Boundary
  panel listed one place on two rows with the same numbers. The duplicate is
  gone from the files, and a fixture that carries one is corrected on the way
  in.

- **The Events and Inspector panels start under their header.** With fewer rows
  than the pane holds they were pressed against its bottom edge, leaving the
  column header labelling several hundred pixels of nothing - which reads as a
  panel that has not loaded. A run longer than the pane still follows its
  newest row.

- **Labels are cut rather than folded.** A table header narrower than its own
  title laid the word out one character per line, a squeezed button drew its
  name as a vertical strip of letters inside its own outline, and a filter chip
  came out twenty pixels wide with its label in half. A button with no room for
  even an ellipsis drew nothing at all.

- **Every event filter can be reached in a docked panel.** The chips ran off
  the edge with no wrap and no scroll, so three of the eight could not be
  pressed. They wrap now, and in a pane too short for both the per-class
  summary cards give way to them - every count on those cards is on the chip
  that filters it, so what goes is the percentage rather than the figure.

- **The Resources page stops denying what it counts.** Its last line read
  "Nothing here is fetched without being asked" three rows under its own card
  counting the megabytes that had been. It now describes the split its rows
  already draw.

- **"1 assertion".** Three counted headings had no singular, including the last
  line of a passing `meshbench test` - the line CI logs and the one people
  paste into reports.

- **Help reaches the manual.** The menu had no route to the documentation at
  all, which is the one thing a Help menu is for.

### Changed

- **`-node-tab` takes a tab name rather than an index.** The index list was
  written out by hand in three places and two of them had missed a tab added in
  the middle, so five of the capture steps had been photographing the tab after
  the one they were named for and one had never been photographed at all. A
  name cannot drift that way, and an unknown one is refused with the list.

- **`-config-section` and `-licence-section` open their panel** as well as
  scoping it. They had been scoping a panel that was never shown, so eleven
  capture steps produced eleven identical pictures of a different page. An
  unknown section is refused with the list, which five of the six configured
  names turned out to be.

- **`-board-decode` opens the board view's console with its decode tick on**, so
  the one control in that window with no way in from outside can be captured
  without a hand on the mouse.

### Infrastructure

- The pipelines build on the lab runners rather than on hosted ones, and the
  Windows check runs when somebody asks for it. A release still publishes from
  hosted, and so do the package indexes.


## [0.0.8] - 2026-09-06

A release of repairs, most of them found by a person working through the
pre-release pass on Windows.

### Fixed

- **`-look` frames what it is asked for.** The flag's third field was read as
  the camera's own scale, which is pixels per degree, rather than as the zoom
  level on a slippy map - so `-look 56.33,-3.32,16`, meant to be a street,
  asked for sixteen pixels per degree and drew most of the planet. Every level
  anybody tried came out at roughly world scale. The same conversion now
  applies to `map.centre`.

- **Three node names in the shipped fixtures are whole again.** Ten U+FFFD
  replacement characters across four fixtures, the mark of a name cut
  mid-character before it ever reached this repository. What was valid is kept
  and what was lost is dropped, and a check refuses a fixture carrying either
  spelling of that character.

- **Two workbenches can both start.** Asking for any free port was refused when
  another workbench was running, and the refusal named `tcp:127.0.0.1:0` - a
  sentinel meaning "whatever is free", which nothing can hold and nobody types.
  An ephemeral request is never in conflict, and a real conflict now names the
  address that actually answered.

- **A second workbench no longer hides the first.** `control.json` names the
  session a client with no address finds, and a newcomer overwrote it: the
  first kept running and answering, and stopped being reachable by every
  documented route, with nothing raising an error. A live entry is left alone
  now, and the newcomer says so - it is still reachable at its own address and
  still listed among the running sessions. This matters most on Windows, where
  reading that file is the only way anything finds anything.

- **A control connection that greets wrongly is answered.** Putting the token
  inside the first request authorised, had that request read as the greeting,
  and then waited for a reply to something nothing had queued - so the
  connection simply hung.

- **A basemap tile fetched without a key no longer poisons the cache.** CARTO
  serves a tile either way: with a key it is the map, without one it is the map
  under a watermark. The cache recorded neither, so a single run of a locally
  built binary - which has no key, because the key belongs to the release
  pipeline - left watermarked tiles that every release build installed
  afterwards re-served for ever. They are cached apart now, which needs no
  migration and stops both directions.

- **Emoji in node names have a font to fall back to on Windows.** The search
  covered Linux and macOS and no Windows path at all, so a build whose bundled
  copy was missing drew every supplementary-plane emoji as a box while the
  older symbols came through - which reads as mangled names rather than an
  absent font. The bundle check now requires the font as well, in both
  variants: it is fetched with a warning rather than an error, so a failed
  fetch used to ship quietly.

### Changed

- **The pipelines run on this project's own machines.** Eight jobs move off
  GitHub-hosted runners, which a free account pays for in minutes, onto the
  lab. The two that stay are the release itself and the PyPI publish, which
  needs a Docker daemon the lab runners have not got. A workflow a fork's pull
  request can trigger keeps the guard that sends that run to a hosted runner
  instead.

- **The Windows GPU check is dispatched rather than tagged.** What it uniquely
  proves is the kernels on DX12 on a real Windows machine, and that is now run
  when somebody asks. A release is still proven to *build* for Windows on every
  tag, by the cross-compile that packages it.

- **A release refuses to publish without a changelog entry.** The notes link to
  this file at the tag, which is only true if the entry was written before the
  tag was cut - and for 0.0.7 it was not.

- **The release notes say which download is which.** Every platform ships a
  bundled and a compact build, and the notes described one row of six. They
  carry the banner and a link here as well.


## [0.0.7] - 2026-09-06

The release where a board can be looked at rather than only run, and where the
console says what it is actually saying.

### Added

- **The board view: one board, and whether it is behaving like the board its
  profile says it is.** A window of its own, opened from a node's Hardware tab
  or by `node.boardview`. The board's panel at a whole-number scale, every part
  it declares as an index, the controls for everything it has wired, and two
  tables - the radio as the firmware left it, and the wiring as the profile
  declares it - with a verdict on every row. The verdicts keep apart the two
  answers that are both about an absence: a line nothing has happened on, and a
  part we have no model for. Documented at
  [the board view](https://meshbench.github.io/docs/board-view.html).

- **The console strip reads the framed protocol.** A companion's serial carries
  MeshCore's own framing, so a byte at a time it is a wall of escapes with the
  answer buried in it. The `decode` tick reads the frames on screen and prints
  each as a line - name, position, frequency, spreading factor, transmit power -
  and leaves everything that is not a frame exactly as it was, because the
  bootloader is what says whether the board started at all.

- **Type at a board from the window watching it.** A box along the bottom of
  the console, routed by what the node is: a repeater reads typed text, a
  companion speaks meshcore-cli's vocabulary, and text typed at a companion
  through the repeater's console goes nowhere while looking exactly like a
  command that ran and did nothing.

- **The console rate is reported rather than guessed.** The board view shows
  what rate the firmware set its console to, read from the divider the guest
  wrote rather than offered as a list to pick from. A board whose console is
  the USB peripheral says it has no line rate, which is a different fact from
  not knowing.

- **Five nRF52 board profiles**, transcribed from MeshCore's own variants: the
  RAK 4631, the XIAO nRF52, the Heltec Mesh Solar, T096 and T114. The XIAO's
  Arduino pin numbering is resolved through the variant's own map rather than
  assumed to be flat.

- **A capture step for every window.** `tools/shots/steps.json` names one
  picture per panel, view, node-window tab, board-view table, configuration
  section, licence section and menu, and `tools/shots/shots.py` drives the
  binary once per step to take them. A test checks the manifest against the
  application's own panel table, so a panel added without a step is a red
  build.

### Changed

- **The emulator pin moves to `sx1262-14`.** The console rate arrives in the
  chip model's stats record, which the previous pin does not carry, so on it
  every UART board reported nothing. That release also corrects the UART's
  clock: the rate was computed against a hard-coded forty megahertz where the
  part runs at eighty, so every figure was half what the firmware asked for.

- **The manual is part of the change.** A change that alters what somebody sees
  or does now opens a pull request against
  [MeshBench/docs](https://github.com/MeshBench/docs) in the same stroke as the
  code, written as a manual rather than as a changelog. Enforced by review
  rather than by CI, and stated in `CLAUDE.md` and `CONTRIBUTING.md`.

- **Nine packages split out of the session and workbench layers**, each named
  for what it holds: the map verbs, the firmware library, the A/B matrix, the
  node view, the packet inspector, and the shared controls into the packages
  shared things live in. A test enforces that a file is named for its contents.

- **A node's identity is what makes it that node.** An emulated node was
  identified by name alone, so two nodes that swapped names swapped identities
  with them.

### Fixed

- **The T-Deck forwards.** A dropped GPIO input, and a stimulus the board could
  not have heard because it arrived while the board was transmitting.

- **Windows and macOS publishing** calls the apt and tap publishers directly
  rather than waiting for an event that a release does not always raise.


## [0.0.6] - 2026-09-04

The release where every emulated board relays, and where a download says what
is in it.

### Added

- **Every asset says whether it carries the emulators, and both are built.**
  Each platform now publishes a `-bundled` build with QEMU and Renode in it and
  a `-compact` build that is the application alone, from one build and two
  packaging passes over the same tree. Until now the choice existed on Linux by
  accident - the tarball had the emulators, the AppImage and the `.deb` did not
  - and nothing in any name said so. The version has gone from the filenames,
  so `releases/latest/download/<name>` resolves to the current build for ever;
  `meshbench -version` answers which build you have.

- **A download page, at [meshbench.github.io/download](https://meshbench.github.io/download/).**
  The two Download buttons used to drop a first-time visitor onto a release
  listing with no indication which file they wanted. The page detects the
  platform, offers one command that installs through apt or Homebrew, and makes
  bundled-or-compact a single switch that changes every filename and command at
  once.

- **`apt install meshbench` and `brew install --cask meshbench`.** A signed apt
  repository at `meshbench.github.io/apt` and a Homebrew tap at
  `MeshBench/homebrew-meshbench`, both written by a release. The plain name is
  the application on its own in both, because a package manager re-downloads
  every release for a tool you may never point at an emulated board;
  `meshbench-bundled` is there for anyone who would rather spend the bandwidth
  once.

- **Windows can fetch its emulators.** Configuration > Setup could not download
  one there: the check that a download is a program read ELF and Mach-O and
  refused a PE outright, the unpacker opened tars while Renode publishes a zip,
  and the install finished with a symbolic link, which Windows grants only to
  an elevated process. All three are dealt with, the last by looking in the
  same places on both sides of the search so no link is needed.

### Changed

- **The emulators hold the SX1262 themselves.** An emulated node used to run in
  two processes, the second owning the chip and answering SPI over a socket one
  byte at a time. QEMU and Renode now load
  [virtual-sx1262](https://github.com/MeshBench/virtual-sx1262) directly, so
  there is one process per node and the only socket left carries the simulated
  air. DIO1 is pushed by the chip rather than sampled on a millisecond timer.

- **The flood row is judged over several attempts.** One advert deciding a
  board's whole result made a board that relays nine times in ten look broken,
  because its own periodic advert can land badly. It also refuses to measure at
  all when the board and the sender share a public key, which measures the
  harness rather than the board.

### Fixed

- **macOS gets a Renode that can actually start.** The fork's packaging looked
  for a `*portable*.tar.gz` while the macOS script produces a disk image, found
  nothing, and quietly tarred the build tree instead - so the asset had no
  launcher, the bundle carried 83 MB nothing could run, and Configuration >
  Setup declined to offer it at all. The image is now unwrapped to a real
  application, the silent fallback is gone, and the packaging refuses rather
  than substituting. An nRF52 board still has not been booted on macOS; this is
  the half that was in the way.

- **Every nRF52 board now forwards, and it was two faults masking each other.**
  MeshCore verifies signatures in CryptoCell hardware, and our model loaded
  modular operands at the operation's own width while the firmware keeps
  Ed25519 field elements unreduced in wider registers - so every operation was
  arithmetically perfect on numbers the firmware never had, and every advert was
  dropped as unsigned. Separately, three boards read a button pin that is held
  high by a resistor on the real hardware and low in the emulator, so MeshCore
  saw a long press and powered the node off seconds after boot. RAK4631 and
  Xiao_nrf52 were unaffected by the second, which is why fixing the first made
  those two work while others still failed.

- **Every ESP32-S3 board now relays.** Three register-map faults kept DIO1, the
  packet-received line, from reaching the firmware: the per-pin configuration
  registers start at a different offset on the S3, so the pin was never armed;
  the GPIO block's interrupt output was never wired to the interrupt matrix;
  and the pin decode had to win over an overlapping register range. The boards
  received every frame and forwarded none.

- **Two emulated nodes are two nodes.** Every emulated board came up with the
  same keypair, byte for byte, so a mesh of them was one node repeated and their
  adverts were duplicates any receiver was right to drop. MeshCore takes entropy
  from the radio, and our chip had none to give. It has per-node receiver noise
  now, seeded from the run so the result stays reproducible.

- **No published board image could be downloaded.** The catalogue derived a
  version from the asset name while MeshCore tags releases by role, so every
  image request 404ed and nobody without a warm cache could start an emulated
  board.

- **The rx row could claim a reception the firmware never saw.** The engine
  records a delivery before the firmware reads it, so a board passed `rx` while
  its driver never collected the packet. The row now waits for the board to stop
  talking first, owns its own terrain rather than inheriting a fixture's, and
  says why it was silent.

- **A board's console could be on the wrong port.** The EoRa-S3 prints to the
  USB Serial/JTAG rather than UART0, so everything the application said went to
  a peripheral nobody was holding: a node that started and appeared never to
  have spoken.

- **A machine too old for the build says so.** Both the firmware and a
  downloaded emulator now check what they are before running it, so a
  wrong-architecture or too-old-glibc build is refused by name rather than
  producing `exec format error` from a process nobody is watching.

- **Opening a packet in its own window crashed the workbench.** A list grew a
  sixth entry and the five chips beside it did not, so drawing the legend
  indexed past the end. The arrays are declared from the lists' own lengths now,
  which is a compile-time check rather than a pair somebody has to remember.

- **Windows: the application started and disappeared.** `meshbench.exe` with no
  arguments printed usage and exited, which is what the Start menu shortcut and
  a double-clicked binary both do - and a release is linked `-H windowsgui`, so
  the text explaining it went nowhere. A bare invocation opens the workbench. A
  failure now writes `meshbench-error.log`, including a panic's stack trace,
  which previously reached nobody at all.

- **Playing over a held warm said only "playing".** A warm stopped to ask about
  terrain leaves no links measured, so every transmission reaches nobody while
  the counts still look right. Play says what will happen.

- **Fetching buildings pointed at a tool no release ships**, and its size cap
  had never fired: the dataset index writes sizes for a person to read, they
  were parsed as integers, and every file was priced at zero.

### Removed

- **`radioserver`.** The process that owned the chip model is gone, along with
  `MESHBENCH_RADIO_SERVER`. `MESHBENCH_RADIO_LIB` points at the chip library
  instead, and a release bundle carries it.

## [0.0.5] - 2026-09-02

### Added

- **A written compatibility story, and the parts of it the build enforces.**
  `docs/compatibility.md` says what 0.x means here rather than leaving it to
  the convention that anything may break: the control protocol number and when
  it moves, the client and workbench pairing rule, the fixture format, how
  every platform stamps its version, where the GPL source archive stands, and
  seven concrete things that would have to be true before 1.0 was worth
  cutting. `MeshBench/gio` is the fork the `replace` directive points at, so a
  private one would make the source archive worthless; it is public, checked
  rather than assumed, and `docs/repositories.md` now says so and how it was
  checked.
- **A fixture carries the format it was written by, and a build refuses one
  from the future.** A file whose `format` is higher than this build reads is
  refused by name, with both numbers and the release to install, rather than
  read for the parts it recognises. Reading three quarters of a fixture does
  not fail: it answers a question about a network nobody described. Older
  files, including every one written before the field existed, still open.
- **The version stamp is pinned across all three build paths.** Linux, macOS
  and Windows are built by different jobs, and once they disagree the
  difference is invisible until a release is out. A test now reads the three
  build commands out of the pipeline and fails if any of them builds the binary
  without stamping the tag, drops its `v`, or if a fourth path appears without
  one. All three also refuse a version that is not a plain `X.Y.Z`, because a
  workbench stamped `vv0.1.0` is not a release as far as the pairing rule can
  tell and would pair with anything.

- **The emulator toolchain is fetchable.** `radioserver`, QEMU and Renode are
  rows on the Resources page like anything else the application downloads, with
  a size, the terms to read first, and a fetch that verifies the digest and
  unpacks into `~/.cache/meshbench/tools/`, already the third place the
  emulator lookup searches, so a fetched tool needs no configuration. A release
  tarball carries all three beside the binary, but the AppImage and the `.deb`
  carry only `radioserver` and a source checkout had no path to any of them.
  Where a platform has no build, or where this fetcher cannot install the one
  there is, the row says which rather than offering a download that could not
  work.
- **Resource manager.** Everything the application downloads that is not
  firmware, in one page: the Nordic SoftDevice plus the caches that fill
  themselves as the map is used - terrain, basemap, map tiles, building
  footprints - with measured sizes, the terms each arrived under, and a way to
  delete them. On the machine it was written for those caches had reached
  7.4 GB with nothing in the application to say so.
- **Board compatibility matrix.** Eight capabilities measured per board -
  build, boot, radio, tx, rx, flood, fem, power - against real published
  firmware under emulation, with three states and never a silent blank. Ten
  boards are described; the results are in the README.
- **Tabbed docking shell.** Panels dock as tabs and every one of them is
  reachable from a menu, replacing a modal chooser that could only pop panels
  out into windows that would not stay on top.
- **Coverage rasters on the GPU**, folded on the device, with CPU twins tested
  against each kernel - and drawn on the map rather than only written to a PNG.
- **Link profiles for the pair you actually picked**, including endpoints that
  are points on the ground rather than nodes.
- **A companion bench** where a companion is chosen, and a Radio tab whose two
  numbers stop claiming more than they know.
- **Version stamping**: one answer, set by the release pipeline and shown in
  the window.
- **Community furniture**: `SECURITY.md`, `CODE_OF_CONDUCT.md`,
  `THIRD_PARTY_NOTICES.md`, `CITATION.cff`, issue and pull-request templates.

### Changed

- **A run carrying an emulated node now says it cannot be repeated, instead of
  being quoted as though it could.** Determinism is documented as a property of
  the whole simulator, and it is not one on a scenario with an emulator in it:
  that node's firmware is a published image with nothing in it that can receive
  the engine's tick, so the acknowledgement comes from the chip model on our
  side of the socket while the guest runs against QEMU's or Renode's clock.
  Measured on one repeater at one seed, three runs put its first transmission at
  49.83 s, 45.72 s and 55.86 s. `sim.state` and `experiment.start` now answer
  `reproducible` and `not_reproducible_why`, the Go and Python clients carry
  both on their `SimState`, the sweep says it beside the cost estimate before
  the run as well as over the results, restoring a checkpoint says the replay
  will not land where it did, and `CLAUDE.md`, `CONTRIBUTING.md`,
  `docs/architecture.md` and `docs/shortcomings.md` state the exception rather
  than the rule alone. Use native for anything being compared.
- **What buildings buy off the excess-loss term is now measured rather than
  assumed: 0.70 dB.** Fitted against 451 live ScotMesh nodes with 4.5 million
  Microsoft ML footprints over Scotland loaded, the term comes out at 29.07 dB
  against the same night's bare-earth fit of 29.77 dB, while the footprints
  remove 37.6% of the link matrix. Both are true because the fit only sees
  paths that were heard, and a path buildings price into the ground stops being
  heard at all. `docs/studies/excess-loss-with-buildings.md` is the record and
  `docs/shortcomings.md` carries the consequence, including that a crossed
  building is charged once per building with no combination rule, so an
  environment-loaded urban path says "blocked" rather than a number of
  decibels. `DefaultExcessLossDB` is unchanged at 25.1 dB, and the study says
  what would move it.
- **QEMU on all three platforms, from one release.** The pin moves to
  `v9.2.2-meshbench-sx1262-10`, which cross-compiles Linux, macOS and Windows
  from one commit and refuses to publish if the SX1262 device, its DIO1 line or
  the GPIO interrupt behind it has gone missing. The macOS bundle and the
  Windows zip had been shipping without an ESP32 emulator, and the two
  explanations for that - that the fork built Linux alone, and that emulation
  had never run on Windows - are both retired. A node on Windows reaches the
  radio model over TCP, which is the path Renode has always used; what it still
  cannot do is fetch an emulator, because the download side reads ELF and
  Mach-O headers rather than PE.
- **`resource.list` returns the rows, not a count of them.** It answered
  `{"rows": 5}` and left the rows in the snapshot, where only a panel could
  reach them, so from outside the window there was no way to ask what this
  machine holds or what it could fetch. The rows now come back under
  `resources`, the fifth verb to be fixed the way `nodes.stats`,
  `firmware.library`, the study area and `console.read` were.
- **The control protocol is enforced at connect.** A client declares the wire
  version it speaks on the frame it was already sending - the token line on
  loopback TCP, the first request on a unix socket - and a version this build
  does not speak is refused before any verb runs, with both numbers and which
  end to upgrade. The rule is an exact match in both directions, because the
  number moves only when something an older client relied on has changed. A
  client that declares nothing is still served: it finds out from
  `session.hello`, as the shipped clients always have.
- **The tree is nine layers** (`diag`, `rf`, `mesh`, `firmware`, `world`,
  `sim`, `study`, `app`, `ui`), with `internal/layers_test.go` failing the
  build on an import that points upward, and `internal/layoutmap_test.go`
  failing when the layout map in `CLAUDE.md` stops matching the tree. Several
  packages were split out along the way: `rf/geo` (one great-circle
  implementation, not thirteen), `rf/propagation` out from under the raster,
  and the frame decoder out from under the capture recorder.
- **Verify became Validate**, and says where you are in it.
- Six files came back under the length limit; panel filenames say which panel
  they hold; the panel list is one file per family.


- **A cached link matrix could not say whether buildings were priced into it.**
  The measured matrix persists to disk under a fingerprint of the geometry it
  is about, and the environment was not in that fingerprint, so one key covered
  two different physics: a session opened over bare earth restored a
  building-priced matrix, found it already answered every pair, skipped the
  warm and reported itself measured, with a third of the country's links
  missing and nothing saying why. Unlike the excess-loss term, a priced rooftop
  is baked into the cached number and cannot be taken back out where the cache
  is read, so the environment now keys the matrix, switching it re-keys the
  session, and `matrixVersion` moves to 3 so no file written before this can be
  mistaken for either. Found while measuring what buildings buy, twice, as two
  arms that agreed to sixteen significant figures.
- **`licgen` wrote to a directory the seven-layer move had renamed**, so it
  exited 1 on every invocation and the release pipeline had been broken since
  19 August. It is now checked on every pull request rather than only at a tag.
- **A stopped store made its callers wait for ever** instead of refusing.
- **`resource.fetched` deadlocked the store** by posting a command to the
  goroutine that was running it - which would have hung the workbench the first
  time any download completed.
- **Disabled buttons still accepted clicks.** `comp.Button` applied
  `gtx.Disabled()` inside the `Clickable`, so every disabled control in the
  application pressed perfectly while drawn faded.
- **The job cancel that had existed for months and could never be called.**
- **A release stopped keeping two copies of itself.**
- Four sections of `docs/shortcomings.md` that had stopped being true, and the
  `CLAUDE.md` layout map that a new package had shipped without.

## [0.0.4] - 2026-08-16

Sweeps, and measuring rather than assuming.

- A sweep happens in front of you, and sends under a scope again.
- An arm has to demonstrate its manipulation before a cell measures anything.
- A fixture with a front-end module, because no shipped one had ever had one.
- The first published study, and the data behind it.
- Corrections: how close the links actually are, what a decibel was worth on
  the deliveries a run already made, and a fault that needs nobody to switch
  it on.

## [0.0.3] - 2026-08-14

- Removed the catalogue probe.

## [0.0.2] - 2026-08-14

The three bugs the 0.0.1 install turned up.

- The firmware library was losing half its contents; the published board images
  are back in it, it rebuilds when the catalogue answers, and it filters to the
  boards that can actually be emulated.
- Fixtures that install, and a GPU that has to prove itself before being used.
- A Windows check in CI, because DX12 had never been exercised.
- macOS bundles carry their emulators inside them.

## [0.0.1] - 2026-08-14

First release: one binary per platform.

- AppImage, `.deb` and tarball for Linux; `.dmg` for Apple Silicon; `.zip` for
  Windows. Neither the macOS nor the Windows build is code-signed.
- The radio model reachable over TCP where there is no unix socket.
- Two data races found by `-race` and fixed.

[Unreleased]: https://github.com/MeshBench/meshbench/compare/v0.5.0...HEAD
[0.5.0]: https://github.com/MeshBench/meshbench/compare/v0.4.1...v0.5.0
[0.4.1]: https://github.com/MeshBench/meshbench/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/MeshBench/meshbench/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/MeshBench/meshbench/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/MeshBench/meshbench/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/MeshBench/meshbench/compare/v0.0.11...v0.1.0
[0.0.11]: https://github.com/MeshBench/meshbench/compare/v0.0.10...v0.0.11
[0.0.10]: https://github.com/MeshBench/meshbench/compare/v0.0.9...v0.0.10
[0.0.9]: https://github.com/MeshBench/meshbench/compare/v0.0.8...v0.0.9
[0.0.8]: https://github.com/MeshBench/meshbench/compare/v0.0.7...v0.0.8
[0.0.7]: https://github.com/MeshBench/meshbench/compare/v0.0.6...v0.0.7
[0.0.6]: https://github.com/MeshBench/meshbench/compare/v0.0.5...v0.0.6
[0.0.5]: https://github.com/MeshBench/meshbench/compare/v0.0.4...v0.0.5
[0.0.4]: https://github.com/MeshBench/meshbench/compare/v0.0.3...v0.0.4
[0.0.3]: https://github.com/MeshBench/meshbench/compare/v0.0.2...v0.0.3
[0.0.2]: https://github.com/MeshBench/meshbench/compare/v0.0.1...v0.0.2
[0.0.1]: https://github.com/MeshBench/meshbench/releases/tag/v0.0.1

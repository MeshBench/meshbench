# What the limits page used to say

Passages taken out of [`shortcomings.md`](shortcomings.md) on 30 December 2026,
word for word: entries that had stopped being true, and long accounts of how a
thing was found. **Nothing here describes MeshBench as it is now.**

---

## Introduction

What MeshBench does **not** model, does not model well, or has not yet been
checked against reality. Everything here is known and deliberate; none of it is
a bug report.

The reason this document exists is in `CLAUDE.md`: *"The simulator is kinder
than the air. Say so in the UI — never let a user assume otherwise."* A
simulator that does not publish its own error budget is a confident liar.

Ordered by how likely each one is to change a decision someone makes on the
strength of a simulation.

---

---

## 1.3, first part

#### 1.3 Bare-earth terrain only

Terrain comes from a DEM. No buildings, no trees, no clutter class, no body
loss from the person holding the node.

**Consequence.** Urban and wooded paths are substantially better in simulation
than in the field — for woodland at 868 MHz the difference is tens of dB, not a
correction factor. A rural hilltop-to-hilltop path is the case this models well;
a handheld in a town is the case it models worst.

**Direction of error: strongly optimistic wherever anything is in the way that
is not a hill.**

---

## 1.3, what buildings buy

**How much of the excess-loss term buildings actually buy has been measured,
and the answer is nothing.** Against 4.5 million Microsoft ML footprints over
Scotland and 455 live ScotMesh nodes, the fitted term went from 29.475 dB over
bare earth to 29.515 dB with footprints loaded, on the same import in one
session: it grew by 0.04 dB. The same footprints removed 27.0% of the link
matrix. An environment therefore changes what the model says about a town a
great deal and changes the constant that stands in for towns not at all, which
is the right way round: the constant is what a session with no environment
gets. An earlier run of the same protocol measured a 0.70 dB shrink and a
37.6% matrix loss, but it was measured against a building rule that summed a
knife edge and a wall per crossed footprint, so most of what it saw was
buildings deleting paths rather than explaining them.
`docs/studies/excess-loss-buildings-saturated.md` has the arms, the counts and
the censoring, and `excess-loss-with-buildings.md` has the run that found the
fault.

---

## 1.3, the download question

This used to be gated on a question. A first launch held the link measurement
until the operator allowed the download, which made a flat earth the resting
state of every install nobody had answered - the most optimistic model there
is, reached by doing nothing. The problem that gate was written for was real: a
fresh install spent 513 MB before anybody had decided they wanted the software,
and nothing said what it would cost. Announcing the spend fixes that; blocking
on a question fixed it by making the answer wrong.

---

## 1.4, Deygout

This replaced a Deygout decomposition, which was wrong here in a way worth
recording. Deygout recurses into the sub-paths either side of the principal
edge, which is sound on a profile with distinct peaks and unsound on a smooth
one: a spherical earth flattens into a parabola, and recursing on a parabola
charges the same curvature once per level. Measured on flat ground at 869 MHz,
loss stepped from 0 dB at 68 km to 34.7 dB at 69 km — a hard edge across a
coverage raster that no terrain put there. There is now a test asserting
continuity in distance, because a discontinuity here is invisible in any single
path calculation and only shows up as an artefact on a map.

---

## 1.5, quiet places

Every node starts in a quiet place, because an import does not say how noisy a
site is. With equal noise a link is about as good one way as the other, so a
network that works one way and not back will not do so here until the noisy sites
are set (`node.noise`, **Noise floor** on a node). A MeshCore repeater reports
its own floor, and one here then reports the same to within about 2 dB.

---

## 2.2, opening

**This section used to say there was no CRC, no interleaving, no Gray coding and
no Hamming FEC anywhere.** That was true of the whole simulator once; it is now
true of only one of its two modes, and the difference decides which mode a
result should be trusted from.

---

## Sections 3.1 to 3.2a

### 3. Firmware fidelity

#### 3.1 The shipped image boots and reaches its radio; three boards then go quiet

**This entry previously said the published `.uf2` could not be run at all,
because the SoftDevice needed Nordic behaviour Renode does not model. That was
wrong, and measuring it disproved it.**

The real `RAK_4631_repeater-v1.17.0` image boots through the MBR and the s140
SoftDevice and reaches its own application main loop under Renode. Three things
were in the way, none of them the SoftDevice:

1. **UICR is absent from Renode's nRF52840 platform.** The MBR reads
   `UICR.NRFFW[0]` to find a bootloader; Renode returns 0 for an unmapped
   region, and 0 is a valid flash address, so the MBR spends eternity handing
   over to a bootloader that is not there.
2. **Renode's flash is zero-filled; real erased flash is `0xFF`.** The MBR
   checks for exactly that pattern to decide whether an MBR parameter page
   exists. Loading the SoftDevice and the application as separate images leaves
   zeros between them, and the boot chain quietly takes the wrong branch. The
   fix is to build one pre-filled image — `tools/renode/merge-nrf52.py`.
3. **MWU is unimplemented.** The SoftDevice uses the Memory Watch Unit for its
   critical sections and hits it constantly. Renode answers from the SVD, which
   is enough not to fault but is not the peripheral behaving.

**That last paragraph used to say SPI traffic to the SX1262 still did not
happen, so no shipped image had been observed driving its radio. It does now.**
Five published nRF52840 images boot through the MBR and the s140 SoftDevice,
reach their own main loop, and put an advert on the air that another node hears
— measured board by board in the compatibility matrix in `README.md`. Two of
them relay somebody else's packet and are still answering after an idle.

**Consequence, as it actually stands.** Downloading prebuilt firmware is the
default experience it was meant to be (ADR-0020) rather than a stretch goal.
What is still not measured is the BLE stack stealing time from the radio ISR
while LoRa traffic is heavy. The workbench connects to a board's Bluetooth as a
phone would, and a repeater's only for an update, which it takes through the
board maker's own bootloader. That bootloader is fetched for the RAK4631, the
Heltec T114, the Seeed XIAO nRF52840 and the SenseCAP Solar P1, and not for the
Heltec T096 or Mesh Solar, whose maker publishes none. A bootloader of
somebody's own goes beneath a build in its place when it is chosen for the
build, flashed over USB or installed by an update. A board that has one
boots MBR, bootloader, then the application, and its
settings page is written as a `.uf2` flash leaves it, with the application's
CRC left unchecked. An update over Bluetooth runs at the emulated radio's
pace, about a kilobyte a second of host time, which is slower than a real
board. A blank board for a web flasher is that bootloader alone. The Heltec
T114's bootloader draws on its display at start-up and the emulated board
shows nothing there: the transfers complete, but nothing models the panel on
the bus the bootloader uses.

Three of those five advert once and then report their channel busy for the rest
of the run. That is tracked separately and is not a SoftDevice problem — a board
on the same emulator with the same boot chain relays correctly.

#### 3.2 The SX1262 model is functional, not cycle-accurate

The peripheral answers `GetStatus`, accepts configuration and carries frames.
The BUSY line now exists rather than being absent — RadioLib spins on it and
gets an answer, which is what let the QEMU boards get as far as they have — but
it is never asserted with real timing. Still unmodelled: BUSY assertion timing,
DIO1 interrupt latency, TCXO startup delay, image calibration time and FIFO wrap
semantics.

**Consequence.** Firmware bugs in radio state-machine timing — the class that
bites hardest on real boards — will not reproduce. This also means the
emulated/native cross-check (MSIM-40) currently compares two things that agree
by construction on timing, which weakens it.

#### 3.2a An emulated node has no reproducible timing, and the run says so

Determinism is a feature everywhere else here: the noise is counter-based, the
boot stagger is derived from the run seed, and a native node's clock is handed
to it by the engine's tick rather than read off the host. A node running in an
emulator is outside all of that, and structurally rather than by oversight.

Its firmware is a published image. There is nothing in it that could receive a
tick, so what acknowledges the engine is the chip model on our
side of the socket, and the acknowledgement means the message was handled, not
that the guest has reached that instant. The guest is meanwhile running against
QEMU's or Renode's own clock, under neither `-icount` nor a Renode quantum, so
how much firmware executes between two ticks is decided by this machine's load.

**Measured.** One `Generic_E22_sx1262` repeater, seed 4417, three runs after a
discarded warm-up boot, the engine stepped 10 ms at a time against the wall as
the workbench itself steps it. Its first transmission landed at **49.83 s,
45.72 s and 55.86 s** of simulated time: three different answers, a spread of
10.1 s, where a native node answers with the same instant every time
(`TestRadioStackIsDeterministic`). `TestLiveEmulatedTimingIsNotReproducible` in
`internal/sim/engine` is that measurement, and is the harness for anybody who
sets out to close the gap.

The resolution of the harness matters, and is worth knowing before anybody
repeats this. A first attempt stepped half a second at a time and slept through
it, which stamps every frame arriving during the sleep with the first instant of
the next stretch: two of its three runs then reported the same millisecond and
the third was 21.5 s away, which reads as an occasional glitch rather than as
what it is.

Two smaller sources sit behind the same wall and would have to go with it: the
GPS feed emits a sentence a real second rather than a simulated one, and a
native node is handed a seeded identity on its command line while an emulated
one generates its own on first boot.

**Renode lockstep, a first step (#774).** With `MESHBENCH_RENODE_LOCKSTEP=1`
an nRF52 board under Renode no longer runs free. A clock entry in the
machine's own virtual time ticks the chip once a millisecond and holds the CPU
there until the engine asks for the next one. Renode's virtual time comes from
the instructions executed and idle time is skipped, so the CPU and the chip
step with the engine. The machine's random numbers, which the RNG peripheral
answers and MeshCore draws its jitter from, are seeded from the node.
Measured: two RAK_4631 repeaters, two idle runs, gave byte-identical event logs
and identical chip counters.

It does not yet make the run reproducible, and `sim.state` still says so.
Console input reaches Renode's UART over a socket, on the wall clock, so the
lines provisioning types at boot and any `console.type` land wherever the
machine happens to be. A third run with every core busy diverged for that
reason. It also costs about five times real time for two boards on this
machine. Running free has its own cost, and it is not only reproducibility: the
CPU's clock falls behind the chip's whenever the host cannot keep up, and the
firmware's timers stretch against the channel by the same ratio. Two SenseCAP
Solar boards on a two-hop route ran at 42-53% of engine time and forwarded
logins tens of seconds late. The Radio tab's "firmware clock" row and
`nodes.stats`' `firmware_clock` show the ratio, so a run affected by it can be
told apart from a firmware that is slow.

The same switch holds an ESP32 under QEMU, from MeshBench's QEMU build
`v9.2.2_meshbench_sx1262_17` on. With an older one the board gets `-icount` but
runs free. The board runs under `-icount`
(four nanoseconds an instruction, idle time skipped), and the fork's SX1262
device ticks the chip on that clock and holds the CPU at each millisecond the
engine has not granted. MeshCore never lets an ESP32 sleep, so every one of
those 250 million instructions a second is emulated, and a held Heltec V3
repeater runs at about 0.4 times real time on this machine against an nRF52's
2. A register read from the middle of a translated block sees the instruction
count as of the block's start (`exact-io=off`), at most a microsecond or two
early, where the QEMU build offers it. Whether two ESP32 runs come out byte-identical has not
been measured, and the console has the same wall-clock problem, so `sim.state`
says not reproducible for these too. On Windows the
hold needs MeshBench's QEMU build `v9.2.2_meshbench_sx1262_31` or later; an older one
warns and runs free. Gating the console by virtual time is what remains.

**An emulated board's processor is priced from its datasheet, not measured.**
The emulator counts instructions; the current each costs is the maker's
figure. The nRF52840's comes from Nordic. The ESP32-S3's comes from Espressif's
table: 65.9 mA running and 47.6 mA idle in WAITI at 240 MHz with peripheral
clocks on. The original ESP32's datasheet gives only a range, 30 to 68 mA, and
its ends are used. The other radios draw nothing: an ESP32's Wi-Fi is modelled
as a network but not as a current, and Bluetooth not at all, so a build that
uses them, such as a Wi-Fi or Bluetooth companion, reads low. **RAM used** is a high-water mark: data RAM is
filled with a marker before boot, and every byte the firmware has written since
counts, including heap it later freed.

**Consequence.** A run containing an emulated node can be compared with nothing
but itself, so a firmware A/B with an emulated arm is not measuring what it
appears to. That is now said rather than left to be discovered: `sim.state`
answers `reproducible` and `not_reproducible_why`, `experiment.start` answers
the same pair and puts it in the status line, the sweep panel prints it beside
the cost estimate before the run starts, and the results panel repeats it above
the table. Use native for anything being compared.

---

## Sections 3.3 to 4.3

#### 3.3 Native nodes cannot catch anything architecture-dependent

A native node is x86-64 or arm64, 64-bit, with a different `int` width in
places, different alignment and a different FPU.

**Concretely**: the bug that blocked the ARM port for hours was the Cortex-M4F
powering up with its FPU disabled. A native node cannot express that bug. This
is the whole reason both backends exist, and it is why native being ~3300×
faster is not a reason to delete the emulated one.

#### 3.4 Both board families run; the front-end path is thin

nRF52840 under Renode and ESP32 under our QEMU fork, which now does model the
SX1262 — `hw/ssi/sx1262` forwards SPI to the same `VirtualSX1262` a native node
clocks, so an emulated node and a native one are the same radio. The wall this
section used to describe is gone.

The front-end module — the amplifier deciding how much power actually reaches
the antenna — is where this is still thin. The enable line crosses into the
model as a GPIO (`radio-fem`), and `Generic_E22_sx1262` exercises it under QEMU:
the module is switched in to transmit, and the board's output changes by the
gain its profile declares.

**This section used to say the Heltec T096 could not be run at all.** It runs,
under Renode, and passes every column of the board check except the front-end
one — which is the column that matters for it. The T096 is the board of the
transmit fault MeshCore 1.17.1 fixed: firmware that never raised the enable
line, so the PA's output went through the module's isolation instead of its
gain. Renode's nRF52840 platform does not drive the pin that board's module
hangs off, so the fault class is now *nearly* reproducible rather than out of
reach — one emulator can show it, and the board it actually happened on is on
the other one.

No fixture shipping today contains a node with a front end at all: every node in
the Scotland and Fife fixtures is a RAK4631, which has none. The front-end path
is exercised by the board check and by no scenario a user runs.

#### 3.5 The board's other radios: Wi-Fi and Bluetooth reach the workbench, and Wi-Fi this computer's networks

Every ESP32 part carries Wi-Fi and Bluetooth. The simulator's radio, the one
the mesh runs on, is the LoRa transceiver on the board's SPI bus; neither of
the others is on that air.

**Wi-Fi is modelled as far as one network inside the emulator.** The MAC is
lcgamboa's model, and Espressif's PHY blob is answered at the analog bridge
(`0x6000E000` on the S3) and the other blocks it waits on, so calibration
returns. Without that it waits for ever: measured on a LilyGo T-Deck running
wadamesh, **15,523,974 reads of one register**, the handheld frozen on its boot
logo. On that network the board sees one access point, the workbench's, which
answers to whatever name the board asks for, runs WPA2 with the password it
finds in the build or in the board's saved settings (its flash, read again at
every join, so a network set from the board's console is joined too), and
hands out an address. A board that runs an access
point of its own, as MeshCore's `start ota` does, is reached the other way.
Either way, what the board offers is forwarded to a loopback port on this
computer, and `wifi.state` says where.

What the board reaches is one switch, `wifi.set`, off by default. Off, the
board's own connections go nowhere. On, they go out through this computer
as a phone's do on a hotspot: to this computer at the network's `.2`, and to
whatever this computer reaches, the internet included. That is QEMU's own
user-mode network address translation, the same on every operating system,
with no adapter and no privileges. Nothing on those networks can connect in
to the board, and the emulator's network is fixed when it starts, so the
switch restarts a running board. Measured with the MQTT observer build on a
Heltec V3: network and broker set from its console, it joined, set its clock
over NTP, and its MQTT `CONNECT` reached a listener on this computer; with the
switch off, nothing did.

What it is not: there is no air between the board and the access point, so no
signal strength, interference, retries or range; there is one access point,
not a scan of a neighbourhood; and two boards do not see each other over
Wi-Fi, only this computer and what is beyond it. Data frames
pass in plain text behind the handshake, with the encryption the hardware
would do taken as done, so a fault in a firmware's own encryption path would
not show here.

The Device tab says it on every board whose MCU is an ESP32: *Wi-Fi - the
workbench's network, and this computer's when let out (wifi.state, wifi.set);
Bluetooth - the workbench as the phone only (bluetooth.state)*. It is derived from the MCU rather than declared per
board, so it cannot go stale as boards are added.

**Bluetooth is modelled as far as the workbench, playing the phone.**
Espressif's controller is a closed blob driving radio hardware nobody has
documented, so it is not run. The firmware's calls into it are sent instead to
a small controller in the emulator, which carries the host's HCI packets to the
workbench, and the workbench answers as the controller would. Its entry points
are found in a published image by signature, taken from symbol builds of the
same framework: arduino-esp32 2.0.17, which MeshCore's ESP32 builds use, the
arduino-esp32 3.3 on ESP-IDF 5.5.5 that Meshtastic 2.8's use, and the Zephyr
that ZephCore's use. A build published as a Bluetooth
one on a framework with no signatures is refused before it boots, with the
reason. Any other build with a controller nobody here has signatures for
starts without Bluetooth, can stop when it turns its own on, and says so on its
Bluetooth card (`bluetooth.state` answers `unknown`). MeshCore's BLE companions
on the Heltec V3 and the T-Beam, ZephCore's on the Heltec V3, V4 and Tracker V2,
the LilyGo T3S3 and the T-Beam, and `mesh-rs`'s on the T-Deck pair with their
PIN and answer the companion protocol over it.

Firmware written in Rust on `esp-radio`, `mesh-rs` among it, calls the
controller library itself rather than through ESP-IDF, and hands it a table of
the operating system calls it may use. Those calls have signatures of their own,
from one version of the library: a build on another can be one MeshBench does
not know.

A board may draw a new PIN for each pairing as it starts, as `mesh-rs` and
Meshtastic do. The workbench then asks for it once the board shows it
(`bluetooth.connect` with `ask`, then `bluetooth.pin`). Meshtastic's link leads
nowhere here all the same: the protocol over it is not MeshCore's.

What it is not: there is no air, so no signal strength, interference or range;
the one central is the workbench, so the board never sees a scan request from
anything else; and the link's encryption is done where the controller would do
it, so a fault in the hardware's own path would not show.

#### 3.5a Which wire an application's console is on, and what happens when it is the wrong one

An ESP32-S3 board built with `ARDUINO_USB_CDC_ON_BOOT` puts Arduino's `Serial`
on the chip's own USB port rather than on UART0, and two controllers share that
port: the fixed USB Serial/JTAG one, and the USB OTG one that the firmware
drives itself (`ARDUINO_USB_MODE=0`). Both are modelled. A board that uses the
wrong wire reads as one that starts, transmits, and answers nothing typed at it.

The OTG controller is modelled as a device with a computer on the other end of
its cable, which enumerates it and opens its first CDC ACM port. A firmware that
presents something else, a keyboard or a drive, is enumerated and then left
alone. Isochronous transfers, suspend and host mode are not modelled.

Which port a board uses is recorded with the board
(`QEMUWiring.ConsoleOnUSB`). UART0 is still logged separately on those boards —
the *boot* source in a node's Console tab — because the ROM prints there before
any of this is configured, and that output is what says whether a board started
at all.

**Where this can still be wrong:** the flag is a property of the *build*, not
of the silicon. A board's profile records what MeshCore's own variant does. An
imported firmware compiled the other way round will have its console on the
wire the profile does not name, and will read as silent. The Console tab's boot
source is the check: if the ROM banner is there and nothing follows it, the
console is on the other wire.

#### 3.5b What a firmware may still walk into, and what happened when one did

The emulated ESP32-S3 answers a great deal that it does not model, and the
answers are per register rather than blanket, because the two conventions are
mixed — some waits end when a busy bit clears and some when a done bit sets.
That table grows as firmware finds the gaps in it, and it grows by measurement.

Running `mesh-rs`, an ESP-IDF v5.5 firmware for the T-Deck, found four things
in one sitting, each hiding the next: a PSRAM model that indexed backwards on
an address with its top bit set and took the emulator down with it; a command
register on the analog bus that a newer PHY blob uses and the table did not
answer; an RSA accelerator that handed a zero modulus to libgcrypt, which
aborts the process; and a timer group that divided by a zero prescaler, which
the watchdog beside it had guarded against for years. All four are fixed.

Three more followed, and the first of them was the black screen itself. The RF
front end's registers were declared four bytes at a time, and a narrower access
is not a slower access: QEMU refuses it and the guest takes a fault. `mesh-rs`
reads one of those registers a byte at a time, masks a bit and writes it back —
an ordinary read-modify-write — and took that fault on its first attempt, after
which its handler faulted on its own stack and the board disappeared into a
storm of double exceptions with nothing printed. The SYSTEM block also forgot
everything written to it, so every `REG_SET_BIT` on a peripheral clock-enable
was a no-op. And the second core ran from the moment the machine came up, so it
sat in the ROM's "wait for somewhere to jump" loop and took the first word
written to the message register — which for this firmware is a message, written
long before it starts a core.

**Where it reaches now:** it boots, brings up its PHY and its PSRAM, draws one
whole 320×240 frame to the panel, and speaks its own framed protocol on the USB
port. Then it raises a software interrupt with `wsr.intset`, restores `PS` to
let it in, and its own interrupt entry faults — an unending storm of double
exceptions with a stack pointer descending 256 bytes a time. Measured with no
peripherals attached, so it is not the panel, the card slot, the keyboard or
the touch panel. It never reads the touch panel at all, where a working build
reads it 56 times in the same window.

**It stops on one instruction.** Printing `EXCCAUSE` at every exception ends
the search: the software interrupt is delivered with a valid stack
(`exccause = 4`), and the very next event is a double exception with
`exccause = 32` — CoprocessorDisabled — at `0x40378b04`, which disassembles to
`rur.fcr`: reading the floating-point control register, inside the firmware's
own context-save, two instructions after it saves the MAC16 accumulators.
`CPENABLE` is zero, so it traps; a trap inside an exception vector with
`PS.EXCM` set is a double exception, which re-enters the same vector and
reaches the same instruction. Forty-three thousand of them in eighteen seconds,
and not one ever handled — nothing enables the FPU.

Everything else this firmware appears to do is downstream of that loop: the
stack walking out of RAM, the twelve million rejected writes, the single frame
drawn and then silence.

**The emulator was wrong about it.** Its core model starts with `CPENABLE` at
zero, as the ISA's own default is, and Espressif documents no reset value for
either part. Firmware built three ways uses the unit before turning it on and
runs on real boards: this one in its interrupt entry, an Arduino build in a
constructor, and ZephCore's Zephyr builds in their main thread. So an emulated
ESP32 or ESP32-S3 starts with the unit on. What that hides is a firmware that
forgets to turn the unit on where a real chip would have it off: nothing here
can catch that, because nothing published says when the real chip has it off.

**Where that firmware stops now.** Past the trap it brings up PSRAM, resets the
display controller, and initialises a card completely — CMD0, CMD8, CMD58,
CMD16, CMD9, CMD10, ACMD51, ACMD13, with the CSD and CID read back as data
blocks, where before it died at CMD8. It then survives its own interrupt
dispatch, which it did not: the machine's interrupt matrix laid every address
in its window out as a map register, so the four status registers at 0x18C —
the ones a firmware reads to learn *which* peripheral interrupted it — returned
map bytes. That firmware recognised nothing in them and called a null handler,
thirteen jumps to address zero per run, ending in a panic. With the registers
answering, both are zero.

It still does not draw. It sends the display's SWRESET and never follows with
SLPOUT, so the panel stays dark and the Device tab shows a black screen. What
is known about that: its executor is alive and being woken — the timer group
fires and is dispatched, and the alarms it sets halve repeatedly, which is the
shape of something retrying with a backoff. Its SD card work finishes and then
no further byte crosses the SPI bus. The delay a display needs after a software
reset is 120 ms and guest time reaches several seconds, so it is not waiting on
that clock.

One thing worth knowing before chasing it: **guest time here runs about fifty
times slower than the wall clock** — measured at 2.66 seconds of emulated time
in 150 seconds of real time on this machine. A firmware waiting on a long
timeout will look hung long before it is.

The stock MeshCore image for the same board is the control: it runs the whole
ST7789 sequence — SWRESET, SLPOUT, COLMOD, MADCTL, CASET, RASET, INVON, NORON,
DISPON — and draws, on the same machine, in the same run configuration. So the
panel model, the SPI wiring and the board profile are all right; what remains
is inside the closed firmware, which stops in a panic handler of its own before
it reaches SLPOUT. See §3.5d.

Treat anything measured under that switch as measured on a machine that is
lying about a register: a firmware which genuinely mismanages its floating
point enable is flattered by it rather than caught. It exists to make the next
fault visible, not to make a board work.

**Seven explanations were tested and disproved** getting here, all by
measurement: the interrupt's core configuration, the MMU flag bits, the MMU
page numbering, PSRAM pages past the end of the fitted part, the fabricated
Bluetooth memory block, the rejected writes themselves, and interrupt delivery
timing.

#### 3.5c Third-party firmware and the flash a filesystem is kept in

Two firmware families run under emulation besides MeshCore's own build, and for
a while neither could keep a file — nor could MeshCore. Every filesystem read
on every ESP32-S3 board came back two bytes late: an erased sector read as
`00 00 ff ff ...`, a freshly written superblock read back as garbage, and
LittleFS and SPIFFS both refused to mount or format.

The cause was in the emulator, not any of the firmware. The flash controller
and the flash chip model disagreed about the read's dummy phase: a quad I/O
read clocks its dummy cycles on four lines, and the controller counted them as
one bit each, so it sent one dummy byte where the chip expected three and every
data byte after arrived two places late. The application itself was untouched,
because it executes through the cache — which reads the image directly and never
goes down the controller's data path — so every board booted and nobody noticed
that nothing could be *kept*. Fixed in the fork by counting the dummy phase at
the width of the read.

What runs now, each measured on the board's own profile:

| firmware | board | result |
|---|---|---|
| MeshCore 1.17.1 companion | LilyGo T-Deck | boots, formats SPIFFS, reaches its home screen (node ID, message count, "Connected"), answers a USB companion query, and keeps its identity across a reboot |
| MeshCore 1.17.1 repeater | Heltec V3 | formats SPIFFS, radio active, same Repeater ID on the second boot as the first |
| Meshtastic 2.7.26 | LilyGo T-Deck | boots, PSRAM, I²C, draws; LittleFS formats and mounts clean on the second boot |
| Meshtastic 2.7.26 | Heltec V3 | the same, on the GigaDevice flash model |

A first boot on wiped flash now spends real time formatting, because the format
actually happens — at this machine's emulation speed, minutes for a multi-megabyte
partition. It is done once; the flash persists, so the second boot mounts
immediately.

**The T-Deck companion's screen is a status display, not an on-screen menu.**
The `companion_radio_usb` build reads only its GPS switch and one button; it is
driven over USB (or BLE on the BLE build), and shows node ID, unread count and
link state on the panel. On-screen navigation belongs to the GUI-first builds,
which are a different image.

#### 3.5d mesh-rs on the emulated T-Deck

The open-source Rust `mesh_rs` companion runs on the emulated T-Deck: it draws
its screens, takes the trackball and its button, transmits and receives, plays
its tones to nobody, and pairs over Bluetooth. Touching the screen has shown no
reaction, and whether that build reads the touch panel at all has not been
established.

Its XIAO ESP32-S3 companion starts and advertises over Bluetooth, and no
pairing with it has completed: it asks for a PIN, the board has no screen, and
the connection is dropped for 123456. Its USB port carries its log and answers
every companion command as unsupported, so there is no other way in.

#### 3.5e wadamesh, and the state of the third-party bring-ups

wadamesh (an older Arduino/ESP-IDF companion build, distinct from the Rust
mesh-rs) **boots and runs** on the emulated T-Deck: NVS, PSRAM, touch
detection and the main loop all come up, and it polls the GT911 touch panel
actively. It is not stuck — what looked like a hang is its main loop reading
the battery ADC every iteration.

Two rough edges, both fidelity rather than correctness, and neither introduced
by the fixes above (no input, touch, keyboard or GPIO code was changed):

- **The ADC calibration eFuse is modelled, and the battery meter is the
  inverse of the firmware's own curve.** A real ESP32-S3 has ADC calibration
  burnt in eFuse BLK2 at the factory (`BLK_VERSION_MAJOR` at bit 128 = 1 for
  "ADC calib V1"); a blank block made `esp_efuse_rtc_calib_get_ver()` return 0,
  so `esp_adc_cal_characterize` logged *"No calibration efuse burnt"* / *"cal-
  ibration efuse version does not match"* — on every reading, for a firmware
  that reads the ADC in its loop. The emulated S3 eFuse now seeds
  `BLK_VERSION_MAJOR=1` (`esp32s3_efuse.c`), so the firmware takes the
  calibration path and the log is quiet. The ADC diffs are left zero, which the
  firmware reads as the baseline V1 curve (ADC1 init codes 1850/1940/1940/2010,
  cal points 3200/2400/1700/900 at 850 mV).

  That curve is **not** the linear default the uncalibrated fallback used, so
  burning the version alone would have shifted every S3 board's reported voltage
  — by about +15 %, measured. So it is a coordinated change: `batteryMeter`
  encodes the raw as the *inverse* of that exact curve (transcribed from
  esp-idf's `curve_fitting_coefficients.c` and `esp_efuse_rtc_calib.c`),
  evaluated at the voltage the board's halving divider puts on the pin. The
  firmware reads the true cell voltage back — more consistent than before, since
  every S3 firmware now shares one calibration curve rather than its own
  uncalibrated fallback. The battery meter is on ADC1 at 12 dB (atten 3), whose
  3300 mV pin full scale is what each board's `FullScaleMV` divider is stated
  against. `TestBatteryMeterReportsTrueVoltage` and the curve round-trip tests
  hold it to the firmware's arithmetic.
- **The first-boot filesystem format is slow**, because it happens in real
  time at emulation speed — the LittleFS/SPIFFS format a firmware does on a
  blank partition or SD card can take tens of seconds of guest time, which is
  minutes of wall clock. It is a one-time cost: the flash and card persist, so
  the next boot mounts at once. A workbench boot-offset check can time out
  during that first format; the firmware keeps running behind it.

The images tried on the T-Deck stand as: **MeshCore** works fully (companion
flow, screen, identity); **Meshtastic** boots, mounts LittleFS on the second
boot, and draws its full UI; **wadamesh** boots and runs with the rough edges
above; **mesh-rs** runs (§3.5d). The remaining gaps are firmware-side or
emulation-fidelity limits rather than emulator faults on any path that could be
verified.

#### 3.6 Forwarding policy is ours, not the repeater application's

The native node links MeshCore's *library* — `Mesh`, `Dispatcher`, `Packet`,
`Identity` — which is where routing, retransmit timing, duty-cycle accounting
and CSMA live. It does not link the repeater *application*.

That matters for exactly one method. `MyMesh::allowPacketForward` in
`examples/simple_repeater` enforces region transport codes, a configurable
loop-detect table and several hop caps, and it needs Arduino preferences, an
RTC and a filesystem to do it. Our node implements that method's essential
half: flood packets forward until the hop cap.

**Consequence.** Relay *timing* is MeshCore's, and so is every decision about
when the channel is clear. Relay *eligibility* is ours, and a network whose
behaviour depends on region scoping or on the stricter loop-detect settings
will behave differently here. Without any override the base class refuses to
forward at all and a flood stops dead at the origin's neighbours — which looks
exactly like a network with no repeaters configured, so this is not something
that can simply be left out.

#### 3.7 Between the phone and this computer, the Bluetooth is the computer's

A phone reaches a node over Bluetooth through this computer's own adapter
(`internal/app/benchble`): the adapter advertises MeshCore's companion service
and carries each frame to and from the node's companion port. For a node built
for this computer that companion is MeshCore's own serial companion; for an
emulated board running a Bluetooth companion build it is the board's own
Bluetooth serial service, reached over the workbench's link to the board
(`bluetooth.connect`) - so the firmware's Bluetooth code is exercised, but the
radio link the phone itself uses, its pairing and its timing are the
computer's, not the board's. Windows advertises under the computer's own name.
One node is on the computer's Bluetooth at a time.

---

### 4. Things that are right but narrowly

#### 4.1 Airtime is an estimate the firmware makes, not a simulator shortcut

Worth being explicit, because it looks like a shortcut in a simulator that
models actual waveforms. How long a transmission occupies the channel is decided
by the samples the engine generates — nothing consults a formula for that, and
the node is *told* when its waveform ended rather than timing itself.

`getEstAirtimeFor()` is separate: a pure virtual MeshCore calls **before**
transmitting, to size its CSMA backoff and spend its duty-cycle budget. Real
hardware answers it with RadioLib's `getTimeOnAir()`, so we answer it with the
same calculation, checked against the Go one (MSIM-42). An estimate the firmware
makes about itself, faithfully reproduced.

The rest of the timing chain is weaker. CAD timing
and the AGC reset interval are still the firmware's own numbers running against
a channel that does not model what those mechanisms are for. The noise floor it
calibrates is the power in its channel, from chip model 1.11; an older one gives
a quiet channel's noise whatever is around it.

Time on air follows the modem settings a node's chip reports. Until the chip has
reported, the network's settings stand in. A node on another frequency is given
the difference in free-space loss, and not a new path over the ground.

A frame's header, CRC and low data rate optimisation follow what the chip
reports too. Two radios that set them differently cannot read each other. A
receiver expecting no header is taken to have been told the right length.

#### 4.2 `isInRecvMode()` is what the node can observe, not what the channel knows

The native node reports "listening whenever not transmitting". A real node is
also deaf during calibration, during mode transitions, and briefly after an
interrupt. Reachability is therefore slightly overstated.

A radio finds each packet by its own preamble, so one that starts listening half
way through a packet does not know it is there and may send over it, as a real
one may. An emulated board left to run free of the simulation's clock is told
only that the channel is busy. It hears a packet from any point, and so waits
its turn more often than a real board would.

#### 4.3 Position uncertainty is modelled at import, not propagated everywhere

CoreScope positions carry an uncertainty. It is stored and displayed, but it
does not yet widen every downstream result the way HAM-34 does in hamreach.

---

## Sections 6 to 8

### 6. Not yet built

Specified and ticketed, with nothing running behind them:

| | |
|---|---|
| Antenna filters against interference | MSIM-21 — the emitter model exists (MSIM-20); per-emitter emission masks and receive filters do not |
| Instrumented firmware builds | MSIM-26 |
| Shadow mode: live model-versus-reality | MSIM-33 |

Built since this list was first written: the desktop application (MSIM-10), the
terrain cut-through view (MSIM-11), coverage rasters and planning (MSIM-34/35),
terrain and boundary download (MSIM-38/37), the firmware catalogue (MSIM-13),
the provider interface with CoreScope, Beacon and MQTT (MSIM-30/31/32), battery
and solar (MSIM-19), external interference (MSIM-20),
the validation harness (MSIM-28), replay (MSIM-27), board profiles (MSIM-18),
the multi-node console (MSIM-25), the emulated/native cross-check (MSIM-40), a
command line covering all of it (MSIM-23), the separate MIT repository for our
MeshCore builds (MSIM-39, `MeshBench/meshcore-native`, public since 9 August)
and the resource manager over everything downloaded at runtime.

#### What the application does not do yet

**This section used to say the application had no map, and that this was the
largest remaining product gap. It has one.** Nodes project onto terrain as
points with a glyph per role, the basemap, hillshading, buildings, links and the
coverage raster are all layers that can be turned on, and a pair of nodes gives
both margins and the terrain cut-through that explains the verdict. The entry is
kept, struck through rather than deleted, because it was wrong for long enough
to be worth admitting.

~~**The largest remaining product gap is now the boards.** Ten are described in
`internal/world/scenario`, and as measured on 20 August exactly one,
`Generic_E22_sx1262`, passes every capability the board check asks of it.~~
**Ten of the twelve pass every column, measured on 4 September**, including the
three nRF52 boards that used to advert once and go quiet and the two ESP32-S3
boards that used to assert inside ESP-IDF startup. Every one of them forwards
somebody else's packet, judged at the board itself. The table is in the README
and on [Emulating a board](emulation.html#which-boards-have-been-run).

Struck through rather than deleted for the same reason as the map above it: it
was the honest answer for long enough that quietly replacing it would be the
wrong kind of tidy.

- ~~**Three nRF52 boards advert once and never again** (RAK4631, Xiao nRF52,
  Heltec Mesh Solar). All three report the channel busy, which is what a frozen
  clock would look like to CSMA.~~ All three flood now. The channel-busy reading
  was real, and had two faults stacked behind it, neither of them the clock: the
  CryptoCell model read modular operands too narrow, and undriven inputs read
  low, which the firmware took as a button held down. They masked each other.
- ~~**Two ESP32 boards boot and then assert inside ESP-IDF startup**
  (Xiao S3 WIO, Heltec V3).~~ Both boot and flood. The assert was a flash
  quad-enable bit; the radio that stayed silent afterwards was a different SPI
  controller with a different register layout, and a strapping pin reading low.
- **One cannot be run** (Heltec V2). Its radio is an SX1276, and the chip
  modelled here is an SX1262.
- ~~**No emulated board has a console**, because the firmware talks to `Serial`
  — USB CDC — and neither emulator platform models USB.~~ Both platforms model
  it now: the ESP32 boards over USB Serial/JTAG, and the nRF52 ones over
  `NRF52840_USBD`, which a published RAK4631 repeater image enumerates and then
  answers a typed `ver` through. What is still true is that a board whose
  profile names the wrong wire reads as silent rather than as misconfigured.

~~That is the gap a new user meets first: they own a board, and the odds are it
is not one of the three that work.~~ The odds are now that it is one of the ten
that do. What has not changed is the cost: each emulated board is its own
emulator process, so a mesh of them is a handful of nodes rather than a network,
and anything being measured runs on native firmware instead.

- **Panels cannot be dragged into a layout of your own.** They change size, and
  the map, its tabs, nodes and panels open in windows of their own, but the main
  window's parts stay on the sides they start on.
- **On a Wayland desktop a window comes back at its size and not its place.**
  Wayland tells an application nothing of where its windows are. X11 and macOS
  do, and there a saved arrangement puts them back where they stood. Windows
  has not been measured.
- **A screen whose backlight is off is drawn as if it were lit.** The picture is
  what the firmware last drew, and the backlight is a separate pin that is not
  modelled. A touch firmware that puts its screen to sleep ignores the panel
  until a button wakes it, and only the line under the picture says so.
- **A breadboard node's own window has no wires, battery or panel in it.** Those
  belong to the drawing, which is the main window's.
- **Two boot settings a script can give do nothing useful**, and so have no
  control: `stagger_ms` never changes when a node starts, and no MeshCore source
  checked here knows the command `advert_hops` sends.

---

### 7. Unvalidated, which is different from unbuilt

**This section used to say the RF model had never been checked against a real
observation at all.** That is no longer true, and being precise about which half
has been checked matters more than the headline did.

**Checked against real air:** the bit-level conventions. Frames captured off a
real SX1262 over `rtl_tcp` on 18 August were demodulated offline and solved for
the sync-word chirps, the Hamming parity equations and the CRC's last-two-bytes
quirk — all three of which were wrong here before that session and are now held
by golden vectors carrying their own provenance. If our encoder drifts from what
that chip actually emitted, the suite says so.

**Checked against real observations:** the reporting bounds. The +15 dB
reported-SNR ceiling and the 0 to −127.5 dBm RSSI range come from 1,992 real
ScotMesh receptions rather than from a datasheet.

**Not checked against anything real:** the part that matters most to a planner —
*whether a link the model says will work, works*. Every propagation component is
tested against a published reference (ITU-R P.526, Semtech's sensitivity
figures, RadioLib's airtime) and the GPU against its CPU twin, but no predicted
margin has ever been compared with a packet that did or did not arrive on a real
hill.

The harness for exactly that comparison exists — `internal/study/validate`,
MSIM-28. It takes observed receptions, reports bias, spread and percentiles,
counts every exclusion, and refuses to treat a silent receiver as a negative
observation. What it has never had is data. Running it against a real CoreScope
or Beacon export remains **the single highest-value unfinished item in the
project**, and nothing else on this list would change more numbers.

Until it does, the propagation numbers are "correct according to the textbook",
which is not the same as "true on the hill above Aberfeldy".

**Power, checked once, and high when the processor never sleeps.** An emulated
board's draw is priced from what its radio and processor did: the share of
time the processor ran, at the chip's datasheet current, and the radio's time
in each state. One real figure exists to hold it to. MeshCore's pull request
for nRF52 sleep (#1562) measured a board at 6-7 mA with `powersaving` off and
5 mA with it on, with no traffic. The same firmware, emulated, reads 8.6 mA and
5.4 mA. With power saving on, the model is close. With it off, it is about
1.5-2 mA high, because a processor that never sleeps is priced at the
datasheet's full running current, which a real one spinning in its loop does
not draw. A comparison of power saving off against on therefore shows a
saving about 1 mA larger than the board would, and a firmware that keeps its
processor busy reads worse than it is.

---

### 8. Legal and licensing

**This section previously said no licence had been chosen, that there was no
`LICENSE` file, that attribution did not exist, and that the MeshCore build repo
had not been created. All four were true when written and none of them is true
now.** It is recorded here because a document about honesty that has quietly
gone stale is the failure mode it exists to prevent.

- **MeshBench is GPL-3.0-or-later**, decided 14 August 2026. The reasoning is in
  `docs/licence.md`: what is linked into this binary is permissive throughout,
  MeshCore is a separate process fetched at runtime rather than linked, and the
  emulator forks are aggregated beside the binary rather than combined with it.
  The one dependency that needed a decision — `eclipse/paho.mqtt.golang`, which
  was EPL-2.0 *or* EDL-1.0 — was taken under its EDL branch for as long as it
  was there; it backed an MQTT feed no user could reach, so it was removed
  rather than kept unused, and `tools/licgen` still fails the build if a future
  dependency arrives under EPL alone.
- **Attribution is generated and enforced, not maintained by hand.**
  `tools/licgen` walks the build graph of `./cmd/meshbench`, reads every linked
  module's licence out of the module cache, and **fails the run** on a module
  whose licence it cannot name — the enforcement is the build, not a review. The
  curated half (the forks, the bundled native pieces, what is downloaded at
  runtime, the data sources) lives in `docs/licences.json` with its texts checked
  in beside it, so generation needs no network. Every bundle carries a `LICENCES`
  directory of the texts, the workbench embeds the same inventory as a licence
  window, and the release pipeline runs `licgen -require-project-licence` before
  it will publish.
- **Map data attribution is drawn where the data is shown.** Each basemap layer
  carries its own attribution string and the map renders it; that is an ODbL and
  CARTO requirement rather than a courtesy, and it is why the field is not
  optional on a layer.
- **The source offer is met twice over.** GPL-3.0 §6 obliges a recipient of a
  binary to be able to get the corresponding source. The repository is public,
  so the source of any release is already beside the binaries at the same tag;
  every release also attaches `meshbench-source.tar.gz`, which pins the
  exact tree the binary came from rather than a tag somebody could move.
- **`MeshBench/meshcore-native` exists and is public**, under MeshCore's own MIT
  terms. That is where MeshCore is compiled; nothing of it is linked here.

**What is genuinely still open:**

- **Contributions.** Alex holds the copyright alone, which is what keeps
  relicensing possible. A substantial outside contribution freezes that unless it
  arrives under a CLA, and there is no CLA and no `CONTRIBUTING.md` saying so.
  Decide before merging one, not after.
- **Nominatim's usage policy.** Boundary lookup calls the public OpenStreetMap
  Nominatim endpoint. The *data* licence is settled — ODbL, attributed — but the
  endpoint's own rate limits and identification requirements are a separate
  obligation that has not been checked against what the application actually
  sends.
- **The Ofcom worry recorded here was hypothetical and remains so.** No Ofcom
  register data is ingested anywhere; the only mention is a comment naming it as
  a place a person might look up a real site's ERP. There is nothing to resolve
  until something actually reads it.

---

## What this is good at

### What this is good at

For balance, because the list above is long and the tool is not weak:

- Rural, line-of-sight-ish, hilltop-to-hilltop VHF/UHF paths over real terrain,
  with honest diffraction — the case it is built for.
- **Why** a link failed, not just that it did: the terrain cut-through, the
  Fresnel intrusion and the link budget are all inspectable.
- Comparative work — *this mast versus that one*, *five metres higher*, *SF10
  versus SF12* — where systematic optimism largely cancels between the two
  answers being compared. This is most of what a planner actually does.
- Real firmware behaviour: routing, flood suppression, duty-cycle policing and
  CSMA are MeshCore's own code, not a reimplementation of it.

The systematic biases are almost all in one direction, which makes them usable:
**treat a MeshBench result as a best case.** If it says a link will not work,
believe it. If it says a link will work marginally, go and measure.

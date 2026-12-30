# Shortcomings

What MeshBench does **not** model, does not model well, or has not yet been
checked against reality. Everything here is known; none of it is a bug report.
Ordered by how likely each one is to change a decision someone makes on the
strength of a simulation.

**The short version.** Relative answers are better than absolute ones. A link's
own figure can be 20 dB out either way, because one loss for the whole network
stands in for its trees, buildings and masts (§1.3). What the radio does with a
given signal is much closer than that (§2). An imported network is silent and
quiet until you say otherwise (§1.10). Before trusting an absolute answer,
compare the network with what was really heard: **Against the real network**, or
`validate.fetch` then `validate.calibrate`.

Entries that turned out to be wrong, and the long accounts of how emulated
boards were brought up, are in [`limits-history.md`](https://github.com/MeshBench/meshbench/blob/main/docs/limits-history.md).

---

## 0. Two RF modes, two error budgets

MeshBench has two reception models, chosen in Settings under **Reception
physics** (`rf.mode`) and stamped into every result:

**Calculated** (**Fast**, the default): reception is a link-budget SNR against a curve
measured from waveform mode (§2.2). Fast, and the mode every large scenario
should use. Capture, partial overlap and what the coding can repair are rules
here (§2.3). The optional effects reach it as decibels; a receiver clipping is a
figure measured from waveform mode, where a signal loud enough to clip spoils a
weaker one on other settings by up to 6.4 dB more.

**Waveform** (**Full chain**): the channel synthesises IQ, every concurrent transmission
lands in the receiver's window at its true offset, and the verdict is the
full receive chain - demodulation, Gray, the diagonal deinterleaver, Hamming
FEC, dewhitening, the explicit header and the payload CRC (internal/rf/lora).
What reaches MeshCore is the decoded bytes. Capture, partial overlap and
interference alignment are emergent; a grazing collision that FEC can repair
is repaired, and the ledger says how many codewords it cost. The receiver finds
the preamble, the sync word and the timing from the samples too. The bit-level conventions - sync word, Hamming
parity matrix, whitening, header checksum, payload CRC - have been verified
against a real SX1262 over the air (tools/goldencap, 2026-08-18): the
sync-word chirps, the chip's four-XOR parity equations and the CRC's
last-two-bytes quirk were all solved from captured frames and corrected in
internal/rf/lora, and two captured frames are checked in as golden vectors that
the test suite holds the encoder to. Packet sensitivity brackets Semtech's
published floors in test.

---

## 1. Physics that is absent

### 1.1 No multipath — the biggest single gap

Every link is one coherent path. Real 868 MHz propagation over UK terrain
arrives as many paths with different delays, and their vector sum fades in and
out as anything moves.

**Consequence.** The simulator cannot produce the failure that dominates real
marginal links: a path with a perfectly good median signal that drops out for
hundreds of milliseconds at a time. A link MeshBench calls reliable may be
unusable in practice, and there is no warning sign in the output — the SNR just
looks fine.

**Direction of error: optimistic.** This is the one to say out loud to anyone
planning from a result.

Either mode can add one reflection to every path, and make it fade, under
**Realism** in Settings. It is off by default, and the same in both directions. Fixing
it properly means a tapped-delay-line channel with a fading process per tap.

### 1.2 Crystals do not drift

A receiver takes a sender that is a little off its frequency, because it was set
so or because their crystals disagree, and loses nothing by it. The SX1262
datasheet allows a quarter of the bandwidth, 15.6 kHz at 62.5 kHz, and no more
than 200, 100 and 50 ppm at SF10, SF11 and SF12. Both modes hold to that.
Crystal error is off until it is set under **Realism** in Settings.

**Beyond the limit nothing is heard, which is our reading.** The datasheet says
where a receiver starts to lose sensitivity, and not how fast. Neither mode has a
crystal drifting during a packet, which matters for long frames at SF11 and SF12.

**Direction of error: optimistic**, and pessimistic just past the limit.

### 1.3 The ground is bare, and one figure stands in for everything on it

Terrain comes from a DEM. There are no buildings unless you load them, no trees,
no clutter class and no body loss from the person holding the node.

**Every path is charged a flat 25.1 dB instead**: the *excess loss*, in Settings
or `rf.excess_loss`. It was fitted to receptions on ScotMesh, on the 357 of
1,363 that a radio could put a figure on. Later evenings there fitted 29.5 and
29.8 dB. Italian links fitted nearer 16 (§1.11).

**Consequence.** One figure cannot suit every path. A clear hilltop-to-hilltop
link is charged for trees that are not there and comes out too weak. A handheld
in a wooded glen or a town is charged too little and comes out too strong. On
the Italian links the middle half ran from 23.6 dB too weak to 7.2 dB too
strong.

**Direction of error: either.** Pessimistic for clear paths between hills,
optimistic through woods and towns. Set to 0, it is strongly optimistic wherever
anything but a hill is in the way.

Loading buildings (in **Terrain and buildings** - a runtime
pull from OpenStreetMap or Microsoft's ML footprints, or tiles prepared with
`tools/envgen`) closes part of this: the leading rooftop on a path becomes a
knife edge, the rows behind it a settled field, and the walls the alternative
route through rather than over. It is still not clutter, trees or
body loss, and a pulled database inherits that database's gaps - ML
footprints carry no materials, so those buildings fall back to a regional
default with the low confidence that implies. The merged pull narrows that
where OSM has surveyed the building - explicit type and material override
the inference - but only there; the unsurveyed majority keeps the default.

**Buildings do not replace the excess loss.** Fitted again with 4.5 million
footprints over Scotland loaded, it came out 0.04 dB higher than over bare
earth, while the footprints removed 27% of the links. They change what the model
says about a town a great deal, and the figure that stands in for clutter not at
all. `docs/studies/excess-loss-buildings-saturated.md` has the counts.

**A town is priced as one obstacle, and only near the ends of a path.** The
leading rooftop takes its full ITU-R P.526 knife edge and the rows behind it
add 18 log10 of their number, which is the settled field the COST 231
multi-screen term is built on, so a hundred crossings cost tens of decibels
rather than hundreds. Two limits ride with it. The price covers only the
crossings within 3 km of either end, because a rooftop's few metres mid-way
across tens of kilometres carries almost no Fresnel weight, and because making
that a rule of the price rather than of one caller's search is what holds the
engine and the coverage raster to the same number - they disagreed before, and
a raster that shows a different network from the one the packets cross is
worse than a pessimistic one. Anything over 20 m is charged wherever it stands,
because the Fresnel argument is about rooftops and a tower is not one. On the
23 km path across Glasgow that used to price at 2,235 dB, 7 of its 114
crossings fall inside that aperture and it now prices at 33.9 dB. Across the
613 priced sub-25 km pairs of `fixtures/fixture-scotland-strict.json` the
median is 27.8 dB and the worst 57.4 dB. The other limit is that the
multi-screen term counts rows rather than measuring roofs. That suits a
dataset publishing no heights in the United Kingdom, where every footprint
stands at envgen's 6 m default, but it means the model answers "are the
antennas below roof level" rather than "how tall is the town", and on this
dataset nothing is ever tall enough to earn the exemption above.

**A DEM that is not there is worse than a bare-earth one.** Terrain tiles
download at runtime, on by default, announced before they are spent and
cancellable while they run. Where the tiles under a study are not cached -
downloads switched off, a fetch that failed, or an offline machine - the
profile has no elevation at all and the model falls back to free space, which
is more optimistic than everything described above: the hill that would have
blocked the link is not merely rounded off, it is absent. That is not a caveat
anybody can be expected to infer, so it is stated rather than left to be
noticed. A study over ground with nothing cached carries a `ground` block in
its own result (`state` of `terrain`, `partial` or `bare-earth`, and `chosen`
saying whether the bare earth was settled on or merely happened);
`terrain.ground` and `sim.state` report the same thing to a script; and the
caveat line in the chrome leads with it.

**Bare earth with downloads on is refused rather than answered**, because it is
a fetch that did not happen rather than a decision anybody made. With downloads
off it is answered and labelled: an offline run over cached ground is exactly
what that switch is for.

**Direction of error: strongly optimistic, and unbounded - a free-space answer
over a blocked path can be 40 dB out.**

### 1.4 Diffraction is knife-edge, and single-mechanism

Bullington construction with the ITU-R P.526 correction — the method P.1812 and
P.452 use for this problem. There is no rounded-obstacle correction and **no
ground reflection**.

**Consequence.** A real hill is not a knife edge; knife-edge loss is the
optimistic bound for a rounded one. Bullington reduces a whole profile to one
equivalent edge and the correction term restores what that under-reads, but it
is a correction, not a multi-edge calculation. Separately, a two-ray
ground-reflection model matters over water, estuaries and flat farmland, and its
absence can be wrong in *either* direction — constructive interference can make
a real path better than we predict.

### 1.5 Noise is thermal AWGN and nothing else

`N = −174 + 10·log₁₀(BW) + NF` for the mean. No impulsive noise and no
intermodulation, and a raised noise floor only where one is set. Other channels do interfere (§1.9).

A link near its limit still wins some frames and loses others. Waveform mode
gets that from real noise in the samples; the calculated path draws it from the
curve in §2.2, seeded from the run.

**Consequence.** A node beside a switch-mode supply, a solar inverter or an EV
charger sees a noise floor well above thermal, and its *shape* — impulsive,
periodic — is not the Gaussian modelled here. An emitter can be placed to stand for one.

Every node is in a quiet place unless something says otherwise. An import from
CoreScope brings the noise floors its observers report, and a guess for the rest
(§1.10). A node placed by hand is quiet until it is set (`node.noise`, **Noise
floor** on a node). With equal noise a link is about as good one way as the
other, so a network that works one way and not back needs its noisy sites set
first. A MeshCore repeater reports its own floor, and one here then reports the
same to within about 2 dB, with the chip model described in §4.1.

An interference source that is on part of the time comes in bursts of one
length, at moments the seed picks, and each spoils the part of a packet it lands
on. A real one varies, and often sends several bursts close together. A burst is
10 ms until it is set: transmissions measured at 868 MHz in homes mostly last
0.5 to 60 ms (Kozłowski and Kurek, *Sensors* 2021, 21, 7805). The noise floor a
link shows counts such a source by its average. Beside a strong source
the two modes read the same number of packets to within about 3 in 100, and 7
when it is on for a tenth of the time (`TestBurstsCostBothModesTheSame`).

**Direction of error: optimistic.**

### 1.6 The SDR observer sees one channel, not a band

An observer's `SampleRateHz` is its own bandwidth, and it sees whatever lands
in that, on any network's settings. A real SDR at 2 Msps sees several hundred
kHz around it; to see a neighbouring network whole here, give the observer that
network's frequency and bandwidth. Nothing but nodes and emitters is on the
air: no doorbells and no harmonics.

The receive filter in `Listen` is also a brick wall in the frequency domain. No
real receiver has one, so adjacent-signal rejection is better than any hardware
achieves.

The stream is also resampled to whatever rate the client asks for - no SDR
client offers the observer's native rate in its menu - by windowed-sinc
interpolation, which keeps a transmission exactly as wide as its bandwidth
(images sit ~60 dB down, below the 8-bit format's own floor). The floor
across the rest of the span is the server's own addition at the receiver's
noise density - a real dongle's front end fills its span, and a silent
shoulder looked synthetic - but only the in-band portion is what the
verdicts hear; signals outside it are not drawn. A level
control anchored to that floor keeps strong bursts from clipping into
broadband splatter; a burst more than ~33 dB over the floor briefly
presses the floor down instead, which is the trade a real front end makes
with its gain.

### 1.7 An antenna is a shape unless you have its file

Isotropic, dipole, collinear and Yagi come from closed-form expressions. A beam
has a smooth main lobe and a flat back: no side lobes, no nulls between them.
Its gain and beamwidth get the front right, and about the first 20 degrees
either side. Further off, a real one has structure and this has a smooth curve.

For an antenna whose maker publishes a `.msi` or `.pln` file, **From a file** in
a node's Antenna settings uses the pattern they measured (`file` in
`nodes.antenna`). The file has two cuts, level and upright, and what happens
between them is worked out from the two.

A node has one antenna, for sending and receiving both. Nothing models the mast
blocking an antenna, two antennas affecting each other, a radome, or the ground
close by, and cable loss is one figure.

### 1.8 Polarisation is a flat penalty, not a geometry

Cross-polarisation costs a fixed 3 dB circular against linear and 20 dB
vertical against horizontal, charged once per link between the two ends. Two
nodes that have not said what they are cost each other nothing, which is what
keeps a scenario built before anybody chose priced the way it always was.

**Consequence.** The real figure depends on the antennas' cross-polar rejection
and on how the path rotates the wave, neither of which is modelled: 20 dB is a
representative rejection rather than a measurement, and a real path can do
better or worse. There is no tilt-angle model either, so a handheld at 45
degrees is either matched or not, with nothing in between. Nothing else applies
it - the coverage raster's remote end is a scalar gain with no polarisation at
all, so a coverage map does not charge a mismatch the link budget beside it
would.

### 1.9 Several networks on the air at once

Networks on one channel are told apart by sync word and inverted IQ, and still
fill the channel and collide. Networks on other settings reach each other as
power: what lands in the receiver's channel, and what leaks past its filters
from beside it. In waveform mode that is samples; the calculated path uses
figures measured from it, and agrees within about 2 dB.

How much louder another transmitter can be before half of a MeshCore link's
frames are lost (62.5 kHz, SF8, CR 4/8, 40 bytes, waveform mode):

| on the air as well | louder by |
|---|---|
| UK Meshtastic, 869.525 MHz, 250 kHz, SF11 | 18 dB |
| same channel, SF9 / SF10 | 14 / 15 dB |
| same settings, half a channel along | 4 dB |
| same settings, next channel | 40 dB |

The 14 to 19 dB between spreading factors fits published measurements, which
average 16 dB. The filters are the SX1262 datasheet's adjacent channel and
blocking figures, which are for a steady tone. **Not from any source:** the
straight line used within one channel's width of the edge. Transmitters are
taken as perfectly clean outside their own bandwidth, which real ones are not.
A receiver's gain dropping under a loud signal is not modelled.

A receiver set to a shorter preamble than the sender's can miss a frame in
waveform mode, because it gives up waiting and looks again. The datasheet says
to set the two alike and not what happens otherwise, and this has not been
measured on a real part. The calculated path does not model it.

**Direction of error: optimistic.**

### 1.10 An imported network is quieter than the real one

An import brings the nodes and not the people using them. Its nodes send their
own adverts and nothing else until they are told to, with a message sent by hand
or `schedule.add`. A real network is busy with other people's messages, and on a
large one that matters more than most of the physics here. Over 92 repeaters in
north-west Italy, 28 of 28 messages crossed on a silent network, and 14 of 20
with somebody else's message about every 12 seconds, which is the rate seen
there.

**Direction of error: optimistic**, until the network's own packets are played:
**Traffic** in Import a network, or `traffic.fetch`. That carries what the site
heard up to 24 hours back, and has limits of its own. Packets no observer heard
are missing, and so are traces. Many paths use one-byte hashes, which several
repeaters share, so some packets start at the wrong one.

Nor does it say how noisy each place is, except where the source does. A
CoreScope's observers report their own noise floor and are given it, and with
five or more of them the rest are given the middle one. That is a guess for each
of those nodes, and the real spread is wide: across 396 Italian stations at
62.5 kHz the middle one was −109 dBm, a tenth were at −117 or quieter, and a
tenth at −92 or louder. Put in the measured figure wherever you have it.

### 1.11 One measured network we do not match

[#827](https://github.com/MeshBench/meshbench/issues/827) measured group messages
between two stations 100 km apart: 96% arrived one way and 27% the other. Here
the two directions come out alike, whatever is put in:

| What was put in | One way | The other |
|---|---|---|
| the network as imported, silent | 14 of 14 | 14 of 14 |
| the noise its stations report | 14 of 14 | 14 of 14 |
| that noise, and a message about every 12 s | 15 of 20 | 18 of 20 |
| all of that, and only the repeaters seen to carry the region | 7 of 12 | 8 of 12 |
| the same, with the loss fitted to its links | 8 of 10 | 7 of 10 |

The links themselves were compared too. Of 91 heard for real, 67 were weak
enough for the radio to measure. With the default excess loss of 25.1 dB, the
middle one came out 9.5 dB weaker here than measured, and half of them were
between 23.6 dB weaker and 7.2 dB stronger. Only links that were heard can be
compared, which leans the figure that way. One loss for a whole network cannot
place any one link closely: calibrate against the network itself
(`validate.fetch`, then `validate.calibrate`), and pin a link that matters.

Two weeks after the test, the public analyser held six packets sent by the
station whose messages went missing, and the other station had heard all six.
A packet nobody heard would not be on it, so that is a hint and not proof. The
cause is not known, and nothing here has been adjusted to give the measured
figure.

---

## 2. Measured error we already know about

### 2.1 The receive chain is held to the published sensitivity

Our demodulator is an ideal dechirp and FFT, and a real chip is not. Measured
over the whole chain, 64 bytes at CR 4/5, against the level Semtech publishes:

| SF | 5 | 6 | 7 | 8 | 9 | 10 | 11 | 12 |
|---|---|---|---|---|---|---|---|---|
| ours is better by | −1.03 dB | −0.66 dB | −0.35 dB | −0.14 dB | 0.17 dB | 0.40 dB | 0.61 dB | 1.06 dB |

Waveform mode adds that much noise to each receiver, so both modes lose half of
those frames at the same level. The signal-to-noise ratio a node reports leaves
it out.

SF5 and SF6 frames are laid out as the open-source receiver gr-lora_sdr found an
SX126x sends them: a header at the full rate, and two blank symbols before the
data. The length matches RadioLib's time on air. They have not been checked
against a chip here, as SF7 and up have. How a sync word is sent when it needs
more values than SF5 or SF6 has is our reading: it wraps.

**Not checked:** a real SX1262 on a bench. The published figure is a typical one,
and a board adds its own losses.

### 2.2 The coding chain exists in one RF mode and not the other

**Waveform mode has the chain.** `internal/rf/lora` implements whitening, Gray
mapping, the diagonal interleaver, Hamming FEC at the configured coding rate,
the explicit header and the payload CRC, in both directions. Its bit-level
conventions were not taken from a paper: the sync-word chirps, the chip's
four-XOR parity equations and the CRC's last-two-bytes quirk were solved from
frames captured off a real SX1262 and are held in place by golden vectors in
`internal/rf/lora/testdata` that the test suite checks the encoder against. A
"received" packet in this mode is one that passed a real integrity check.

**Calculated mode does not have it, by design.** That path decides reception
from a link-budget SNR against the demodulator floor. It never forms a symbol,
so there is nothing for FEC to repair and no CRC to fail — a packet is received
if the margin says so.

**What it uses instead** is a curve measured from waveform mode, set at the
level Semtech publishes: at the limit 1% of 64-byte frames at CR 4/5 are lost,
half are lost 1.65 dB below it, and nearly all 3.5 dB below.

- CR 4/7 and 4/8 reach 0.75 dB further than 4/5 and 4/6, because they can repair
  a bit and the others only notice it.
- A longer frame needs more: about 0.4 dB for each time the length grows 2.7
  times, half that at 4/7 and 4/8.
- Half of 8-symbol preambles are found 3 dB below the limit, so a receiver is
  held, and a channel is busy, for frames it cannot read. Longer preambles are
  found a little further down, which is not modelled.

`TestBothModesLoseTheSameFrames` holds the two modes to within 25 points of each
other. The curve is of our own demodulator and has not been measured on a real
SX1262; only its level is Semtech's.

Airtime *is* computed with the coding rate in both modes (§4.1), so timing is
right either way.

### 2.3 Collisions in calculated mode are rules

A packet survives another on the same settings when it is **1 dB** stronger, the
figure Croce and others measured on Semtech receivers ("Impact of LoRa Imperfect
Orthogonality", 2018). Our own receive chain needs 0.5 dB, because it has no
oscillator error and no quantisation. Another packet over the start of a long
preamble costs nothing, as long as the last five symbols are clear. Both symbols
of the sync word have to be read, and one of the two downchirps after it. A real
chip's own rules there are not published.

With five of thirty nodes sending within 1.5 seconds, over twelve layouts,
waveform mode delivers 192 packets and calculated mode 197, 185 of them the
same (`TestABusyMeshIsAsBusyInBothModes`).

**Direction of error: unknown.** One published measurement, on an older chip of
the same family, and nothing from a bench here.

The rules around it are grounded. The reported-SNR ceiling of
+15 dB is measured from 1,992 real ScotMesh receptions, which have a median of
+5.0 dB, a 90th percentile of +13.0 dB and nothing above the wall; reported
RSSI is bounded to the register that reports it (0 to −127.5 dBm), which the
same 2,000 packets span exactly. Which destroyed symbols a frame survives is
decided by the frame's own interleaver and Hamming code in `internal/rf/lora`,
whose parity equations were solved from a real captured frame rather than taken
from a paper: one in each block of symbols is repaired at CR 4/7 and 4/8, and
one that held only parity or padding costs nothing. And the demodulator lock's contest
window is paced by our own detector's commitment — `dsp.PreambleDetectSymbols`,
five stable dechirped windows — with measurement literature on real chips
putting the same commit at about four symbols; inside that window the dominant
signal takes the lock, which is capture effect at the moment it happens, and a
holder that falls silent early in a long MeshCore preamble frees the receiver
to acquire what is left.

### 2.4 The year on solar is a little kind to a battery

The light on a south-facing panel agrees with the European Commission's PVGIS
within 8% in every month. The battery does not agree as closely: a 10 W panel
on a 60 Wh battery drawing 6 Wh a day is flat on 2.5% of January days here and
4.9% in PVGIS, and with a 5 W panel on 49% against 64%. Shade from hills and
trees, and snow lying on the panel, are not counted at all.

**Direction of error: optimistic.** Leave room in a design that only just
stays up through the winter.

### 2.5 A battery's voltage follows its charge and nothing else

An emulated nRF52 board reads its cell's voltage from the charge and the
chemistry's curve. A real cell also sags while the radio transmits, more so in
the cold and with age, and recovers afterwards. Only nRF52 boards can switch
themselves off and be woken this way; ESP32 boards cannot yet.

**Direction of error: optimistic.** A tired cell trips a low-battery lock
sooner than it does here.

---

## 3. Firmware fidelity

### 3.1 Published images run, and some of the board around them does not

A board's released image boots under Renode (nRF52840) or our QEMU fork (ESP32
and ESP32-S3), and drives the same SX1262 model a native node does. Twenty-five
boards have been run this way: every one sends, receives, relays somebody else's
packet and answers its console. The table is in `README.md`.

What is missing around them:

- **The Heltec V2 cannot be run.** Its radio is an SX1276, which there is no
  model of.
- **The Heltec T096's front-end amplifier is not seen switching.** Its pin is one
  the emulator does not report. That is the board of the transmit fault MeshCore
  1.17.1 fixed, so that fault cannot be reproduced on it. The
  `Generic_E22_sx1262` does show its amplifier switching, and
  `fixtures/fixture-fem-e22.json` has two of them. The Scotland and Fife
  fixtures have no board with one.
- **Bluetooth stealing time from the radio is not measured** while LoRa traffic
  is heavy.
- **An update over Bluetooth is slower than on a board**, about a kilobyte a
  second. It goes through the board maker's own bootloader, which the Heltec
  T096 and Mesh Solar have none published for.
- **A screen with its backlight off is drawn as if it were lit.** The backlight
  is a separate pin that is not modelled.
- **Wiping a board's flash makes the next start slow**, by minutes for a large
  partition, because the firmware really formats it.
- **Flash takes the data sheet's time, not your chip's.** An nRF52840 erases and
  writes at its published maximum, and a board's external flash chip at the
  typical figure for that part. A new, empty store is also quicker than one that
  has been used for months. A T114 with 350 contacts stops for about 3.6 seconds
  here when it hears one of them again; a real one measured 5.8.
- **A peripheral that is not modelled reads zero on an nRF52.** An address between
  the chip's memories crashes the board, as on the real one, but one among its
  peripherals is only a warning in the emulator's log.
- **Third-party firmware has been tried on few boards.** Meshtastic, ZephCore,
  mesh-rs and wadamesh all start. mesh-rs does not react to the T-Deck's touch
  screen, and pairing with it on the XIAO ESP32-S3 has not completed.
- **An ESP32's floating-point unit starts switched on.** Real firmware relies on
  that, and nothing published says when a real chip has it off, so firmware that
  forgets to switch it on is not caught.
- **A build that puts its console on a different port from MeshCore's reads as
  silent.** The boot log is kept separately, and shows whether the board started.

### 3.2 The SX1262 model is functional, not cycle-accurate

The chip answers its commands, keeps its settings and carries frames. It does not
model how long BUSY is held, DIO1 interrupt latency, TCXO start-up, image
calibration time or FIFO wrap.

**Consequence.** Firmware bugs in radio state-machine timing, the class that
bites hardest on real boards, will not reproduce.

### 3.2a An emulated node has no reproducible timing, and the run says so

A native node's clock is handed to it by the engine, so the same seed gives the
same run. A published image has nothing in it that could take a clock, so an
emulated one does not promise that.

**Free running**, a board follows the host's clock. One repeater started three
times first sent at 49.83, 45.72 and 55.86 s of simulated time. When the host
cannot keep up, the firmware's timers stretch against the channel as well: two
boards on one route ran at 42-53% of the run's speed and sent tens of seconds
late. `nodes.stats` gives that ratio as `firmware_clock`.

**In step** (**Emulated board timing** in Settings, or `emu.lockstep`) holds each
board to the run's clock a millisecond at a time. Two runs of a pair of
nRF52 boards came out byte for byte the same. It is still not promised: what is typed
at a console reaches the board on the host's clock, and a third run on a busy
computer differed. ESP32 boards have not been compared. The run goes as fast as
its slowest board, and an ESP32 manages about 0.4 times real time.

**Consequence.** Compare firmware builds on native nodes. `sim.state` answers
`reproducible` and `not_reproducible_why`, and experiments say the same before
they start.

**Power is priced from datasheets.** The emulator counts what the processor did,
and the maker's figure says what that costs. The original ESP32's datasheet gives
only a range, and its ends are used. An ESP32's Wi-Fi and Bluetooth draw nothing
here, so a build that uses them reads low. One real measurement exists to hold it
to, from MeshCore's own pull request for nRF52 sleep (#1562):

| nRF52, no traffic | measured | here |
|---|---|---|
| `powersaving` on | 5 mA | 5.4 mA |
| `powersaving` off | 6-7 mA | 8.6 mA |

A processor that never sleeps is therefore priced about 1.5-2 mA too high.

**RAM used** is a high-water mark, and counts heap the firmware later freed.

### 3.2b How a failed frame reaches the chip

A frame a receiver locked onto and lost reaches the firmware's chip as the part
reports it: a header it could not read raises `HeaderErr` and nothing more, and
a header that read with a payload that did not raises `RxDone` beside `CrcErr`,
with the corrupt bytes in the buffer. In calculated mode the engine decides
which from the bits a collision destroyed: a header whose code words cannot be
put right is a header error, and anything else that is lost is a CRC error. In waveform mode the demodulator
decides.

A frame the receiver could detect and never locked onto is reported too, as
the third case. In calculated mode that is a frame swamped by an interferer it
could not capture over that arrived while the preamble was still to be found;
in waveform mode it is any frame the demodulator found no preamble lock in.
The part raises nothing for it, so the chip model withdraws the `HeaderValid`
it raised from how long the carrier lasted, and leaves `PreambleDetected` set.

Native builds with strict receive keep the detection flags as the part does:
`PreambleDetected` and `HeaderValid` stay set until the firmware clears them,
and a frame the receiver was not listening for from its preamble to its end is
not received, so a re-arm or a CAD scan part-way through a frame loses it.

Only a node that says it takes each message is told. Native builds from before
that are told nothing, and their chip clears the detection flags when the
carrier ends.

Three things are still kinder than the part:

- **The failure arrives when the packet ends.** The calculated path judges a
  reception once the whole packet is on the air, so `HeaderErr` is raised at the
  end of the frame rather than the end of its header.
- **`HeaderValid` is raised from the carrier, not from a decoded header.** The
  chip model cannot decode, so it raises the flag once a carrier has lasted as
  long as a header takes, and only withdraws it when the frame ends without a
  lock. During such a frame a firmware sees a header where the part would show
  only a preamble, and holds off transmitting for longer than it would on air.
- **The processor takes no time.** A native node runs its loop in no simulated
  time, so a firmware that is slow to collect a packet loses nothing to the
  delay, where on a real board the next frame can arrive in the meantime.

**Consequence.** A firmware's error paths now run, and on native builds with
strict receive a fault in how it handles a stale `PreambleDetected`, or a
receiver re-armed mid-frame, can be seen. A fault that needs the processor to be
slow cannot, yet.

### 3.3 Native nodes cannot catch anything architecture-dependent

A native node is x86-64 or arm64, with a different `int` width in places,
different alignment and a different floating-point unit. A board that starts with
its floating-point unit off is a fault a native node cannot have. That is why
both kinds exist.

### 3.4 Wi-Fi and Bluetooth have no air

The simulator's radio is the LoRa one. An ESP32's other radios work as far as the
workbench and no further.

**Wi-Fi** is one network inside the emulator. The board finds one access point,
which answers to any name it asks for and takes the password in its build or its
saved settings. `wifi.set` lets it out through this computer to whatever this
computer reaches; it is off to begin with. There is no signal strength,
interference, retries or range, no neighbourhood to scan, and two boards do not
see each other.

**Bluetooth** is the workbench playing the phone. The firmware's own Bluetooth
code runs, and Espressif's closed controller is replaced. The one central is the
workbench. A build on a framework MeshBench has no signatures for is refused, or
starts without Bluetooth and says so.

Encryption is done where the hardware would do it, on both, so a fault in a
firmware's own encryption path would not show.

### 3.5 Between the phone and this computer, the Bluetooth is the computer's

A phone reaches a node through this computer's own adapter. For an emulated board
running a Bluetooth build, what is said then goes over the board's own Bluetooth
service, so its firmware's code is exercised. The radio link the phone uses, its
pairing and its timing are the computer's. Windows advertises under the
computer's own name. One node is on the computer's Bluetooth at a time.

---

## 4. Things that are right but narrowly

### 4.1 A build downloaded before 30 December 2026 reads less

MeshBench decides time on air from the settings a node's chip reports, its
header, CRC and low data rate settings included. Two radios that set those
differently cannot read each other. A receiver expecting no header is taken to
have been told the right length.

The firmware's noise floor is the power in its channel, from version 1.11 of the
chip model's interface. The emulators carry it, and so do the native builds of
MeshCore 1.19.0. **A native build of an older MeshCore, or one downloaded before
30 December 2026, does not.** It reads a quiet channel's noise whatever is around
it, and does not say when its header, CRC or low data rate settings change.
Delete a 1.19.0 build on the Firmware page and download it again to get the
newer one.

A node on another frequency is given the difference in free-space loss, and not a
new path over the ground.

The firmware's own estimate of a packet's time on air sizes its backoff and its
duty cycle. It is RadioLib's calculation, and agrees with ours.

### 4.2 What a receiver misses

Native nodes run MeshCore's own radio driver on the chip model, so what the
firmware thinks it is doing is what a board would think. The chip takes no time to
calibrate or to change state (§3.2), so a node is deaf slightly less than a real
one.

A radio finds each packet by its own preamble, so one that starts listening half
way through a packet does not know it is there and may send over it, as a real
one may. An emulated board left to run free is told only that the channel is
busy. It hears a packet from any point, and so waits its turn more often than a
real board would.

### 4.3 A node's position is only as good as its source

An uncertain position takes margin off a link budget and a coverage map. It
counts the extra distance and nothing else: moving a node 5 km can also put a hill
in the way. Reception in a run takes the position as exact.

---

## 5. Scale, and what has not been measured

| Workload | Measured | Where |
|---|---|---|
| Demodulation, one core | ~160 real-time receivers, flat across SF | MSIM-3, elite (12 cores) |
| 100-node mesh, CPU only | ~19× real time | MSIM-3 |
| Raster, one core | 50 M profile-steps/s | MSIM-3 |
| Native node, lockstep | 10 s simulated in 3.0 ms (**3323×**) | MSIM-41, elite |
| Emulated node | roughly 1× real time | MSIM-13 |
| 376 native nodes of real firmware, light traffic | 1× real time, 1.1 GB for the workbench and 1.5 GB for the nodes | an ordinary Windows laptop |
| 56 native nodes at the network's own traffic | about 80,000 events an hour | desktop |

**What has not been measured, and matters:**

- **Lockstep at scale.** One native node at 1 ms ticks is 1000 socket round
  trips per simulated second. A 100-node scenario is 100,000 per second across
  100 processes, and the 3323× figure does not survive that: 56 nodes ran at
  about ten times real time, and 376 were only asked to keep real time.
- **GPU end to end.** Four kernels now have CPU twins tested against them —
  dechirp, demod, coverage (including its fold) and pairs — so the individual
  answers agree. What has still never happened is a *full scenario* run on the
  GPU path from end to end, which is where a mismatch in how the pieces are
  scheduled together would show up rather than in any one kernel.
- **A busy network of hundreds of nodes, for hours.** The 376-node run was
  minutes long.

**A long run lets go of its oldest events.** Every event, and what every receiver
in reach made of every transmission, is kept in memory for the packet inspector
and the timeline. On the 56-node network that is about 40 MB an hour of
simulated time. The newest 2 million events are kept, about 1 GB, and **Run
history** in Settings changes that (`events.keep`). Counts, scores and checks
still cover the whole run, but a packet older than that can no longer be opened.

The honest headline: **a few hundred native nodes run in real time on a laptop;
a day of a busy network needs about 1 GB for its history.**

---

## 6. Not built

- **Filters.** No antenna filter on a node, and no emission mask on an
  interference source.
- **Separate antennas** for sending and receiving (§1.7).
- **A breadboard node's own window** has no wires, battery or panel in it. Those
  belong to the drawing, in the main window.
- **On a Wayland desktop a window comes back at its size and not its place**,
  because Wayland does not tell an application where its windows are.

---

## 7. How much of this has been checked against real radios

| What | Checked against |
|---|---|
| How a frame is built, SF7 and up: sync word, Hamming parity, whitening, header checksum, CRC | frames captured from a real SX1262, kept as tests |
| SF5 and SF6 frames | another open-source receiver, not a chip (§2.1) |
| Sensitivity | Semtech's published figures, not a bench |
| Capture and spreading factors against each other | published measurements on Semtech receivers |
| Reported signal ranges | 1,992 receptions on ScotMesh |
| Excess loss | receptions on ScotMesh, and 67 links in Italy (§1.11) |
| Which links work | ScotMesh, 30 December 2026: 33 of 5,471 worked, and the model had 22 of them. It had 36 more that were never heard |
| Whether messages arrive | one network, and it did not match (§1.11) |
| Power | one published nRF52 measurement (§3.2a) |

**The gap that matters most to a planner is which links work.** Against a
CoreScope that lists every copy each observer heard, `validate.fetch` counts what
was missed as well as what was heard, and says how many links the model has right
and wrong. Fitting only to what was heard flatters every link: on the night above
it asked for 13 dB of excess loss, and counting what was missed asked for 33.6.

A land cover map does not close that gap. On 30 December, charging links for the
trees and buildings around each end and along the path (ESA WorldCover, 10 m)
got 31 links wrong where one flat figure got 34, on links it had not been fitted
to. Trees made no difference at all. So one flat figure is still what is used.

A link never heard is not always a weak one. The receiver may be noisy, or
sending its own copy each time. Only links into an observer can be checked, and
only from repeaters whose path hash is two bytes or more.

---

## 8. Legal and licensing

MeshBench is GPL-3.0-or-later, and `docs/licence.md` has the reasoning.
Attribution is generated by `tools/licgen`, which fails the build on a licence it
cannot name. Each map layer draws its own credit.

- **There is no contributor licence agreement.** One person holds the copyright,
  which is what keeps a change of licence possible. `CONTRIBUTING.md` says so.
- **Searching for an area uses OpenStreetMap's public Nominatim server.** It is
  told what is asking. Its rate limit has not been checked against what the
  application sends.

---

## 9. Conditions that produce no error at all

Everything above is a limit of the model. This is a shorter and more dangerous
list: configurations that change a result while reporting nothing wrong.

**A region inferred and never applied.** Every unscoped flood, adverts
included, is relayed exactly as widely as before, so the mesh looks alive.
Every scoped packet matches no region any repeater holds and is dropped
without a word, and nothing the mesh originates is scoped, because the
default scope is applied in the same stroke. It reads as messages that do
not propagate on a mesh whose adverts do.

**A scope written without its `#`.** The key on the wire is `sha256("#sco")`.
`sha256("sco")` matches no repeater in existence, so every repeater receives the
packet, derives a different key, and declines to forward it. No error anywhere.

**Saved node state overriding a compiled default.** Both arms of a comparison
return identical numbers and the change looks inert.

**A bare version tag.** MeshCore tags one role at a time, so `v1.17.0` resolves
nothing while `repeater-v1.17.0` resolves.

**More than about eight emulated nodes on a twelve-core machine.** Boots
stretch, simulated time falls behind the wall clock, and the symptom is a mesh
gone quiet — which is what a genuine RF problem looks like.

**A permissive fixture.** More generous than the real network. This one does say
so, on screen and in the first line of the test runner's output, every time,
because a quiet version of it produces exactly the flattering-but-wrong answer
this document exists to prevent.

---

## 10. Measurement floors depend on the metric

The ±20% figure sometimes quoted is the spread of *reach under contention from
around eight simultaneous senders*, measured by running one configuration
repeatedly. It is a property of that contention, not of the simulator, and it
does not transfer to every measurement.

A one-originator flood on a 58-node network has produced an identical
transmission count across eight seeds while receptions on those same runs varied
by ±17%.

Measure the control's own spread on the metric in question, and quote that
figure rather than a general one.

---

## What this is good at

- **Comparisons**: this mast or that one, five metres higher, SF10 or SF12. Most
  of the error is the same on both sides and cancels.
- **Why** a link failed, not only that it did: the cut through the terrain, the
  Fresnel zone and the link budget can all be looked at.
- **Real firmware behaviour.** Routing, flood suppression, regions, duty cycle and
  listen-before-talk are MeshCore's own code, not a copy of it.
- Paths between hills over real terrain, once the excess loss suits them.

**Treat a marginal answer as a question, whichever way it falls.** With the
default excess loss, 41 of 91 links heard for real in Italy came out too weak to
work here. A link the model says works may fail in woods or a town, and one it
says fails may work between clear hills. Calibrate against the network, then go
and measure.

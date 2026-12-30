<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/brand/meshbench-banner-1600x400.png">
  <source media="(prefers-color-scheme: light)" srcset="docs/brand/meshbench-banner-1600x400-light.png">
  <img alt="MeshBench: an RF-accurate MeshCore network simulator" src="docs/brand/meshbench-banner-1600x400-light.png">
</picture>

# MeshBench

**An RF-accurate MeshCore network simulator: real firmware, modelled air.**

[![CI](https://github.com/MeshBench/meshbench/actions/workflows/ci.yml/badge.svg)](https://github.com/MeshBench/meshbench/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/MeshBench/meshbench?display_name=tag)](https://github.com/MeshBench/meshbench/releases/latest) [![Docs](https://img.shields.io/badge/docs-meshbench.github.io-E8500F)](https://meshbench.github.io/docs/3/) [![Licence: GPL-3.0-or-later](https://img.shields.io/badge/licence-GPL--3.0--or--later-blue)](LICENSE) [![Go](https://img.shields.io/badge/go-1.25-00ADD8)](go.mod)

## MeshBench 3 Alpha

MeshBench 3 is the redesigned interface, and what `main` builds. It is an alpha:
some things will break. It adds a breadboard for wiring and developing on
emulated boards, a guided mode that starts from what somebody wants to find out,
virtual USB and Bluetooth, and power measured from what the chip did.

- **[Get the alpha](https://meshbench.github.io/download/alpha/)**, and
  [its manual](https://meshbench.github.io/docs/3/). It installs over
  MeshBench 2 and keeps its settings.
- **MeshBench 2** (version 0.5) stays the
  [latest release](https://github.com/MeshBench/meshbench/releases/latest) until
  MeshBench 3 is stable, with [its own manual](https://meshbench.github.io/docs/).

## Overview

**MeshBench runs real MeshCore firmware. MeshBench models the air.** Every
node is MeshCore's own code, compiled and running as its own process; what
MeshBench supplies is the radio spectrum, the terrain, the distances, the
noise, and a shared clock. When a packet is not relayed, it is because the
real firmware decided not to relay it.

Reception is judged one of two ways, and the choice is stamped into every
result:

- **Calculated RF** (the default): a link budget against the demodulator's
  floor, with overlapping transmissions summed into the noise. Fast enough
  to sweep a national network: a 300-node flood burst prices in about 46 ms.
- **Waveform RF**: the actual chirps are synthesised as IQ samples, overlaps
  sum coherently, and a real receive chain (preamble lock, frequency
  correction, per-symbol FFT, Gray, deinterleave, Hamming FEC, dewhitening,
  CRC) recovers the frame or does not. **Capture effect and partial
  collisions emerge from the physics**, not from a rule, at 20 to 50 times
  the cost. The chain is held to real silicon by
  [golden vectors](https://meshbench.github.io/docs/3/golden-vectors.html):
  frames captured off a real SX1262 decode end to end through it.

The channel itself decides nothing in either mode: it produces signal, and
the receiver finds out. [RF simulation](https://meshbench.github.io/docs/3/rf-simulation.html)
compares the two models; [the RF chain](https://meshbench.github.io/docs/3/rf-chain.html)
walks the physics they share.

It exists because a link-budget rule cannot answer the questions that
matter: a marginal link, two nodes transmitting at once, a hill in the way.
Network operators use it to plan sites, firmware developers to A/B their
branches on hundreds of nodes, and app developers to test against a mesh
that speaks the real companion protocol.

**Every result is an estimate.** There is no multipath and no body loss, and one
figure stands in for trees and buildings, so a single link can come out too
strong or too weak. Trust a comparison more than either number in it, and
measure a link that matters.
[`docs/shortcomings.md`](docs/shortcomings.md) is the maintained account of
what is not modelled, and it is stated in the interface on every result.

![MeshBench 3 on an invented network: the map with its links, one repeater's settings beside it, and a timeline of what each node sent and heard](docs/images/meshbench-3.webp)

## Features

- **Two reception models**: calculated link budgets for scale, waveform
  synthesis with a real demodulator for collisions, capture and everything
  arithmetic cannot see. Switchable live; stamped into every saved run.
- **Real firmware on every node**: routing, flood suppression, duty-cycle
  policing and CSMA timing are MeshCore's own, native for hundreds of
  deterministic nodes or emulated from the published `.uf2`/`.bin` images
  under QEMU and Renode.
- **Real terrain**: elevation tiles, ITU-R P.526 diffraction, optional
  buildings; a terrain cut-through with the Fresnel zone explains every
  missed link, in both directions, because reachability is asymmetric.
- **Coverage and planning**: link budgets rasterised over terrain, combined
  across a fleet, and searched for where the next node should go.
- **Import real networks** live from CoreScope or Beacon, with
  transport regions inferred from a week of real traffic.
- **Firmware A/B on one seed**: half the repeaters on one build, half on
  another, same traffic, and diff. Deterministic: same seed, same scenario,
  same answer.
- **An endpoint for your app**: `meshbench serve` exposes a real companion
  over TCP, a serial pty, or Bluetooth. Your client cannot tell it from a
  radio on a desk.
- **Scriptable end to end**: a control socket and three clients (Go,
  Python, Node) in [`pkg/`](pkg/); the
  [cookbook](https://meshbench.github.io/docs/3/cookbook.html) shows the same
  seven programs in each.
- **Evidence out**: Wireshark live or as pcapng, IQ export and a served
  rtl_tcp stream an unmodified SDR client can tune, waterfall and dechirped
  symbol views, JUnit from the test runner.

## Installation

Download the build for your platform: the
[MeshBench 3 alpha](https://meshbench.github.io/download/alpha/), or MeshBench 2
from the [latest release](https://github.com/MeshBench/meshbench/releases/latest).
Nothing else has to be installed first.

```console
# Linux
chmod +x meshbench-*.AppImage && ./meshbench-*.AppImage
```

macOS (`.dmg`) and Windows (`.msi`, or a `.zip` with no installer) builds are
in the same release;
per-platform detail, including the signing caveats, is in
[`docs/install.md`](docs/install.md).

To build from source instead (needs Go 1.27, Node, a C toolchain with the
GTK 3 and WebKitGTK 4.1 headers, and
[`wails3`](https://v3.wails.io) at the version `cmd/meshbench3/go.mod` names):

```console
git clone https://github.com/MeshBench/meshbench
cd meshbench/cmd/meshbench3
make bindings && make
./bin/meshbench3
```

The command line on its own needs none of that: `go build ./cmd/meshbench`.

## Usage

Open the window on a network and press **Play**:

```console
meshbench
```

Run your MeshCore branch on every repeater in the mesh:

```console
meshbench dev -from ~/src/MeshCore
```

Give your application a mesh and an endpoint that speaks the real companion
protocol:

```console
meshbench serve
```

Run a fixture on real firmware and check its assertions, for CI:

```console
meshbench test -fixture fixtures/fixture-fife-strict.json -junit results.xml
```

Or drive a session from code, in Go, Python or Node:

```python
from meshbench import Workbench

with Workbench.headless(fixture="fife-strict", seed=7) as wb:
    wb.sim.start()
    wb.firmware.wait_started()
    wb.sim.run(timedelta(minutes=5))
    print(wb.assertions.check())
```

The **[documentation site](https://meshbench.github.io/docs/3/)** takes it
from here: [your first simulation](https://meshbench.github.io/docs/3/first-simulation.html),
[debugging packet delivery](https://meshbench.github.io/docs/3/debugging.html),
[running experiments](https://meshbench.github.io/docs/3/experiments.html),
and the full CLI, control-socket and client references. This repository's
[`docs/`](docs/README.md) keeps the engineering notebook behind it.

The 3 in MeshBench 3 is the third interface, not a promise of stability.
[`docs/compatibility.md`](docs/compatibility.md) says what that means for
anything depending on it: what may break, what is refused at connect rather
than guessed at, and what has to be true before stability is promised.
The short version for a script is that a client and the workbench it drives
must be the same release, and a mismatched pair is refused before any verb
runs.

## Board compatibility

Which published board images have actually been run under emulation, and
how far each one got. Every row is a measurement, not a claim: the firmware
is the released image from MeshCore's own releases, and a blank cell means
nobody has watched that board do that thing.

| Board | MCU | Emulator | build | boot | radio | tx | rx | flood | fem | console | power |
|---|---|---|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| `Ebyte_EoRa-S3` | ESP32-S3 | QEMU | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `Generic_E22_sx1262` | ESP32 | QEMU | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| `Heltec_E213` | ESP32-S3 | QEMU | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `Heltec_E290` | ESP32-S3 | QEMU | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `Heltec_mesh_solar` | nRF52840 | Renode | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `Heltec_t096` | nRF52840 | Renode | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | ? | ✓ | ✓ |
| `Heltec_t114` | nRF52840 | Renode | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `heltec_tracker_v2` | ESP32-S3 | QEMU | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `Heltec_v3` | ESP32-S3 | QEMU | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `heltec_v4` | ESP32-S3 | QEMU | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `Heltec_Wireless_Paper` | ESP32-S3 | QEMU | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `Heltec_Wireless_Tracker` | ESP32-S3 | QEMU | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `Heltec_WSL3` | ESP32-S3 | QEMU | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `LilyGo_T3S3_sx1262` | ESP32-S3 | QEMU | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `LilyGo_TBeam_1W` | ESP32-S3 | QEMU | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `LilyGo_TDeck` | ESP32-S3 | QEMU | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `RAK_3112` | ESP32-S3 | QEMU | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `RAK_4631` | nRF52840 | Renode | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `SenseCap_Solar` | nRF52840 | Renode | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `Station_G2` | ESP32-S3 | QEMU | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `Station_G3_ESP32` | ESP32-S3 | QEMU | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `Tbeam_SX1262` | ESP32 | QEMU | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `Xiao_nrf52` | nRF52840 | Renode | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `Xiao_S3` | ESP32-S3 | QEMU | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `Xiao_S3_WIO` | ESP32-S3 | QEMU | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ | – | ✓ | ✓ |
| `Heltec_v2` | ESP32 | - | | | | | | | | | |


✓ passed  ✗ failed  – not applicable  ? not measurable yet  blank not attempted

Measured one board at a time on 22 December 2026, with MeshCore v1.19.0, the
MeshBench builds of Renode and of QEMU (`-26`), and `virtual-sx1262` loaded
inside the emulator. `Heltec_v2` is blank because its radio is an SX1276, which
there is no model of. The `Heltec_t096`'s front-end module is switched by a pin
the emulator does not report, so that cell cannot be measured.

What each board's row means in detail is in
[`docs/emulated-published-firmware.md`](docs/emulated-published-firmware.md).

The columns, briefly: **build** is a published image whose digest checks
out; **boot** means the emulator attached and the node did not spend the
run restarting; **radio**/**tx** mean it put its own unprompted advert on
the air; **rx** that it heard another node; **flood** that it *forwarded
somebody else's packet*, judged at the board itself; **fem** that a
front-end module was switched in; **console** that it answered a command
typed at it; **power** that it still answered after being left idle.

## Contributing

Read [`CONTRIBUTING.md`](CONTRIBUTING.md) first: the house rules are
mechanical and mostly enforced by CI, so knowing them beforehand is quicker
than finding out from a failed run. Bug reports, board reports and "this
number looks wrong" each have their own issue template, because they need
different information.

## License

**GPL-3.0-or-later**: see [`LICENSE`](LICENSE), and
[`docs/licence.md`](docs/licence.md) for the reasoning. Anyone who receives
a MeshBench binary can get its source, study the RF model, and check the
numbers against the code that produced them; for a simulator whose output
is used to argue about real deployments, that is the property that matters
most. Attribution for everything MeshBench links, bundles, downloads or
draws is generated from the build graph: see
[`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).

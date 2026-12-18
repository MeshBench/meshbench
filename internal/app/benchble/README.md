# A node on this computer's Bluetooth

`bench.serve` with `kind` `ble`, or **Phone, over Bluetooth** on a node's
Connect tab, serves the node over TCP and puts this package in front of the
port: the computer's own adapter advertises MeshCore's companion service, and
an unmodified phone app finds and connects to it as it would a radio.

| | |
|---|---|
| service | `6E400001-B5A3-F393-E0A9-E50E24DCCA9E` |
| rx | `6E400002-…` phone → node (write) |
| tx | `6E400003-…` node → phone (notify) |

## Framing

On the port the companion protocol is framed - `>` or `<`, a two-byte
little-endian length, then the frame. Over Bluetooth it is not: each
notification and each write is exactly one frame. `frame.go` does both
directions and `frame_test.go` checks them without an adapter.

## Per system

| | Stack | Advertised as | Notes |
|---|---|---|---|
| Linux | BlueZ over D-Bus (`air_linux.go`) | the name given, `MSIM-<node>` | done directly: the library's Linux peripheral advertises as non-connectable and renames the adapter |
| Windows | WinRT through tinygo.org/x/bluetooth (`air_windows.go`) | the computer's own Bluetooth name | Windows lets an app choose neither the name nor to withdraw the service, so it stays offered until MeshBench quits |
| macOS | CoreBluetooth through cbgo (`air_darwin.go`) | the name given | macOS asks once whether MeshBench, or the terminal that started it, may use Bluetooth |

One node at a time on every system. None of it runs in CI, which has no
adapter: `TestLiveAServedNodeIsAdvertisedOverBLE` in the session package runs
it against a real one with `MESHBENCH_LIVE=1`.

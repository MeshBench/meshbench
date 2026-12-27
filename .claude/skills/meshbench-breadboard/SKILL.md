---
name: meshbench-breadboard
description: Build and drive a small MeshCore bench on MeshBench 3's Breadboard, with no map - a few repeaters and companions, links of a set strength, real boards such as a T-Deck or Heltec V3 with their own screens, a virtual phone, batteries and instruments. Use when asked to test firmware on an emulated board, try a message between a few nodes, set up a bench, or show something working in the MeshBench window.
---

# The Breadboard

A **Field** is a network on a map: places, terrain, links worked out from both.
A **Breadboard** is a few nodes on a bench, and each link has the strength you
give it. Use a Field for "will this site work" (that is the driving skill) and a
Breadboard for "does this firmware, board or app work".

## First, ask which window

**Open the MeshBench window by default, and ask before you start anything.**
Unless the person has already said, put this to them in their own terms and wait
for the answer:

> Shall I open the MeshBench window so you can watch, or run it with no window
> (headless)? I'd open the window.

- **They want the window, or have no preference:** open it.
- **They asked for headless, in words:** use headless. "Quickly", "in the
  background" and "just give me the number" are not asking for headless.
- **Nobody can answer** (CI, a scheduled run): headless only if the job was
  written to be headless. Otherwise stop and say that a window is needed.
- **No display:** say so and ask. Do not fall back to headless by yourself.

Ask once per piece of work, not before every command. **The Breadboard has no
headless form**: its verbs are registered by the window (`cmd/meshbench3/shell.go`),
so somebody who wants both has to choose, and you have to tell them.

## Open it so that it stays open

Look for one that is running first (`session.list`, or `sessions()` in the
Python client). If there is one, attach to it and say so: do not start a second,
and do not clear what is on its bench without asking.

If there is none, start the window as a process of its own, then attach:

| | the window |
|---|---|
| Linux | `meshbench3` |
| macOS | `/Applications/MeshBench.app/Contents/MacOS/meshbench3` |
| Windows | `meshbench3.exe`, in the folder MeshBench was installed to |

```bash
setsid nohup meshbench3 -fixture "" -view breadboard >/tmp/meshbench3.log 2>&1 &
```

```python
from meshbench import Workbench
wb = Workbench.attach()      # does not own the window, so it outlives the script
```

`-fixture ""` matters: without it the window opens a shipped example network
over whatever they expected. **Do not use the client's `launch()` for this.** It runs
`meshbench workbench`, the older window, which has no Breadboard, and it owns the
process, so the window vanishes when your script ends.

**No `meshbench3` on the machine means MeshBench 0.x**, which has no Breadboard.
Say that and point at <https://meshbench.github.io/>; do not imitate a bench in
the older window and call it one.

## Two sessions, one socket

The socket serves the **Field**. The Breadboard is a second session behind it,
and every ordinary verb reaches it through one door:

```python
def bb(verb, **params):
    return wb.call("breadboard.do", {"verb": verb, "params": params})["value"]
```

`nodes.list` sent bare answers about the map, and on a blank network that is
`count: 0` with no error, which looks like your bench having vanished. If a node
you placed is missing, check which session you asked.

The **drawing** is moved by `shell.*` verbs, which are not wrapped. They answer
`asked` as soon as the window has been told, *not* when it has happened, and a
refusal appears as a message in the window rather than in your reply. Read the
result back: `shell.state` for what is drawn, `bb("nodes.list")` for the nodes,
`bb("link.pair", a=, b=)` then `bb("link.result")` for a link.

| to do this | call |
|---|---|
| show the Breadboard | `shell.view {view: "breadboard"}` |
| take everything off it | `bb("bench.clear")`, which answers when it is empty |
| add a node | `bb("nodes.place", name=, kind=)`: `repeater`, `companion`, `room_server`, `observer`. No position |
| link two | `shell.link {a, b, band}`: `strong`, `ok`, `weak`, or any other word to remove it |
| run a node on a real board | `shell.runs_on {node, board}`, e.g. `Heltec_v3`; `here` puts it back |
| attach a phone | `shell.phone {node}`; `on: false` takes it off |
| battery, panel | `shell.battery {node, cells, cell_mah, chemistry}`, `shell.panel {node, watts, charger}` |
| open a ready-made bench | `shell.bench {template}`: `Star`, `Ring`, `Chain of five`, `Hidden terminal` |
| select a node for them to look at | `shell.select {node}` |

Links start absent. Two nodes with no link do not hear each other at all, which
is the point of a bench: leave the two companions unlinked and only the repeater
joins them. A name already on the bench is refused, not placed twice.

## A message, start to finish

This has been run repeatedly as written. Every wait in it is there because
leaving it out failed.

```python
import time

def until(ask, seconds=30):
    end = time.time() + seconds
    while time.time() < end:
        if (got := ask()):
            return got
        time.sleep(0.5)
    raise SystemExit("gave up waiting")

def lines(node):
    return bb("companion.state", node=node)["recent"]

wb.call("shell.view", {"view": "breadboard"})
until(lambda: wb.call("shell.state")["lens"] == "bench")
bb("bench.clear")
for name, kind in [("Alice", "companion"), ("Hill", "repeater"), ("Bob", "companion")]:
    bb("nodes.place", name=name, kind=kind)
wb.call("shell.link", {"a": "Alice", "b": "Hill", "band": "strong"})
wb.call("shell.link", {"a": "Hill", "b": "Bob", "band": "ok"})
time.sleep(1.5)                                   # the drawing reaches the session

bb("sim.play")                                    # starts the firmware, then plays
def up():
    s = bb("firmware.state")
    if s["failed"]:
        raise SystemExit(s["failed"])
    return s["total"] and s["running"] == s["total"]
until(up, 120)

def acquainted():
    for n in ("Alice", "Bob"):
        bb("console.cli", node=n, command="floodadv"); time.sleep(1.5)
    for n in ("Alice", "Bob"):
        bb("console.cli", node=n, command="contacts")
    time.sleep(1)
    return "contact: Bob" in lines("Alice") and "contact: Alice" in lines("Bob")
until(acquainted, 60)

bb("console.cli", node="Alice", command="msg Bob hello")
print(until(lambda: [l for l in lines("Alice") if "delivered to Bob" in l])[-1])
```

- **Both ends must have heard the other's advert.** With only Bob known to Alice,
  her message is sent, relayed and received by Bob's radio, and Bob's firmware
  drops it because it holds no key for her. Nothing reports an error; only the
  `delivered` line never comes.
- **The first advert after a start is often lost**, so advertise until both are
  listed rather than once.
- **`sent` is not `delivered`.** Report the second.
- **A transcript outlives `bench.clear`.** Reuse the name Alice and an old
  `delivered` line is still there. Compare the time at its start with
  `bb("sim.state")["now_ms"]`, or use new names.

## Real boards

`shell.runs_on` moves a node onto an emulated board running the image published
for the real one. Once it has taken, that node's `firmware_board` in
`bb("nodes.list")` names the board; `board` beside it stays empty on a bench.

- **It may need a download**: the board's build, and an emulator. Ask
  `wb.call("setup.check")`, tell the person what is missing and how big it is,
  and let them press the button or say yes. Never say a board works because it
  was placed.
- **One emulated board at a time** unless they ask for more. Each takes a core or
  more, and several make the run fall behind.
- **Look at the screen before you say it booted.** "Running" is the emulator, not
  the firmware. `bb("board.screenshot", node=)` writes a PNG and answers its path.
- `bb("board.press", node=, pin=, down=)`, `bb("board.touch", node=, x=, y=, down=)`
  and `bb("board.key", node=, text=)` work its buttons, touchscreen and keyboard.
- To flash a build, `bb("firmware.import", path=, role=, board=, label=)` and then
  `bb("firmware.set", node=, version=)`. For an IDE or a web flasher, give it a
  port with `bb("bench.serve", node=, kind="usb")` and plug it in with
  `bb("usb.plug", node=)`; the system may ask the person for permission.
- **Never edit somebody's firmware to make it run here.** A build that runs on
  the hardware and not on the bench is a fault in MeshBench: report it.

## Finish by showing, not only telling

The window is theirs. Leave it open on the thing you were asked about, selected,
and say what they are looking at. Do not close it, clear the bench or load
another over it afterwards. What is on the bench is saved by **File, Save**; if
the bench is worth keeping, say so.

A bench has no terrain and no weather, and its links are as strong as you said.
A message arriving here says the firmware works, not that a hillside link does.

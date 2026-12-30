# meshbench3

MeshBench 3: the same session as the workbench and headless mode (`session.Boot`), drawn by Wails v3 + Svelte. Its own module, so the main build and CI need neither Wails nor WebKit.

    make            # copies verbs.json and the brand fonts in, builds the frontend and bin/meshbench3
    make bindings   # after changing the Go API (needs wails3)
    make server     # the same app served to a browser, WAILS_SERVER_PORT picks the port
    make test       # boots real sessions and runs real firmware

`-fixture` opens a fixture (default Fife strict); `-control-socket` also answers scripts.

The Breadboard is a second session in the same process. Its node names carry a
`Board-` prefix inside that session, because a native node's storage directory
is named after the node and one Field node and one board node of the same name
would otherwise fight over it; the prefix never reaches the screen.

## Driving the window from a script

The control socket answers the Field's session, plus verbs for the window
itself. Each does what the same click does, and answers `asked`; the window
says why in a toast if it could not.

| Verb | Params | Does |
|---|---|---|
| `shell.view` | `view`: guided, full, start, map, breadboard; or `item`: a Full-mode item's id, such as `fleet`, `import`, `sweep` or `validate` | switches what the window shows |
| `shell.open` | `name`: a shipped network's file name or a path | opens a network as File > Open does, beside any already open |
| `shell.field` | `name`: part of an open network's name | brings a network open behind the one in front to the front, as its tab does |
| `shell.bench` | `template`: a template's id or label, or none for empty; or `saved`: a saved board's name | opens a Breadboard |
| `shell.select` | `node` | selects a node on the bench or map in view |
| `shell.tab` | `tab`: Overview, Power, Radio, ... | opens that tab of the selected node |
| `shell.runs_on` | `node`, `board`: a profile name, or `here` | runs a bench node on this computer or a board |
| `shell.battery` | `node`, `cells`, `cell_mah`, `chemistry` | fills that many of its board's slots |
| `shell.panel` | `node`, `charger`: own or mppt, `watts` | wires a panel to it |
| `shell.link` | `a`, `b`, `band`: strong, ok, weak, or none to remove | links two bench nodes; nothing else hears anything |
| `shell.wire` | `instrument`, `from` (omit for an unwired one), `node` (omit to unplug), `side` | moves an instrument's jumper |
| `shell.phone` | `node`, `on` | connects the phone app to a companion over Bluetooth, or `on: false` to disconnect |
| `shell.state` | | what the window shows: lens, node, tab, bench nodes |
| `breadboard.do` | `verb`, `params` | runs any verb on the Breadboard's session, by the names the board shows. `nodes.place` (`name`, `kind`: repeater, companion, room_server or observer) adds the part to the drawing, as the Parts list would, and answers once the session has it; a name already on the board is refused with `conflict`. `bench.clear` takes every part and instrument off and answers once the session is empty; `bench.close` closes the bench as its tab's × does, stopping every node, and does not save first |

### Scripts written for the classic app

The classic window's verbs work here unchanged, translated to what this
window has, so a script does not need to know which one it is driving:

| Classic verb | Here |
|---|---|
| `workspace.set` | Plan, Run, Debug, Validate and App open the Build, Run, Explain, Compare and Connect modes; Bench opens the Breadboard |
| `panel.open`, `panel.dock` | the item the panel became (Waterfall is `wf`, Budget is `linkb`, Planning is `coverage`), or a Dock tab for Events, Nodes and the timelines; an item's own id works too |
| `panel.pop_out`, `window.open` | the panel, Dock tab or map in a window of its own; a System section opens in place and says so |
| `panel.close`, `window.close` | close the open item, or a window by the name of what it shows |
| `node.window`, `node.boardview`, `node.output_window` | a node's own window, on the tab asked for (Hardware is Device, Antenna is Radio, Output is Console; Settings, Stats, Activity and SDR open on Overview) |
| `layout.reset` | the Dock and the panel back as they start |
| `view.save`, `view.load`, `view.list`, `view.delete` | arrangements: mode, item, Dock tab, Guided or Full, text size, panel sizes, and the windows open with their size and place |
| `ui.scale`, `ui.state` | the text size, and what the window shows |
| `map.centre`, `map.fit`, `map.zoom`, `map.filter`, `map.layer`, `tool.set` | the map's camera, name filter, layers and tool |

`panels.list` names everything `panel.open` takes.

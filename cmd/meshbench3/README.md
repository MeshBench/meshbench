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

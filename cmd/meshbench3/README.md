# meshbench3

MeshBench 3: the same session as the workbench and headless mode (`session.Boot`), drawn by Wails v3 + Svelte. Its own module, so the main build and CI need neither Wails nor WebKit.

    cp ../../docs/verbs.json data/
    (cd frontend && npm install && npx vite build)
    wails3 generate bindings -f '-tags gtk3' -clean=true -ts -i   # after changing the Go API
    go build -tags gtk3 -o bin/meshbench3 .

`-fixture` opens a fixture (default Fife strict); `-control-socket` also answers scripts.

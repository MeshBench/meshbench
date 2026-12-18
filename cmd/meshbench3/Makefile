# wails3 is often installed by go install and not on the PATH.
WAILS ?= $(shell command -v wails3 || echo $(HOME)/go/bin/wails3)

# MeshBench 3. Its own module, so none of this runs in the main build or CI.
BRANDFONT := ../../internal/ui/theme/brandfont
FONTS := Inter.ttf SpaceGrotesk.ttf JetBrainsMono-Regular.ttf JetBrainsMono-Bold.ttf

.PHONY: all assets bindings frontend app server test
all: app

# What is copied rather than tracked: the verb manifest and the brand faces
# both live elsewhere in the tree, and go:embed and Vite cannot reach them.
assets:
	mkdir -p data frontend/public/fonts
	cp ../../docs/verbs.json data/
	cd $(BRANDFONT) && cp $(FONTS) $(CURDIR)/frontend/public/fonts/

bindings: assets
	$(WAILS) generate bindings -f '-tags gtk3' -clean=true -ts -i

frontend: assets
	cd frontend && npm install && npx vite build

app: frontend
	go build -tags gtk3 -o bin/meshbench3 .

# The same app served to a browser, for screenshots and tests.
server: frontend
	go build -tags server,gtk3 -o bin/meshbench3-server .

test: assets
	go test -tags gtk3 -count=1 .

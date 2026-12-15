module github.com/MeshBench/meshbench/cmd/meshbench3

go 1.27.0

require (
	github.com/MeshBench/meshbench v0.0.0
	github.com/wailsapp/wails/v3 v3.1.0
)

require (
	github.com/coder/websocket v1.8.14 // indirect
	github.com/cogentcore/webgpu v0.23.0 // indirect
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/go-ole/go-ole v1.3.0 // indirect
	github.com/godbus/dbus/v5 v5.2.2 // indirect
	github.com/ulikunitz/xz v0.5.17 // indirect
	golang.org/x/sys v0.49.0 // indirect
	golang.org/x/term v0.46.0 // indirect
	golang.org/x/text v0.43.0 // indirect
)

replace github.com/MeshBench/meshbench => ../..

replace gioui.org => github.com/MeshBench/gio v0.10.3-0.20260902085926-ae831ef7121e

// Package linuxvm runs builds for a Linux board on a computer that is not
// Linux, inside one small Linux virtual machine a bench shares.
//
// The program still runs unmodified under virtual-sx1262's preload library,
// which still reaches the engine's bridge over TCP - to a port the agent, the
// guest's first process, listens on for that node, and carries to the host
// over the VM's one channel (see Mux). The host connects it to the real bridge,
// so nothing about the bridge changes. The agent is also handed each program
// and told to start and stop it. One VM for every Linux node on a
// bench, because a VM per node would cost a kernel's memory each.
package linuxvm

// Request and Reply are what the agent and the host speak on channel 0.
//
// Host to agent: ping, put (a file), start, stop.
// Agent to host: the reply to each request, by its id; an open event when a
// node's program connects to its bridge, naming the channel it is carried on;
// and an exit event when a program ends however it ends.
type Request struct {
	ID   int      `json:"id"`
	Op   string   `json:"op"`             // put, start, stop
	Name string   `json:"name,omitempty"` // the node, for start and stop
	Path string   `json:"path,omitempty"` // put: where; start: what to run
	Data []byte   `json:"data,omitempty"` // put
	Mode uint32   `json:"mode,omitempty"` // put
	Args []string `json:"args,omitempty"` // start
	Env  []string `json:"env,omitempty"`  // start
	Dir  string   `json:"dir,omitempty"`  // start
}

type Reply struct {
	ID     int    `json:"id,omitempty"`
	Error  string `json:"error,omitempty"`
	PID    int    `json:"pid,omitempty"`
	Event  string `json:"event,omitempty"` // open, exit
	Chan   uint16 `json:"chan,omitempty"`  // open
	Name   string `json:"name,omitempty"`
	Code   int    `json:"code,omitempty"`
	Stderr string `json:"stderr,omitempty"`
}

// PortName is the virtio-serial port the host and the agent talk over.
const PortName = "org.meshbench.0"

// GuestPreload is where the image keeps the preload library.
const GuestPreload = "/opt/meshbench/libmeshbench-preload.so"

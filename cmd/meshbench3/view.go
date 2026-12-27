package main

import "github.com/MeshBench/meshbench/internal/app/state"

// The view is the part of a session's snapshot the window draws, trimmed
// and named for it, so the front end never reads the store's own types.

// Node is one node as the map and the inspector draw it.
type Node struct {
	Name    string  `json:"name"`
	Kind    string  `json:"kind"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
	Board   string  `json:"board"`
	Version string  `json:"version"`
	// Running is the build its process was started on, only when that is not
	// Version: a pin waits for the next start.
	Running string `json:"running,omitempty"`
	// Flashed is a board running what was written to it over USB.
	Flashed bool `json:"flashed,omitempty"`
	// USBPort is the serial port it is on while plugged in over USB.
	USBPort string `json:"usb_port,omitempty"`
	// Unsaved are settings its firmware holds only in memory, and Lost those
	// a restart has thrown away.
	Unsaved []string `json:"unsaved,omitempty"`
	Lost    []string `json:"lost,omitempty"`
	Height  float64  `json:"height"`
	TxDBm   float64  `json:"tx"`
	Regions []string `json:"regions"`
	Scope   string   `json:"scope"`
	State   string   `json:"state"`
	// StoppedWhy is why it is not running, when nobody asked it to stop.
	StoppedWhy string `json:"stopped_why,omitempty"`
	Backend    string `json:"backend"`
	Hardware   string `json:"hardware"`
	Sent       int    `json:"sent"`
	Heard      int    `json:"heard"`
	// LastHeard is the simulated millisecond this node last heard anything;
	// zero is never.
	LastHeard uint32 `json:"lastHeard"`
	// Crash is what the board's console said about falling over, absent for a
	// board that has not.
	Crash *Crash `json:"crash,omitempty"`
}

// Crash is a board's panics as its console printed them, or its restarts where
// it printed no reason.
type Crash struct {
	Count  int    `json:"count"`
	Last   string `json:"last"`
	Reason string `json:"reason"`
	Quiet  bool   `json:"quiet"`
	Before string `json:"before"`
}

// Clock is what the run's zero reads as, in milliseconds since 1970, and the
// place whose local time is shown beside UTC.
type Clock struct {
	Zero float64 `json:"zero"`
	Zone string  `json:"zone"`
}

// View is the part of the snapshot the interface draws, sent whenever the
// snapshot moves on.
type View struct {
	Seq     uint64 `json:"seq"`
	NowMs   uint32 `json:"now"`
	Playing bool   `json:"playing"`
	// Clock is the date and time the run stands for.
	Clock Clock `json:"clock"`
	// Starting is Play pressed and the mesh still coming up.
	Starting bool    `json:"starting"`
	Speed    float64 `json:"speed"`
	// Factor is the speed asked for, in simulated seconds a second; Speed is
	// the one the run is managing.
	Factor float64 `json:"factor"`
	// Warnings are what went wrong and has not been put away, and Session
	// tells one session's from another's, whose ids start again.
	Warnings []state.Warning `json:"warnings"`
	Session  int             `json:"session"`
	// RFMode is which physics decides reception, so the chip can say which
	// one is on rather than naming one whatever the run is using.
	RFMode  string   `json:"rfMode"`
	Project string   `json:"project"`
	Status  string   `json:"status"`
	Log     []string `json:"log"`
	Nodes   []Node   `json:"nodes"`
	// Selected is the session's own selection, so a script's shows here.
	Selected []string `json:"selected"`
	// EventTotal is every event so far, of which Events is the tail.
	EventTotal int `json:"eventTotal"`
	// KeepAbove is whether windows beside the main one stay above it.
	KeepAbove bool `json:"keepAbove"`
	// Sends is the transmissions in the session's whole event tail.
	Sends  []Event        `json:"sends"`
	Links  [][6]float64   `json:"links"`  // a, b, km, margin, a→b, b→a
	Trails [][4]int       `json:"trails"` // from, to, delivered, sent at (ms): the last names it, so each is drawn once
	Jobs   []string       `json:"jobs"`
	Events []Event        `json:"events"`
	Counts map[string]int `json:"counts"`
	Calib  string         `json:"calib"`
	Comps  []Comp         `json:"comps"`
	Exp    Exp            `json:"exp"`
	// Budgets are the two directions of the link last asked about, each a
	// row of named decibels.
	Budgets []map[string]any `json:"budgets"`
	// Pinned are the links running on a measured loss instead of the model's.
	Pinned []Pin `json:"pinned"`
	// CovKey changes whenever a new coverage raster lands, so the map knows
	// to fetch it.
	CovKey string `json:"covKey"`
	// Packet is the transmission last opened, dissected, as the session
	// describes it; nil when none is open.
	Packet map[string]any `json:"packet"`
	// Closed is a bench with no session: everything on it has stopped.
	Closed bool `json:"closed"`
	// Dirty is a change a save would keep; Name is what Save writes to, empty
	// until it has one.
	Dirty bool   `json:"dirty"`
	Name  string `json:"name"`
	// Undo and Redo are what each would act on, in words, or empty.
	Undo string `json:"undo"`
	Redo string `json:"redo"`
	// Area is the box round the study area, west, south, east, north, or
	// empty: where the map opens while there are no nodes to fit.
	Area []float64 `json:"area"`
	// Areas is each study area by name.
	Areas []string `json:"areas"`
	// RunUntil is the simulated second a run to a time stops at; zero is open.
	RunUntil float64 `json:"runUntil"`
	// Capture is the file packets are being recorded to, empty when none
	// is, so a recording is never left running unseen.
	Capture string `json:"capture"`
	// Results are the checks scripts have recorded with test.record.
	Results []CheckResult `json:"results"`
	// Ground is what elevation the answers stand on: terrain, partial or
	// bare-earth, empty until a measurement has asked; GroundNote says what
	// that does to them. Buildings is the footprint directory in force,
	// empty for none.
	Ground     string `json:"ground"`
	GroundNote string `json:"groundNote"`
	Buildings  string `json:"buildings"`
	// Others is the Fields open behind this one, for their tabs, and Order
	// is where this one's tab sits among them.
	Others []FieldTab `json:"others"`
	Order  int        `json:"order"`
}

type Event struct {
	At     uint32  `json:"at"`
	Kind   string  `json:"kind"`
	From   string  `json:"from"`
	To     string  `json:"to"`
	SNR    float64 `json:"snr"`
	Class  string  `json:"class"`
	Detail string  `json:"detail"`
	Packet uint64  `json:"packet"`
}

// Exp is the A/B matrix as far as it has got: one summary per arm, and
// what it concluded or why it cannot yet.
type Exp struct {
	Arms []map[string]any `json:"arms"`
	// Cells is how many runs have finished, not how many were asked for.
	Cells   int    `json:"cells"`
	Verdict string `json:"verdict"`
	Warning string `json:"warning"`
}

func runsDone(rows []state.RunRow) int {
	n := 0
	for _, r := range rows {
		if r.State == "done" || r.State == "failed" {
			n++
		}
	}
	return n
}

// Comp is a companion session: the chat the phone app would show.
type Comp struct {
	Node      string `json:"node"`
	Connected bool   `json:"connected"`
	// Ready is the node having answered since it was connected, which is
	// what companion.send waits for.
	Ready    bool     `json:"ready"`
	Channels []string `json:"channels"`
	Scope    string   `json:"scope"`
	Msgs     []Msg    `json:"msgs"`
	Serving  string   `json:"serving"`
	// Contacts are who the node holds, as a phone lists them: a direct
	// message can only go to one of these.
	Contacts []Contact `json:"contacts"`
}

type Contact struct {
	Name string `json:"name"`
	Hops int    `json:"hops"`
	Seen string `json:"seen"`
}

type Msg struct {
	From string  `json:"from"`
	Text string  `json:"text"`
	Mine bool    `json:"mine"`
	Ch   int     `json:"ch"`
	Hops int     `json:"hops"`
	SNR  float64 `json:"snr"`
	At   string  `json:"at"`
	// To is a sent direct message's recipient; a received one is From its
	// sender with Ch -1. Delivered is its ack having come back.
	To        string `json:"to,omitempty"`
	Delivered bool   `json:"delivered,omitempty"`
}

// Pin is a link running on a measured path loss, and where the figure came from.
type Pin struct {
	A      string  `json:"a"`
	B      string  `json:"b"`
	LossDB float64 `json:"loss_db"`
	Note   string  `json:"note"`
}

// CheckResult is one check a script recorded, as the results list draws it.
type CheckResult struct {
	Name string `json:"name"`
	Pass bool   `json:"pass"`
	Want string `json:"want,omitempty"`
	Got  string `json:"got,omitempty"`
	Note string `json:"note,omitempty"`
	AtMs uint32 `json:"at_ms"`
}

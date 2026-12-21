// What this machine can run, and what it is running.
package meshbench

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Firmware is the library. Live.
type Firmware struct{ w *Workbench }

// Firmware reaches the builds.
func (w *Workbench) Firmware() Firmware { return Firmware{w} }

// Library is every build, published or on disk, with what runs it.
func (f Firmware) Library(ctx context.Context) ([]Build, error) {
	var out struct {
		Builds []Build `json:"builds"`
	}
	return out.Builds, f.w.CallInto(ctx, "firmware.library", nil, &out)
}

// Choice is one build a node could change to.
type Choice struct {
	Version string `json:"version"`
	Role    string `json:"role"`
	OnDisk  bool   `json:"on_disk"`
	Bytes   int64  `json:"bytes"`
	Current bool   `json:"current"`
	Release bool   `json:"release"`
	Newest  bool   `json:"newest"`
}

// Choices is the builds one node could change to: its role's builds for this
// computer, newest release first.
func (f Firmware) Choices(ctx context.Context, node string) ([]Choice, error) {
	var out struct {
		Builds []Choice `json:"builds"`
	}
	return out.Builds, f.w.CallInto(ctx, "firmware.choices", map[string]string{"node": node}, &out)
}

// OnDisk is only the ones this machine actually holds, which is the only thing
// that decides what a node can run. A build that failed to download and one in
// daily use look identical from anywhere else.
func (f Firmware) OnDisk(ctx context.Context) ([]Build, error) {
	all, err := f.Library(ctx)
	if err != nil {
		return nil, err
	}
	var out []Build
	for _, b := range all {
		if b.OnDisk {
			out = append(out, b)
		}
	}
	return out, nil
}

// Find is one build by version, and by board where the version alone is
// ambiguous - which it is for every board image, because "wadamesh" is not a
// build until it is wadamesh for a particular piece of hardware.
func (f Firmware) Find(ctx context.Context, version string, board Board) (Build, error) {
	all, err := f.Library(ctx)
	if err != nil {
		return Build{}, err
	}
	for _, b := range all {
		if b.Version == version && (board == "" || b.Board == board) {
			return b, nil
		}
	}
	return Build{}, &Refused{Verb: "firmware.library", Code: "not_found",
		Message: fmt.Sprintf("no build %q for board %q", version, board),
		kind:    ErrNotFound}
}

// BuildID says which build a call means.
//
// All three names travel together where they are known, so a call cannot land
// on a different build that happens to share a label. Version alone is
// accepted and the workbench refuses it when it is ambiguous, rather than
// guessing - acting on the wrong build is a rename of somebody else's image.
type BuildID struct {
	Version string
	Role    Role
	Board   Board
}

// ID is the identity of a build already in hand.
func (b Build) ID() BuildID {
	return BuildID{Version: b.Version, Role: b.Role, Board: b.Board}
}

func (id BuildID) params() map[string]any {
	p := map[string]any{"version": id.Version}
	if id.Role != "" {
		p["role"] = string(id.Role)
	}
	if id.Board != "" {
		p["board"] = string(id.Board)
	}
	return p
}

// Details is everything known about one build: where it is, what it is, and
// what has been decided about it.
func (f Firmware) Details(ctx context.Context, id BuildID) (BuildDetails, error) {
	var out BuildDetails
	return out, f.w.CallInto(ctx, "firmware.details", id.params(), &out)
}

// BuildChange is what to change about a build. Every field left at its zero
// value is left alone, which is why the settings are pointers: "leave this
// setting" and "turn it off" are different answers, and a bool cannot say
// both.
type BuildChange struct {
	// Label, NewRole and NewBoard rename the build, which moves the file: the
	// name is the identity, because a board image is stored as
	// <board>/<role>@<label>.bin and nothing else records what it is. Nodes
	// pinned to the old name are repointed, or they would fail at their next
	// start with "no image in the cache" about a build sitting in the library
	// under its new name.
	Label    string
	NewRole  Role
	NewBoard Board

	CoprocAtReset *bool
	CardRequired  *bool
	// Dialect is the console vocabulary the build speaks: "meshcore", "none",
	// or another name. A node running anything but MeshCore's is not sent
	// provisioning.
	Dialect *string
	Notes   *string
	// Linux starts a build for this machine as a program for a Linux board:
	// a map of args, env, spidev, gpiochip, dio1, busy, nss and reset, or
	// false to make it a MeshBench native build again. Nil leaves it alone.
	Linux any
}

// Update renames a build, moves it to another board or role, or changes how it
// is run, and reports it as it now stands.
func (f Firmware) Update(ctx context.Context, id BuildID, c BuildChange) (BuildDetails, error) {
	p := id.params()
	if c.Label != "" {
		p["label"] = c.Label
	}
	if c.NewRole != "" {
		p["new_role"] = string(c.NewRole)
	}
	if c.NewBoard != "" {
		p["new_board"] = string(c.NewBoard)
	}
	if c.CoprocAtReset != nil {
		p["coproc_at_reset"] = *c.CoprocAtReset
	}
	if c.CardRequired != nil {
		p["card_required"] = *c.CardRequired
	}
	if c.Dialect != nil {
		p["dialect"] = *c.Dialect
	}
	if c.Notes != nil {
		p["notes"] = *c.Notes
	}
	if c.Linux != nil {
		p["linux"] = c.Linux
	}
	var moved struct {
		Role    Role   `json:"role"`
		Version string `json:"version"`
		Board   Board  `json:"board"`
	}
	if err := f.w.CallInto(ctx, "firmware.update", p, &moved); err != nil {
		return BuildDetails{}, err
	}
	// Read back under whatever it is called now, which is not what it was
	// called if this was a rename.
	return f.Details(ctx, BuildID{Version: moved.Version, Role: moved.Role, Board: moved.Board})
}

// Window opens the build's own window, which is what a click on a library row
// does. Refused by a workbench with no interface.
func (f Firmware) Window(ctx context.Context, id BuildID) error {
	_, err := f.w.Call(ctx, "firmware.window", id.params())
	return err
}

// Scan asks the catalogue what is published, which is how a build nobody has
// downloaded becomes offerable.
func (f Firmware) Scan(ctx context.Context) error {
	return f.w.Do(ctx, "firmware.rescan", nil)
}

// Download fetches one. It returns once the download has been asked for, not
// once it has landed: wait on the job.
// role is a plain string here and a Role everywhere else, deliberately: this
// one may be spelt as a published release asset spells it ("repeater"), which
// the workbench turns into the application name, as it does at every verb.
func (f Firmware) Download(ctx context.Context, role, version string, board Board) error {
	p := map[string]any{"role": role, "version": version}
	if board != "" {
		p["board"] = board
	}
	return f.w.Do(ctx, "firmware.download", p)
}

// Import takes a build from a path - the one way a locally built image gets
// into the library.
//
// label is what the library will know it by and what a node pins. Left empty
// it is a timestamp, so importing twice gives two builds rather than one that
// quietly replaced the other - which matters the moment you want to put the
// new one on a node and delete the old.
func (f Firmware) Import(ctx context.Context, path string, role Role, board Board,
	label string) (Build, error) {
	p := map[string]any{"path": path, "role": role}
	if board != "" {
		p["board"] = board
	}
	if label != "" {
		p["label"] = label
	}
	var out Build
	return out, f.w.CallInto(ctx, "firmware.import", p, &out)
}

// FileRow is one file as Inspect reads it: what it is, what it would be
// imported as, whether it runs there and why not, and the nodes it fits.
type FileRow struct {
	Path   string         `json:"path"`
	File   string         `json:"file"`
	Facts  map[string]any `json:"facts"`
	Board  string         `json:"board"`
	Boards []string       `json:"boards"`
	Role   string         `json:"role"`
	Label  string         `json:"label"`
	Runs   bool           `json:"runs"`
	Why    string         `json:"why"`
	Nodes  []string       `json:"nodes"`
}

// Inspect says what each file or folder of builds is, importing nothing: the
// dry run behind ImportMany.
func (f Firmware) Inspect(ctx context.Context, paths ...string) ([]FileRow, error) {
	var out struct {
		Rows []FileRow `json:"rows"`
	}
	err := f.w.CallInto(ctx, "firmware.inspect", map[string]any{"paths": paths}, &out)
	return out.Rows, err
}

// ImportItem is one file for ImportMany; what is left empty is answered as
// Inspect answers it.
type ImportItem struct {
	Path  string `json:"path"`
	Board string `json:"board,omitempty"`
	Role  string `json:"role,omitempty"`
	Label string `json:"label,omitempty"`
}

// Imported is one file's outcome from ImportMany.
type Imported struct {
	File    string   `json:"file"`
	Version string   `json:"version"`
	Board   string   `json:"board"`
	Role    string   `json:"role"`
	Why     string   `json:"why"`
	Pinned  []string `json:"pinned"`
}

// ImportMany imports several builds at once. pin puts each on the nodes it
// fits, and apply restarts the running ones on it now.
func (f Firmware) ImportMany(ctx context.Context, items []ImportItem, pin, apply bool) ([]Imported, error) {
	var out struct {
		Rows []Imported `json:"rows"`
	}
	err := f.w.CallInto(ctx, "firmware.import_many",
		map[string]any{"items": items, "pin": pin, "apply": apply}, &out)
	return out.Rows, err
}

// Watch takes a build again whenever the file it was imported from changes,
// and restarts the nodes running it; on false stops.
func (f Firmware) Watch(ctx context.Context, version string, board Board, on bool) error {
	return f.w.CallInto(ctx, "firmware.watch",
		map[string]any{"version": version, "board": board, "on": on}, nil)
}

// Watched is a build being watched and the file it is taken from.
type Watched struct {
	Version   string `json:"version"`
	Role      string `json:"role"`
	Board     string `json:"board"`
	Source    string `json:"source"`
	SourceSum string `json:"source_sum"`
}

// Watching lists the builds being watched.
func (f Firmware) Watching(ctx context.Context) ([]Watched, error) {
	var out struct {
		Builds []Watched `json:"builds"`
	}
	err := f.w.CallInto(ctx, "firmware.watching", map[string]any{}, &out)
	return out.Builds, err
}

// Reload takes a build again from its file now, and answers the running nodes
// it restarted.
func (f Firmware) Reload(ctx context.Context, version string, board Board) ([]string, error) {
	var out struct {
		Restarted []string `json:"restarted"`
	}
	err := f.w.CallInto(ctx, "firmware.reload", map[string]any{"version": version, "board": board}, &out)
	return out.Restarted, err
}

// Delete removes a build from the cache, and says what it removed.
//
// By path, and the workbench refuses any path outside the firmware cache. A
// build nodes are still pinned to will go: they keep the pin, which then
// cannot be honoured and fails at start - so move them onto the replacement
// first.
func (f Firmware) Delete(ctx context.Context, b Build) (string, error) {
	if b.Path == "" {
		return "", fmt.Errorf("meshbench: %s has no path on this machine to delete",
			b.Describe())
	}
	var out struct {
		Deleted string `json:"deleted"`
	}
	return out.Deleted, f.w.CallInto(ctx, "firmware.delete",
		map[string]any{"path": b.Path}, &out)
}

// Build compiles a MeshCore checkout and puts the results in the library.
//
// Both roles from one call unless one is named, deliberately. A locally built
// repeater compiled against a stale shim once answered console output with
// 0x06 where the host expects 0x07: it connected, misbehaved and exited. Two
// arms of a comparison built at different moments from different trees measure
// the build process rather than the firmware, so the easy thing to do here is
// the thing that builds them together.
//
// It returns once the work has started. Wait on it: a MeshCore build is a
// minute or two per role.
func (f Firmware) Build(ctx context.Context, checkout, role, label string) (Job, error) {
	p := map[string]any{"source": checkout}
	if role != "" {
		p["role"] = role
	}
	if label != "" {
		p["label"] = label
	}
	var out struct {
		Job string `json:"job"`
	}
	if err := f.w.CallInto(ctx, "firmware.build", p, &out); err != nil {
		return Job{}, err
	}
	return Job{w: f.w, id: out.Job}, nil
}

// BuildRef fetches a branch, or a pull request written "#123", and builds
// it. repo is owner/name on GitHub, a URL, or a folder on this computer, and
// empty means meshcore-dev/MeshCore. It returns once the fetch has started,
// with the job to wait on and the label the builds will carry: "pr123", or
// the branch, unless label is given.
func (f Firmware) BuildRef(ctx context.Context, repo, ref, role, label string) (Job, string, error) {
	p := map[string]any{"ref": ref}
	if repo != "" {
		p["repo"] = repo
	}
	if role != "" {
		p["role"] = role
	}
	if label != "" {
		p["label"] = label
	}
	var out struct {
		Job   string `json:"job"`
		Label string `json:"label"`
	}
	if err := f.w.CallInto(ctx, "firmware.build_ref", p, &out); err != nil {
		return Job{}, "", err
	}
	return Job{w: f.w, id: out.Job}, out.Label, nil
}

// BuildResult is the last build's outcome: "ok", what was "built" or the
// "reason" it stopped, the toolchain's last lines as "tail" and the whole
// "log" file. A failed build also fails its job, so waiting on it errors;
// this is where to read why.
func (f Firmware) BuildResult(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	err := f.w.CallInto(ctx, "firmware.build_result", nil, &out)
	return out, err
}

// BuildAndWait is the same, blocking, for a caller with nothing else to do -
// which is most of them.
func (f Firmware) BuildAndWait(ctx context.Context, checkout string,
	timeout time.Duration) ([]Build, error) {
	job, err := f.Build(ctx, checkout, "", "")
	if err != nil {
		return nil, err
	}
	if timeout <= 0 {
		timeout = 30 * time.Minute
	}
	if err := job.Wait(ctx, timeout); err != nil {
		return nil, err
	}
	// What the library holds afterwards that it did not before is the honest
	// answer, and it is also the one a caller can pin a node to.
	all, err := f.Library(ctx)
	if err != nil {
		return nil, err
	}
	var built []Build
	for _, b := range all {
		if strings.HasPrefix(b.Version, "local-") {
			built = append(built, b)
		}
	}
	return built, nil
}

// UseWhatIsHere pins every role that needs one to the newest build on this
// machine, and reports what it chose.
//
// What a script wants almost every time: this mesh, whatever this machine
// holds, rather than a version typed into the script that goes stale. A run
// refuses to start until every role is answered, so the alternative is the
// same loop written out in every caller.
//
// It refuses by name when a role has nothing, because "no companion build" is
// a thing to go and fix rather than a reason to start a mesh with a silent
// hole in it.
func (f Firmware) UseWhatIsHere(ctx context.Context) (map[Role]Build, error) {
	needed, err := f.Needed(ctx)
	if err != nil {
		return nil, err
	}
	have, err := f.OnDisk(ctx)
	if err != nil {
		return nil, err
	}
	chosen := map[Role]Build{}
	for _, want := range needed {
		var pick Build
		for _, b := range have {
			if b.Role == want.Role && b.Board == "" {
				pick = b
			}
		}
		if pick.Version == "" {
			return nil, &Refused{Verb: "firmware.needed", Code: "not_found",
				Message: fmt.Sprintf(
					"no %s build on this machine: meshbench firmware download %s",
					want.Role, want.Role),
				kind: ErrNotFound}
		}
		if err := f.UseForRole(ctx, want.Role, pick); err != nil {
			return nil, err
		}
		chosen[want.Role] = pick
	}
	return chosen, nil
}

// UseForRole pins every node of a role to one build.
func (f Firmware) UseForRole(ctx context.Context, role Role, b Build) error {
	return f.w.Do(ctx, "firmware.set", map[string]any{
		"role": role, "version": b.Version})
}

// Start brings up firmware on every node.
//
// Asynchronous, and always has been: it answers with what it has begun, not
// with what is up. It was synchronous once, and on 155 nodes that froze the
// window and the socket together for as long as it was left - which read as a
// crash and was reported as one. Wait with WaitStarted.
func (f Firmware) Start(ctx context.Context) error {
	return f.w.Do(ctx, "firmware.start", nil)
}

// State is how far a start has got.
func (f Firmware) State(ctx context.Context) (FirmwareState, error) {
	var st FirmwareState
	return st, f.w.CallInto(ctx, "firmware.state", nil, &st)
}

// WaitStarted waits for every node's firmware to be up.
//
// Generous by default where a caller passes nothing: real firmware on a large
// network is minutes, and on emulated boards it is longer.
// WaitStarted waits for every node's firmware to be up.
//
// Nodes here is the nodes that run firmware, which is not every node: an SDR
// observer and an emitter never boot one. It used to be every node, so a
// fixture holding either reported "56 of 58" until the timeout with no way to
// see which two.
//
// Which is why this names the stragglers rather than counting them. Ten
// minutes of "56 of 58" tells you nothing; two node names tell you whether a
// build is missing or a board is wedged.
func (f Firmware) WaitStarted(ctx context.Context, timeout time.Duration) error {
	if timeout <= 0 {
		timeout = 10 * time.Minute
	}
	var named time.Time
	var last string
	return waitFor(ctx, timeout, "firmware to come up", func() (bool, string, error) {
		st, err := f.State(ctx)
		if err != nil {
			return false, "", err
		}
		if !st.Starting && st.Nodes > 0 && st.Running >= st.Nodes {
			return true, "", nil
		}
		// The names cost a /proc read per node and this polls while firmware
		// is starting, which is the busiest moment there is. Once every ten
		// seconds: often enough for something a person only reads when the wait
		// fails, rare enough not to become the fault it was meant to explain.
		if time.Since(named) >= 10*time.Second {
			named = time.Now()
			if stats, err := f.w.NodeStats(ctx); err == nil {
				var waiting []string
				for _, s := range stats {
					if !s.Running {
						waiting = append(waiting, s.Name)
					}
				}
				switch {
				case len(waiting) == 0:
					last = ""
				case len(waiting) > 4:
					last = "; waiting on " + strings.Join(waiting[:4], ", ") +
						fmt.Sprintf(" and %d more", len(waiting)-4)
				default:
					last = "; waiting on " + strings.Join(waiting, ", ")
				}
			}
		}
		return false, fmt.Sprintf("%d of %d running%s", st.Running, st.Nodes, last), nil
	})
}

// Needed is the roles this scenario has nodes for and no build pinned to, with
// what could be pinned. A run refuses to start until every one is answered.
func (f Firmware) Needed(ctx context.Context) ([]RoleNeed, error) {
	var out struct {
		Roles []RoleNeed `json:"roles"`
	}
	return out.Roles, f.w.CallInto(ctx, "firmware.needed", nil, &out)
}

// RoleNeed is one role with nothing to run. Snapshot.
type RoleNeed struct {
	Role    Role     `json:"role"`
	Nodes   int      `json:"nodes"`
	Choices []string `json:"choices"`
}

// NodeStats is what every node is costing and doing. Snapshot.
//
// Separate from NodeInfo because one is what the network *is* and the other is
// what it is *doing*: they change on different timescales and the store
// publishes them apart.
type NodeStat struct {
	Name     string `json:"name"`
	Backend  string `json:"backend"`
	Firmware string `json:"firmware"`
	Running  bool   `json:"running"`
	State    string `json:"state"`
	Board    string `json:"board"`
	PID      int    `json:"pid"`
	RSSBytes int64  `json:"rss_bytes"`
	CPUms    int64  `json:"cpu_ms"`
	Sent     int    `json:"sent"`
	Heard    int    `json:"heard"`
}

// NodeStats samples every node and returns what it found.
//
// A sample, not a read: it costs a /proc read per node, which is why the
// window only does it while somebody is looking at the panel.
func (w *Workbench) NodeStats(ctx context.Context) ([]NodeStat, error) {
	var out struct {
		Stats []NodeStat `json:"stats"`
	}
	return out.Stats, w.CallInto(ctx, "nodes.stats", nil, &out)
}

package session

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/fakenative"
)

// runningMesh is a small mesh of stand-ins, started and playing.
func runningMesh(t *testing.T, names ...string) (*state.Store, context.Context) {
	t.Helper()
	d := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", d)
	t.Setenv("APPDATA", d)
	t.Setenv(fakenative.EnvMode, fakenative.ModeAttach)
	t.Setenv(firmware.EnvNativeBinary, fakenative.Path())
	t.Setenv(firmware.EnvNodeFS, t.TempDir())
	st, ctx := bulkSession(t, names...)
	for _, n := range names {
		ask(t, st, ctx, "node.set_firmware_only", map[string]any{"node": n, "version": "stand-in"})
	}
	eventually(t, "the links", func() bool {
		return ask(t, st, ctx, "sim.state", nil)["links_measured"] == true
	})
	ask(t, st, ctx, "sim.start", nil)
	eventually(t, "the first start", func() bool { return up(st, ctx) == len(names) })
	ask(t, st, ctx, "sim.play", nil)
	eventually(t, "the clock", func() bool { return st.Snapshot().NowMs > 0 })
	return st, ctx
}

func ask(t *testing.T, st *state.Store, ctx context.Context, verb string, p any) map[string]any {
	t.Helper()
	v, err := st.Do(ctx, verb, p)
	if err != nil {
		t.Fatalf("%s: %v", verb, err)
	}
	m, _ := v.(map[string]any)
	return m
}

func up(st *state.Store, ctx context.Context) int {
	v, err := st.Do(ctx, "firmware.state", nil)
	if err != nil {
		return -1
	}
	n, _ := v.(map[string]any)["running"].(int)
	return n
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("%s never happened", what)
}

// Deleting one repeater of eleven stopped the other ten and left the transport
// saying playing. A change to the network brings back what it took down.
func TestChangingTheNetworkBringsItsFirmwareBack(t *testing.T) {
	st, ctx := runningMesh(t, "a", "b", "c")
	for _, c := range []struct {
		verb string
		p    any
		want int
	}{
		{"nodes.delete", map[string]any{"node": "c"}, 2},
		{"nodes.place", map[string]any{"name": "d", "kind": "simple-repeater", "lat": 56.1, "lon": -3.1}, 3},
		{"nodes.delete_many", map[string]any{"nodes": []any{"d"}}, 2},
		{"rf.excess_loss", map[string]any{"db": 12.0}, 2},
	} {
		ask(t, st, ctx, c.verb, c.p)
		eventually(t, "firmware back after "+c.verb, func() bool { return up(st, ctx) == c.want })
		eventually(t, "the clock moving after "+c.verb, func() bool {
			w := st.Snapshot()
			return w.Playing && w.NowMs > 0
		})
	}
}

// Two changes, the second while the first is still coming back: the start that
// was under way belonged to a network that has gone.
func TestAChangeDuringAComeBackIsStillBroughtBack(t *testing.T) {
	st, ctx := runningMesh(t, "a", "b", "c", "d")
	ask(t, st, ctx, "nodes.delete", map[string]any{"node": "d"})
	ask(t, st, ctx, "nodes.delete", map[string]any{"node": "c"})
	eventually(t, "both survivors", func() bool { return up(st, ctx) == 2 && st.Snapshot().NowMs > 0 })
}

// One node flashed on a mesh whose other builds are not here was stopped by the
// next change and left there, with the run paused over builds nobody had asked
// for. What was up comes back, and the run carries on.
func TestAPartlyRunningNetworkBringsBackWhatWasUp(t *testing.T) {
	st, ctx := runningMesh(t, "a", "b")
	// From here only repeaters have a build, so a room server has none.
	dir := t.TempDir()
	prog, err := os.ReadFile(fakenative.Path())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, firmware.NativeBinaryName("simple_repeater")), prog, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv(firmware.EnvNativeBinary, dir)
	place := func(name string) {
		ask(t, st, ctx, "nodes.place", map[string]any{"name": name, "kind": "room-server", "lat": 56.1, "lon": -3.1})
	}
	place("room")
	eventually(t, "a whole network missing one pausing", func() bool { return !st.Snapshot().Playing })
	ask(t, st, ctx, "node.start", map[string]any{"node": "a"})
	ask(t, st, ctx, "sim.play", nil)
	place("room 2")
	eventually(t, "a back, alone", func() bool {
		w := st.Snapshot()
		return up(st, ctx) == 1 && w.Playing && w.NowMs > 0
	})
}

// Three nodes switched on out of eleven, their masts raised, and all eleven
// came up. A change brings back the nodes that were on and no others.
func TestAChangeDoesNotStartNodesThatWereOff(t *testing.T) {
	st, ctx := runningMesh(t, "a", "b", "c")
	ask(t, st, ctx, "sim.pause", nil)
	ask(t, st, ctx, "node.stop", map[string]any{"node": "b"})
	ask(t, st, ctx, "node.stop", map[string]any{"node": "c"})
	eventually(t, "only a on", func() bool { return up(st, ctx) == 1 })
	ask(t, st, ctx, "radio.preset", map[string]any{"preset": "EU/UK (Narrow)", "nodes": []any{"a"}})
	eventually(t, "a back", func() bool { return up(st, ctx) == 1 })
	for end := time.Now().Add(time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if n := up(st, ctx); n > 1 {
			t.Fatalf("%d nodes are on, wanted a alone", n)
		}
	}
}

// A paused run stays paused: its firmware comes back, its clock does not move.
func TestAPausedRunComesBackPaused(t *testing.T) {
	st, ctx := runningMesh(t, "a", "b", "c")
	ask(t, st, ctx, "sim.pause", nil)
	ask(t, st, ctx, "nodes.delete", map[string]any{"node": "c"})
	eventually(t, "firmware back", func() bool { return up(st, ctx) == 2 })
	if st.Snapshot().Playing {
		t.Error("a paused run started playing because a node was deleted")
	}
}

// Going back to a kept moment replays with the firmware living it again, which
// is what the panel promises. It replayed over nodes with nothing running.
func TestGoingBackRunsTheFirmwareThroughTheReplay(t *testing.T) {
	st, ctx := runningMesh(t, "a", "b", "c")
	eventually(t, "a moment worth keeping", func() bool { return st.Snapshot().NowMs > 300 })
	kept := ask(t, st, ctx, "session.checkpoint", map[string]any{"name": "kept"})["now_ms"].(uint32)
	ask(t, st, ctx, "nodes.delete", map[string]any{"node": "c"})
	ask(t, st, ctx, "session.restore", map[string]any{"name": "kept"})
	eventually(t, "the replay", func() bool { return st.Snapshot().NowMs >= kept })
	if n := up(st, ctx); n != 3 {
		t.Errorf("%d of 3 nodes running at the end of the replay", n)
	}
}

// A node whose program has died read as running, with nothing said, and Start
// answered that it was already running.
func TestADeadNodeSaysSoAndCanBeStarted(t *testing.T) {
	st, ctx := runningMesh(t, "a", "b", "c")
	row := func(name string) map[string]any {
		for _, r := range ask(t, st, ctx, "nodes.stats", nil)["stats"].([]map[string]any) {
			if r["name"] == name {
				return r
			}
		}
		return nil
	}
	p, err := os.FindProcess(row("b")["pid"].(int))
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Kill(); err != nil {
		t.Fatal(err)
	}
	eventually(t, "b read as stopped, with why", func() bool {
		r := row("b")
		return r["state"] == "stopped" && r["stopped_why"] != ""
	})
	eventually(t, "nothing still starting", func() bool {
		return ask(t, st, ctx, "firmware.state", nil)["starting"] == false
	})
	ask(t, st, ctx, "node.start", map[string]any{"node": "b"})
	eventually(t, "b back", func() bool { return row("b")["state"] == "running" && up(st, ctx) == 3 })
}

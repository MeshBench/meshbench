// Building a MeshCore checkout, from a script.
//
// `meshbench dev` has always done this and lived outside the store, so a
// script comparing a stock build against a locally changed one had to shell
// out to a second copy of the binary. Both now call firmware.Build; this is
// the half that answers over the socket.
package firmwarelib

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/MeshBench/meshbench/internal/app/control"
	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/diag/plain"
	"github.com/MeshBench/meshbench/internal/firmware"
)

// buildRoles is what "every role" means when a caller does not say.
//
// Both, from one request, on purpose. A locally built repeater compiled
// against a stale shim once answered console output with 0x06 where the host
// expects 0x07: it connected, misbehaved and exited. Two arms of a comparison
// built at different moments from different trees measure the build process,
// not the firmware - so the easy thing to do is the thing that builds them
// together.
var buildRoles = []string{"simple_repeater", "companion_radio"}

func registerFirmwareBuild(st *state.Store, s *session.Sim) {
	// Returns as soon as the work has started, like every other long job here.
	// A MeshCore build is a minute or two per role and the store's goroutine
	// is where every verb lands - blocking it would freeze the window, the
	// socket and the engine's clock together, which is exactly the failure
	// firmware.start was reported as a crash for.
	st.Handle("firmware.build", func(w *state.World, p any) (any, error) {
		src, _ := session.StringField(p, "source")
		if src == "" {
			src, _ = session.NamedField(p, "from")
		}
		if src == "" {
			return nil, control.WithCode(control.BadParams, fmt.Errorf(
				"firmware.build needs a source: the top of a MeshCore checkout"))
		}
		roles := buildRoles
		if only, ok := session.NamedField(p, "role"); ok && only != "" {
			roles = []string{firmware.CanonicalRole(only)}
		}
		label, _ := session.NamedField(p, "label")

		id := "firmware-build"
		lastBuild.set(map[string]any{"pending": true, "source": src})
		w.Say("building " + strings.Join(roles, " and ") + " from " + src)
		go buildFirmware(st, id, src, label, roles)
		return map[string]any{"building": roles, "source": src, "job": id}, nil
	})
}

// buildFirmware runs the builds and reports through the job machinery.
//
// The toolchain's output is kept: all of it in a log file, and its last lines
// with the result. A failure used to end the job, say one line and leave
// nothing to read, so a build that did not compile looked exactly like one
// that was never started.
func buildFirmware(st *state.Store, id, src, label string, roles []string) {
	ctx := context.Background()
	zig, err := buildTools(ctx, st, id)
	if err != nil {
		buildStopped(ctx, st, id, map[string]any{"role": "", "source": src, "tail": []string{}, "log": "",
			"reason": "the build tools did not download: " + plain.Why(err)})
		return
	}
	// The folder is one MeshBench made for a fetched branch, and its name says
	// which; the whole path is a line of cache folders.
	what := "building " + filepath.Base(src)
	_, _ = st.Do(ctx, "job.progress", state.Job{ID: id, What: what, Total: len(roles)})

	logPath := ""
	var logFile *os.File
	if f, err := os.CreateTemp("", "meshbench-build-*.log"); err == nil {
		logFile, logPath = f, f.Name()
		defer logFile.Close()
	}
	tail := &lineTail{max: buildTailLines}
	var sink io.Writer = tail
	if logFile != nil {
		sink = io.MultiWriter(logFile, tail)
	}

	// Which meshcore-native does the building matters as much as which
	// MeshCore: an old copy fails on new MeshCore code with errors that look
	// like MeshCore's, so the log names it.
	by := zig
	if script := firmware.FindBuildScript(); script != "" {
		by = filepath.Dir(script)
	}
	built := map[string]any{}
	for i, role := range roles {
		_, _ = fmt.Fprintf(sink, "== %s from %s, built by %s\n", role, src, by)
		out, err := firmware.Build(ctx, firmware.BuildOptions{
			Source: src, Role: role, Label: label, Log: sink, Zig: zig,
		})
		if err != nil {
			buildStopped(ctx, st, id, map[string]any{
				"role": role, "source": src, "reason": buildWhy(err, tail.lines()),
				"tail": tail.lines(), "log": logPath})
			return
		}
		built[role] = map[string]any{
			"version": out.Label, "role": out.Role,
			"path": out.Path, "bytes": out.Bytes,
		}
		_, _ = st.Do(ctx, "job.progress", state.Job{ID: id, What: what, Done: i + 1, Total: len(roles)})
	}
	_, _ = st.Do(ctx, "job.done", id)
	_, _ = st.Do(ctx, "firmware.built_record", map[string]any{
		"ok": true, "source": src, "built": built, "tail": tail.lines(), "log": logPath})
	_, _ = st.Do(ctx, "firmware.built", built)
	// The library last, so a caller that waits on the job and then reads it
	// sees what was just built rather than what was there before.
	_, _ = st.Do(ctx, "firmware.library", nil)
}

// buildStopped ends the build's job as failed and records why.
func buildStopped(ctx context.Context, st *state.Store, id string, why map[string]any) {
	_, _ = st.Do(ctx, "job.progress", state.Job{ID: id,
		What: fmt.Sprintf("build failed - %s", why["reason"]), Finished: true, Failed: true})
	_, _ = st.Do(ctx, "firmware.build_failed", why)
}

// buildTailLines is how much of the toolchain's output comes back with a
// failure: enough for the compiler's error and the lines leading to it.
const buildTailLines = 40

// lineTail keeps the last max lines written to it.
type lineTail struct {
	mu      sync.Mutex
	max     int
	partial []byte
	kept    []string
}

func (t *lineTail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.partial = append(t.partial, p...)
	for {
		i := bytes.IndexByte(t.partial, '\n')
		if i < 0 {
			break
		}
		t.kept = append(t.kept, strings.TrimRight(string(t.partial[:i]), "\r"))
		t.partial = t.partial[i+1:]
		if len(t.kept) > t.max {
			t.kept = t.kept[len(t.kept)-t.max:]
		}
	}
	return len(p), nil
}

func (t *lineTail) lines() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := append([]string(nil), t.kept...)
	if len(t.partial) > 0 {
		out = append(out, string(t.partial))
	}
	return out
}

func registerFirmwareBuildResults(st *state.Store, _ *session.Sim) {
	// It is already in the cache - firmware.Build imports it, which is the
	// same call `meshbench dev` makes - so there is nothing to add here.
	st.HandleInternal("firmware.built", func(w *state.World, p any) (any, error) {
		got, ok := p.(map[string]any)
		if !ok {
			return nil, session.WrongCallback("firmware.built")
		}
		var names []string
		for role, v := range got {
			m, _ := v.(map[string]any)
			if version, _ := m["version"].(string); version != "" {
				names = append(names, role+" "+version)
			}
		}
		sort.Strings(names)
		w.Say("built " + strings.Join(names, ", "))
		return map[string]any{"built": names}, nil
	})

	st.HandleInternal("firmware.build_failed", func(w *state.World, p any) (any, error) {
		m, _ := p.(map[string]any)
		reason, _ := m["reason"].(string)
		if reason == "" {
			reason = session.SoleString(p)
		}
		lastBuild.set(m)
		w.Say("build failed: " + reason)
		return nil, nil
	})
	st.HandleInternal("firmware.built_record", func(_ *state.World, p any) (any, error) {
		m, _ := p.(map[string]any)
		lastBuild.set(m)
		return nil, nil
	})

	// The last build's outcome, for a window that missed the line it was said
	// in: what failed, the toolchain's last lines and where the whole log is.
	st.Handle("firmware.build_result", func(_ *state.World, p any) (any, error) {
		got := lastBuild.get()
		if full, _ := session.BoolOf(p, "full"); full {
			got["text"] = logText(got["log"])
		}
		return got, nil
	})
}

// logText is a build log's contents, for Copy full log: the page cannot read
// a file. The last two megabytes where it is longer, which is where the error
// is.
func logText(path any) string {
	p, _ := path.(string)
	if p == "" {
		return ""
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	const most = 2 << 20
	if len(b) > most {
		b = b[len(b)-most:]
	}
	return string(b)
}

// lastBuild is the most recent build's outcome.
var lastBuild buildRecord

type buildRecord struct {
	mu sync.Mutex
	m  map[string]any
}

func (r *buildRecord) set(m map[string]any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	// A pending record has no outcome yet, so it is given none.
	if m != nil && m["pending"] != true {
		if _, ok := m["ok"]; !ok {
			m["ok"] = false
		}
	}
	r.m = m
}

func (r *buildRecord) get() map[string]any {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.m == nil {
		return map[string]any{"built": false, "note": "nothing has been built in this session"}
	}
	out := make(map[string]any, len(r.m)+1)
	for k, v := range r.m {
		out[k] = v
	}
	return out
}

// A script's own checks, kept with the session.
//
// A scripted test of a pull request decides its own pass and fail - did R1
// relay, did the companion see the message - and those verdicts lived only in
// the script's output, apart from the run and the capture they describe.
// test.record keeps each one in the world, where the window shows it, and
// beside the capture file while one is being written.
package session

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/diag/plain"
)

func registerTestResults(st *state.Store, _ *Sim) {
	st.Handle("test.record", func(w *state.World, p any) (any, error) {
		name := primaryString(p, "name")
		if name == "" {
			return nil, BadParams("test.record needs a name: what was checked")
		}
		pass, ok := BoolOf(p, "pass")
		if !ok {
			return nil, BadParams("test.record needs pass: true or false")
		}
		r := state.TestResult{Name: name, Pass: pass, AtMs: w.NowMs,
			Want: anyText(p, "want"), Got: anyText(p, "got"), Note: anyText(p, "note")}
		w.Results = append(append([]state.TestResult(nil), w.Results...), r)
		mark := "passed"
		if !pass {
			mark = "FAILED"
		}
		w.Say(fmt.Sprintf("test %s: %s", mark, name))
		out := resultCounts(w.Results)
		out["recorded"] = name
		if w.CapturePath != "" {
			path := ResultsBeside(w.CapturePath)
			if err := writeResults(path, w.Results); err != nil {
				out["sidecar_error"] = err.Error()
			} else {
				out["sidecar"] = path
			}
		}
		return out, nil
	})
	st.Handle("test.results", func(w *state.World, _ any) (any, error) {
		out := resultCounts(w.Results)
		out["results"] = append([]state.TestResult{}, w.Results...)
		return out, nil
	})
	st.Handle("test.clear", func(w *state.World, _ any) (any, error) {
		n := len(w.Results)
		w.Results = nil
		return map[string]any{"cleared": n}, nil
	})
}

// ResultsBeside is where a capture's results go: the capture's own name with
// .results.json, so the two travel together.
func ResultsBeside(capture string) string {
	return strings.TrimSuffix(capture, ".pcapng") + ".results.json"
}

func writeResults(path string, rs []state.TestResult) error {
	b, err := json.MarshalIndent(map[string]any{"results": rs, "passed": count(rs, true), "failed": count(rs, false)}, "", "  ")
	if err != nil {
		return err
	}
	return plain.NotWritten(path, os.WriteFile(path, append(b, '\n'), 0o644))
}

func resultCounts(rs []state.TestResult) map[string]any {
	return map[string]any{"passed": count(rs, true), "failed": count(rs, false), "total": len(rs)}
}

func count(rs []state.TestResult, pass bool) int {
	n := 0
	for _, r := range rs {
		if r.Pass == pass {
			n++
		}
	}
	return n
}

// anyText reads a parameter a script may hand as a string, a number or a
// list, as text: what was wanted and what came back are rarely strings.
func anyText(p any, name string) string {
	m, _ := p.(map[string]any)
	switch v := m[name].(type) {
	case nil:
		return ""
	case string:
		return v
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprint(v)
		}
		return string(b)
	}
}

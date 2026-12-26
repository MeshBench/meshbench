// The Logs panel's own verbs: where the session log is, and putting a copy
// of it wherever the operator wants one.
package session

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/app/version"
	"github.com/MeshBench/meshbench/internal/diag/plain"
)

func registerLogs(st *state.Store, s *Sim) {
	st.Handle("log.path", func(_ *state.World, _ any) (any, error) {
		if s.logPath == "" {
			return nil, fmt.Errorf("no session log is open")
		}
		return map[string]any{"path": s.logPath}, nil
	})

	// Reads the file rather than FullLog, the panel's own in-memory tail,
	// because the file is what actually has everything - FullLog is bounded,
	// and a run long enough to fill it would export a log that quietly starts
	// partway through.
	st.Handle("logs.export", func(w *state.World, p any) (any, error) {
		to := primaryString(p, "to")
		if to == "" {
			return nil, fmt.Errorf("logs.export needs a destination path")
		}
		if s.logPath == "" {
			return nil, fmt.Errorf("no session log is open")
		}
		if err := exportLog(s.logPath, to); err != nil {
			return nil, plain.Error(err)
		}
		w.Say("log exported to " + to)
		return map[string]any{"path": to}, nil
	})
}

// exportLog writes the log for somebody else to read: what build and computer
// it came from first, since a report without them starts with a question, and
// the person's own home folder shortened, since their name is in it and the
// reader has no use for that.
func exportLog(from, to string) error {
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	text := string(b)
	if home, err := os.UserHomeDir(); err == nil && len(home) > 1 {
		text = strings.ReplaceAll(text, home, "~")
	}
	head := fmt.Sprintf("MeshBench %s on %s/%s, exported %s\n\n",
		version.String(), runtime.GOOS, runtime.GOARCH, time.Now().Format(time.RFC3339))
	//nolint:gosec // G703: where the person asked for it to be saved
	return plain.NotWritten(to, os.WriteFile(to, []byte(head+text), 0o644))
}

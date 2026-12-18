package session

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// OpenLog opens a fresh log file for this run and wires it into the store,
// so every status line - not just the last few a window shows - survives
// past the point somebody was watching for it. The caller closes it when the
// session ends.
//
// One file per session rather than one appended-to file forever: a run that
// went quiet three sessions ago is not what "what just happened" means.
func OpenLog(st *state.Store, s *Sim) (string, io.Closer, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", nil, err
	}
	dir = filepath.Join(dir, "meshbench", "logs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", nil, fmt.Errorf("session log directory: %w", err)
	}
	path := filepath.Join(dir, time.Now().Format("2006-01-02T15-04-05.000")+".log")
	f, err := os.Create(path)
	if err != nil {
		return "", nil, fmt.Errorf("session log file: %w", err)
	}
	st.SetLogWriter(f)
	s.SetLogPath(path)
	return path, f, nil
}

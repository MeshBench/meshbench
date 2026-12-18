package capture

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/session"
)

// What the engine records to is on the snapshot, so a window reads it there
// rather than reaching into an engine a rebuild may be replacing.
func TestTheCaptureFileIsOnTheSnapshot(t *testing.T) {
	st, _ := session.Boot(session.Options{NoPrefs: true, Headless: true})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go st.Run(ctx)
	if _, err := st.Do(ctx, "project.new", map[string]any{}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "c.pcapng")
	if _, err := st.Do(ctx, "capture.file", map[string]any{"path": path}); err != nil {
		t.Fatal(err)
	}
	if got := st.Snapshot().CapturePath; got != path {
		t.Fatalf("recording: snapshot says %q, want %q", got, path)
	}
	if _, err := st.Do(ctx, "capture.stop", map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if got := st.Snapshot().CapturePath; got != "" {
		t.Errorf("stopped: snapshot still says %q", got)
	}
}

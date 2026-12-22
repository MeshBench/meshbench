package session

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// A day fetched from CoreScope lands on disk in the shape replay.frames reads,
// says how many frames it holds, and a finished day is not fetched twice.
func TestADayIsFetchedFromCoreScopeOnceAndKept(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("LOCALAPPDATA", cache)
	fetches := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/observers":
			_, _ = w.Write([]byte(`{"observers":[{"id":"AB12","name":"Aberdour OH","packet_count":9}]}`))
		case "/api/packets":
			fetches++
			_, _ = w.Write([]byte(`{"packets":[{"raw_hex":"0981AABBCC010203","observations":[
				{"observer_id":"AB12","timestamp":"2026-12-16T10:00:04Z","path_json":"[\"1360F7\"]"},
				{"observer_id":"AB12","timestamp":"2026-12-16T10:00:09Z","path_json":"[]"}]}]}`))
		}
	}))
	defer srv.Close()
	st := state.New(10)
	Register(st, &Sim{gpuAsked: true})
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go st.Run(ctx)
	for !st.Running() {
		runtime.Gosched()
	}
	src := func() state.ReplaySource { return st.Snapshot().ReplaySource }
	settle := func() {
		t.Helper()
		for end := time.Now().Add(30 * time.Second); src().Busy != ""; time.Sleep(10 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatalf("still fetching the %s", src().Busy)
			}
		}
	}
	if _, err := st.Do(ctx, "replay.fetch", map[string]any{"observer": "Aberdour OH", "day": "2026-12-16"}); err == nil {
		t.Error("a day was fetched before any observers were listed")
	}
	if _, err := st.Do(ctx, "replay.observers", srv.URL+"/"); err != nil {
		t.Fatal(err)
	}
	settle()
	if o := src().Observers; len(o) != 1 || o[0].Name != "Aberdour OH" {
		t.Fatalf("observers %+v (%s)", o, src().Failed)
	}
	for _, bad := range []map[string]any{{"observer": "Nobody", "day": "2026-12-16"}, {"observer": "Aberdour OH", "day": "16/12/2026"}, {"observer": "ab12", "day": "2999-01-01"}} {
		if _, err := st.Do(ctx, "replay.fetch", bad); err == nil {
			t.Errorf("%v was fetched", bad)
		}
	}
	if _, err := st.Do(ctx, "replay.fetch", map[string]any{"observer": "ab12", "day": "2026-12-16"}); err != nil {
		t.Fatal(err)
	}
	settle()
	got := src()
	if got.Failed != "" || got.Frames != 2 || got.Path == "" {
		t.Fatalf("fetched %+v", got)
	}
	b, err := os.ReadFile(got.Path)
	if err != nil || !strings.HasPrefix(string(b), "timestamp,raw_packet\n1797415204.000,09811360f7") {
		t.Fatalf("the file holds %q (%v)", b, err)
	}
	frames, day, err := readFrames(got.Path, time.Time{}, 0, 24*time.Hour)
	if err != nil || len(frames) != 2 || day.Day() != 16 || frames[1].atMs-frames[0].atMs != 5000 {
		t.Fatalf("replay.frames would read %d frames on %v (%v)", len(frames), day, err)
	}
	ans, err := st.Do(ctx, "replay.fetch", map[string]any{"observer": "Aberdour OH", "day": "2026-12-16"})
	if err != nil || fetches != 1 || ans.(map[string]any)["kept"] != true {
		t.Errorf("a finished day was fetched again: %v %v, %d fetches", ans, err, fetches)
	}
}

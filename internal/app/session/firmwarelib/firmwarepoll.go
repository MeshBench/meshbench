package firmwarelib

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
)

// pollEvery is how often a watched build's file is looked at: a stat, which
// costs nothing, with the file read only once it has changed and settled.
const pollEvery = 2 * time.Second

// seen is a watched file as the last look found it.
type seen struct {
	size    int64
	mod     time.Time
	settled bool
}

// poll looks at every watched build's file until the store stops, and takes a
// build again once its file has changed and stayed the same for one look. The
// settling look is there because a build tool writes its output over a
// moment, and a build taken half written would not boot.
func poll(st *state.Store) {
	last := map[string]seen{}
	for {
		time.Sleep(pollEvery)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		v, err := st.Do(ctx, "firmware.watching", nil)
		cancel()
		if errors.Is(err, state.ErrStopped) {
			return
		}
		if err != nil {
			continue
		}
		builds, _ := v.(map[string]any)["builds"].([]map[string]any)
		for _, b := range builds {
			look(st, b, last)
		}
	}
}

// filesNow is a build's files as they are now, taken together: a change to
// either moves the newest of their times. False while one is not there.
func filesNow(files ...string) (seen, bool) {
	var now seen
	for _, f := range files {
		if f == "" {
			continue
		}
		fi, err := os.Stat(f)
		if err != nil {
			return seen{}, false
		}
		now.size += fi.Size()
		if fi.ModTime().After(now.mod) {
			now.mod = fi.ModTime()
		}
	}
	return now, true
}

func look(st *state.Store, b map[string]any, last map[string]seen) {
	var set firmware.BuildSettings
	set.Source, _ = b["source"].(string)
	set.BootloaderSource, _ = b["bootloader_source"].(string)
	src := takenFrom(set.Source, set)
	now, ok := filesNow(set.Source, set.BootloaderSource)
	if !ok {
		return
	}
	was, known := last[src]
	last[src] = now
	switch {
	case known && (now.size != was.size || !now.mod.Equal(was.mod)):
		return // still being written, or just written: look again
	case known && was.settled:
		now.settled = true
		last[src] = now
		return
	}
	now.settled = true
	last[src] = now
	sum, err := set.Sum()
	if want, _ := b["source_sum"].(string); err != nil || sum == want {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	// Nobody pressed anything, so a build that could not be taken is said here
	// or not at all, and the bench carries on with the old one.
	if _, err := st.Do(ctx, "firmware.reload", map[string]any{"version": b["version"], "role": b["role"], "board": b["board"]}); err != nil {
		_, _ = st.Do(ctx, "warnings.raise", map[string]any{"text": fmt.Sprintf("%v changed on disk and was not taken again, so its nodes are still on the old one: %v", b["version"], err)})
	}
}

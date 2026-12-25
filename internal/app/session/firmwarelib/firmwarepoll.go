package firmwarelib

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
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

func look(st *state.Store, b map[string]any, last map[string]seen) {
	src, _ := b["source"].(string)
	fi, err := os.Stat(src)
	if err != nil {
		return
	}
	now := seen{size: fi.Size(), mod: fi.ModTime()}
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
	sum, err := fileSum(src)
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

// Flying a recorded day of traffic again, frame by frame.
//
// A repeater's power over a day is mostly what it hears and what it decides
// to forward, so comparing two firmwares needs the day's real packets - their
// region scopes, paths and types as they flew - and not a curve of how busy
// it was. A feeder node with no firmware of its own transmits each recorded
// frame, bytes unaltered, at the moment it was heard, counted from midnight
// UTC of its day. Over the channel rather than handed to the radio, so a
// receiver that dozes between preambles misses what it would have missed.
package session

import (
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/mesh/packet"
)

// recordedFrame is one frame at its moment on the run's clock.
type recordedFrame struct {
	atMs  uint32
	bytes []byte
}

// frameReplay is the day being flown, and how far it has got.
type frameReplay struct {
	node   string
	day    time.Time
	frames []recordedFrame
	next   int
	lastMs uint32
	// from and to are the window of the day flown, as times of day: from is
	// the run's zero, and nothing at or after to is flown.
	from, to time.Duration
	// hours and kinds are the loaded frames by UTC hour of the day and by
	// payload type, worked out once, for an instrument to draw the day with.
	hours []int
	kinds map[string]int
}

// shape counts the loaded frames by hour of their day and by payload type.
func (rp *frameReplay) shape() {
	rp.hours, rp.kinds = make([]int, 24), map[string]int{}
	for _, f := range rp.frames {
		h := (rp.from + time.Duration(f.atMs)*time.Millisecond) / time.Hour
		if h >= 0 && h < 24 {
			rp.hours[h]++
		}
		rp.kinds[packet.PayloadTypeName(packet.Dissect(f.bytes).PayloadType)]++
	}
}

// parseClock reads a time of day, "22:00" or "22:00:30"; "24:00" is the
// day's end.
func parseClock(v string) (time.Duration, error) {
	parts := strings.Split(strings.TrimSpace(v), ":")
	bad := fmt.Errorf("%q is not a time of day like 22:00", v)
	if len(parts) < 2 || len(parts) > 3 {
		return 0, bad
	}
	var n [3]int
	for i, p := range parts {
		x, err := strconv.Atoi(p)
		if err != nil || x < 0 || (i > 0 && x > 59) {
			return 0, bad
		}
		n[i] = x
	}
	if n[0]*3600+n[1]*60+n[2] > 24*3600 {
		return 0, bad
	}
	return time.Duration(n[0])*time.Hour + time.Duration(n[1])*time.Minute + time.Duration(n[2])*time.Second, nil
}

// clock writes a time of day as parseClock reads it.
func clock(d time.Duration) string {
	return fmt.Sprintf("%02d:%02d", int(d.Hours()), int(d.Minutes())%60)
}

// readFrames reads a capture with a header naming timestamp (Unix seconds)
// and raw_packet (hex), the shape openHop's repeater.db exports. The day is
// the UTC day of the first frame unless one is given; frames outside it are
// left out, since the run's clock starts at that midnight. So are frames
// outside the window from-to, and the rest are counted from from.
func readFrames(path string, day time.Time, from, to time.Duration) ([]recordedFrame, time.Time, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, day, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	head, err := r.Read()
	if err != nil {
		return nil, day, fmt.Errorf("%s: no header: %w", path, err)
	}
	col := map[string]int{}
	for i, h := range head {
		col[strings.TrimSpace(h)] = i
	}
	ti, ok1 := col["timestamp"]
	ri, ok2 := col["raw_packet"]
	if !ok1 || !ok2 {
		return nil, day, fmt.Errorf("%s: the header needs timestamp and raw_packet columns", path)
	}
	var out []recordedFrame
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, day, err
		}
		ts, err1 := strconv.ParseFloat(rec[ti], 64)
		b, err2 := hex.DecodeString(strings.TrimSpace(rec[ri]))
		if err1 != nil || err2 != nil || len(b) == 0 {
			continue
		}
		at := time.Unix(0, int64(ts*1e9)).UTC()
		if day.IsZero() {
			day = time.Date(at.Year(), at.Month(), at.Day(), 0, 0, 0, 0, time.UTC)
		}
		since := at.Sub(day)
		if since < from || since >= to || since >= 24*time.Hour {
			continue
		}
		out = append(out, recordedFrame{atMs: uint32((since - from).Milliseconds()), bytes: b})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].atMs < out[j].atMs })
	return out, day, nil
}

// fireDueFrames puts every frame whose moment has come on the air from the
// feeder. A clock that went back - a run started again - starts the day from
// that moment rather than from where it had got.
func (s *Sim) fireDueFrames(w *state.World) {
	rp := &s.replay
	if len(rp.frames) == 0 || s.eng == nil {
		return
	}
	now := s.eng.NowMs()
	if now < rp.lastMs {
		rp.next = sort.Search(len(rp.frames), func(i int) bool { return rp.frames[i].atMs >= now })
	}
	rp.lastMs = now
	at := -1
	for i := range w.Nodes {
		if w.Nodes[i].Name == rp.node {
			at = i
		}
	}
	if at < 0 {
		return
	}
	for rp.next < len(rp.frames) && rp.frames[rp.next].atMs <= now {
		s.eng.InjectFrame(at, rp.frames[rp.next].bytes)
		rp.next++
	}
}

func (s *Sim) replayStatus() map[string]any {
	rp := &s.replay
	out := map[string]any{"node": rp.node, "total": len(rp.frames), "sent": rp.next}
	if rp.hours == nil && len(rp.frames) > 0 {
		rp.shape()
	}
	if rp.hours != nil {
		out["hours"], out["kinds"] = rp.hours, rp.kinds
	}
	if !rp.day.IsZero() {
		out["day"] = rp.day.Format("2006-01-02")
		out["start"], out["end"] = clock(rp.from), clock(rp.to)
	}
	if rp.next < len(rp.frames) {
		out["next_at_ms"] = rp.frames[rp.next].atMs
	}
	return out
}

func registerReplayVerbs(st *state.Store, s *Sim) {
	registerReplayFetchVerbs(st)
	st.Handle("replay.frames", func(w *state.World, p any) (any, error) {
		node, _ := stringField(p, "node")
		path, _ := namedField(p, "file")
		if path == "" {
			return nil, badParams("replay.frames: file is the capture to fly, a CSV with timestamp and raw_packet")
		}
		found := false
		for i := range w.Nodes {
			found = found || w.Nodes[i].Name == node
		}
		if !found {
			return nil, UnknownNames("replay.frames", w.Nodes, []string{node})
		}
		var day time.Time
		if d, _ := namedField(p, "day"); d != "" {
			t, err := time.Parse("2006-01-02", d)
			if err != nil {
				return nil, badParams("replay.frames: day is YYYY-MM-DD, not %q", d)
			}
			day = t
		}
		from, to := time.Duration(0), 24*time.Hour
		for name, at := range map[string]*time.Duration{"start": &from, "end": &to} {
			if v, _ := namedField(p, name); v != "" {
				d, err := parseClock(v)
				if err != nil {
					return nil, badParams("replay.frames: %s: %v", name, err)
				}
				*at = d
			}
		}
		if to <= from {
			return nil, badParams("replay.frames: end (%s) must be after start (%s)", clock(to), clock(from))
		}
		frames, day, err := readFrames(path, day, from, to)
		if err != nil {
			return nil, err
		}
		if len(frames) == 0 {
			return nil, fmt.Errorf("replay.frames: %s has no frames on %s between %s and %s", path, day.Format("2006-01-02"), clock(from), clock(to))
		}
		var now uint32
		if s.eng != nil {
			now = s.eng.NowMs()
		}
		s.replay = frameReplay{node: node, day: day, frames: frames, lastMs: now, from: from, to: to,
			next: sort.Search(len(frames), func(i int) bool { return frames[i].atMs >= now })}
		w.Say(fmt.Sprintf("%s will fly %d recorded frames from %s, %s to %s", node, len(frames), day.Format("2 January 2006"), clock(from), clock(to)))
		return s.replayStatus(), nil
	})
	st.Handle("replay.status", func(_ *state.World, _ any) (any, error) {
		return s.replayStatus(), nil
	})
	st.Handle("replay.stop", func(w *state.World, _ any) (any, error) {
		s.replay = frameReplay{}
		w.Say("recorded frames stopped")
		return s.replayStatus(), nil
	})
}

package session

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/mesh/packet"
)

// A capture is read as the day it was heard: frames in order from that
// midnight, the next day's and unreadable rows left out.
func TestACaptureIsReadAsItsDay(t *testing.T) {
	p := filepath.Join(t.TempDir(), "c.csv")
	body := "timestamp,rssi,raw_packet\n" +
		"1797206404.5,-110,0aff\n" + // 00:00:04.5 on 14 Dec 2026
		"1797206402.0,-117,0102\n" + // 00:00:02
		"1797206403.0,-117,zz\n" + // not hex
		"1797292801.0,-117,0303\n" // the next day
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	frames, day, err := readFrames(p, time.Time{}, 0, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if day.Format("2006-01-02") != "2026-12-14" {
		t.Fatalf("day %s", day)
	}
	if len(frames) != 2 || frames[0].atMs != 2000 || frames[1].atMs != 4500 || frames[1].bytes[1] != 0xff {
		t.Fatalf("frames %+v", frames)
	}
}

// A window of the day is flown from its start: frames before from or at or
// after to are left out, and from is the run's zero.
func TestAWindowOfTheDayStartsTheRun(t *testing.T) {
	p := filepath.Join(t.TempDir(), "c.csv")
	body := "timestamp,raw_packet\n" +
		"1797285599.0,01\n" + // 21:59:59
		"1797285605.0,02\n" + // 22:00:05
		"1797289200.0,03\n" // 23:00:00, the window's end
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	from, err1 := parseClock("22:00")
	to, err2 := parseClock("23:00:00")
	if err1 != nil || err2 != nil {
		t.Fatal(err1, err2)
	}
	frames, _, err := readFrames(p, time.Time{}, from, to)
	if err != nil {
		t.Fatal(err)
	}
	if len(frames) != 1 || frames[0].atMs != 5000 || frames[0].bytes[0] != 2 {
		t.Fatalf("frames %+v", frames)
	}
	if _, err := parseClock("25:00"); err == nil {
		t.Fatal("25:00 read as a time of day")
	}
}

// The day is described by its frames: how many each UTC hour, and of which
// kind, counted from the window's start.
func TestTheLoadedDayIsCountedByHourAndKind(t *testing.T) {
	advert := byte(0x04 << 2)
	rp := frameReplay{from: 22 * time.Hour, frames: []recordedFrame{
		{atMs: 5000, bytes: []byte{advert, 0}},
		{atMs: 3_600_000, bytes: []byte{advert, 0}},
		{atMs: 3_600_500, bytes: []byte{0x01 << 2, 0}},
	}}
	rp.shape()
	if rp.hours[22] != 1 || rp.hours[23] != 2 {
		t.Fatalf("hours %v", rp.hours)
	}
	if rp.kinds[packet.PayloadTypeName(0x04)] != 2 || len(rp.kinds) != 2 {
		t.Fatalf("kinds %v", rp.kinds)
	}
}

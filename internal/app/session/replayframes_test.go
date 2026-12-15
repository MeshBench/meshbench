package session

import (
	"os"
	"path/filepath"
	"testing"
	"time"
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
	frames, day, err := readFrames(p, time.Time{})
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

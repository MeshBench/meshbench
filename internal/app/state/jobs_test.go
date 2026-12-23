package state

import "testing"

// A download that is tried again has one row, and it is the new one: progress
// finds the first row of a name, so a stale one ahead of it took the updates
// and the new one never finished.
func TestAJobStartedAgainHasOneRow(t *testing.T) {
	w := &World{Jobs: []Job{
		{ID: "a", What: "failed", Finished: true, Failed: true},
		{ID: "b", What: "something else"},
	}}
	w.StartJob(Job{ID: "a", What: "again"})
	if len(w.Jobs) != 2 {
		t.Fatalf("%d rows, want 2: %+v", len(w.Jobs), w.Jobs)
	}
	if !w.JobRunning("a") || !w.JobRunning("b") {
		t.Errorf("both are running: %+v", w.Jobs)
	}
	if w.JobRunning("c") {
		t.Error("a job nobody started is not running")
	}
}

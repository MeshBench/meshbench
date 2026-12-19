package session

import (
	"reflect"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
)

// A script restarting nodes between tests needs to know what a restart will
// lose, as the window does.
func TestStatRowsCarryUnsavedLostAndTheRunningBuild(t *testing.T) {
	rows := statRows([]state.NodeStat{
		{Name: "R1", Unsaved: []string{"region put east *"}},
		{Name: "R2", Lost: []string{"region allowf east"}, RunningFirmware: "repeater-v1.19.0"},
		{Name: "R3"},
	})
	if !reflect.DeepEqual(rows[0]["unsaved"], []string{"region put east *"}) || rows[0]["lost"] != nil {
		t.Fatalf("R1: %v", rows[0])
	}
	if rows[1]["lost"] == nil || rows[1]["running_firmware"] != "repeater-v1.19.0" {
		t.Fatalf("R2: %v", rows[1])
	}
	for _, k := range []string{"unsaved", "lost", "running_firmware"} {
		if _, ok := rows[2][k]; ok {
			t.Fatalf("R3 has %s with nothing to say", k)
		}
	}
}

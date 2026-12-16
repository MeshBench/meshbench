package session

import "testing"

// A checkpoint kept before any calibration goes back to the default excess
// loss, whatever the session had been calibrated to since.
func TestRestoringAnUncalibratedCheckpointGoesBackToTheDefault(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", d)
	t.Setenv("APPDATA", d)
	st, ctx := bulkSession(t, "a", "b")
	if _, err := st.Do(ctx, "session.checkpoint", map[string]any{"name": "before"}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Do(ctx, "rf.excess_loss", map[string]any{"db": 12.0}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Do(ctx, "session.restore", map[string]any{"name": "before"}); err != nil {
		t.Fatal(err)
	}
	got, _ := st.Do(ctx, "rf.excess_loss", map[string]any{})
	db := got.(map[string]any)["db"].(float64)
	snap := st.Snapshot()
	if db != DefaultExcessLossDB || snap.ExcessLossDB != DefaultExcessLossDB || snap.Calibrated {
		t.Errorf("model %.1f dB, world %.1f dB calibrated=%v; want the %.1f dB default, uncalibrated",
			db, snap.ExcessLossDB, snap.Calibrated, float64(DefaultExcessLossDB))
	}
}

package session

import "testing"

// A network opened and not yet run is modelled with the default excess loss,
// and every panel reads the same figure: Validate and Live feed read the
// world's copy, which said 0 dB until the first tick while rf.excess_loss
// said 25.1.
func TestAnOpenedNetworkSaysTheExcessLossItRunsWith(t *testing.T) {
	st, ctx := bulkSession(t, "a", "b")
	got, err := st.Do(ctx, "rf.excess_loss", map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	db := got.(map[string]any)["db"].(float64)
	if w := st.Snapshot().ExcessLossDB; w != db || db != DefaultExcessLossDB {
		t.Errorf("world says %.1f dB, the verb %.1f, the default is %.1f", w, db, float64(DefaultExcessLossDB))
	}
}

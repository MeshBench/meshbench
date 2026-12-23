package experiment

import (
	"math"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
)

func TestADifferenceIsJudgedSeedBySeed(t *testing.T) {
	nan := math.NaN()
	for _, c := range []struct {
		values []float64
		want   string
	}{
		{[]float64{10, 10, 10, 12, 13, 12}, "new has more delivered on 3 of 3 seeds, by 2.33 on average: likely real."},
		{[]float64{10, 14, 10, 12, 11, 9}, "old has more delivered on 2 of 3 seeds, by 0.67 on average: could be the seed."},
		{[]float64{10, 12, nan, 12, 11, 9}, "new has more delivered on 1 of 2 seeds, by 0.50 on average: could be the seed."},
		{[]float64{5, 5, 5, 7, 7, 7}, "new has more delivered, by 2.00, and changing the seed changes nothing: this is one comparison, not 3."},
		{[]float64{5, 5, 5, 5, 5, 5}, "old and new have the same delivered on every seed."},
		{[]float64{nan, nan, nan, 1, 2, 3}, ""},
	} {
		m := &state.Matrix{Metric: "delivered", Arms: []string{"old", "new"}, Seeds: []uint64{1, 2, 3}, Values: c.values}
		if got := bySeed(m); got != c.want {
			t.Errorf("%v:\n got %q\nwant %q", c.values, got, c.want)
		}
	}
	m := &state.Matrix{Arms: []string{"a", "b"}, Seeds: []uint64{1, 2}, Values: []float64{4, 8, nan, nan}}
	if r := m.Rows(); r[0].Mean != 6 || r[0].Low != 4 || r[0].High != 8 || r[1].Runs != 0 {
		t.Errorf("rows %+v", r)
	}
}

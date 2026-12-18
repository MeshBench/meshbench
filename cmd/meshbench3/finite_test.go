package main

import (
	"encoding/json"
	"math"
	"testing"
)

// A view with an infinity anywhere still encodes, so the window loads.
func TestAViewWithAnInfinityStillEncodes(t *testing.T) {
	v := View{Speed: math.Inf(-1), Budgets: []map[string]any{{"margin": math.Inf(-1), "terms": []any{math.NaN(), 1.0}}}}
	finite(&v)
	if _, err := json.Marshal(v); err != nil {
		t.Fatalf("still fails to encode: %v", err)
	}
	if v.Budgets[0]["terms"].([]any)[1] != 1.0 {
		t.Error("a finite number was changed")
	}
}

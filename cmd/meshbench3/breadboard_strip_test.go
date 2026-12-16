package main

import "testing"

func TestStripValueReachesTypedAnswers(t *testing.T) {
	type reading struct {
		ID    string  `json:"id"`
		Value float64 `json:"value"`
	}
	got := stripValue(map[string]any{"node": "Board-Relay", "channels": []reading{{ID: "Board-Relay|sent", Value: 3}}})
	ch := got.(map[string]any)["channels"].([]any)[0].(map[string]any)
	if got.(map[string]any)["node"] != "Relay" || ch["id"] != "Relay|sent" || ch["value"] != 3.0 {
		t.Fatalf("stripValue = %v", got)
	}
}

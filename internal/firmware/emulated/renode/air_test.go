package renode

import (
	"strings"
	"testing"
)

func TestAirNamesThePortAndTheRadio(t *testing.T) {
	got := Air(47123)
	for _, want := range []string{"Wireless.MeshBenchBleAir @ sysbus", "port: 47123", "radio: radio"} {
		if !strings.Contains(got, want) {
			t.Errorf("Air(47123) is missing %q:\n%s", want, got)
		}
	}
}

func TestAirWithoutAPortAddsNothing(t *testing.T) {
	if got := Air(0); got != "" {
		t.Errorf("Air(0) = %q, want nothing", got)
	}
}

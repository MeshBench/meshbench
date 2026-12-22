package renode

import (
	"strings"
	"testing"
)

// Both SPI controllers keep the interrupt line the part gives them: SPIM2 is 35
// and SPIM3 is 47. Without it a firmware that sleeps through a transfer never
// wakes, and its radio hears one command.
func TestEverySPIControllerHasItsInterrupt(t *testing.T) {
	if got := EasyDMASPI(0x4002F000); !strings.Contains(got, "-> nvic@35") {
		t.Errorf("SPIM2 has no interrupt:\n%s", got)
	}
	if got := RadioSPI(0x4002F000); !strings.Contains(got, "-> nvic@47") {
		t.Errorf("SPIM3 has no interrupt:\n%s", got)
	}
}

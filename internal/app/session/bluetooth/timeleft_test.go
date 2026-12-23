package bluetooth

import (
	"testing"
	"time"
)

// A Bluetooth update is about ten minutes and said only how much had gone.
func TestAnUpdateSaysHowLongIsLeft(t *testing.T) {
	if _, ok := timeLeft(500, 100_000, time.Minute); ok {
		t.Error("judged a pace from half a kilobyte")
	}
	if _, ok := timeLeft(8000, 0, time.Minute); ok {
		t.Error("nothing is left, and it named a time")
	}
	got, ok := timeLeft(100_000, 300_000, 2*time.Minute)
	if !ok || got != 6*time.Minute {
		t.Errorf("a quarter in two minutes leaves six; got %v, %v", got, ok)
	}
}

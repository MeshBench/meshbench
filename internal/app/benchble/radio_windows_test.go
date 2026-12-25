package benchble

import (
	"errors"
	"testing"

	"github.com/go-ole/go-ole"
	"tinygo.org/x/bluetooth"
)

// Starting Windows' runtime twice is not Bluetooth being off.
func TestStartingBluetoothTwiceIsNotAFailure(t *testing.T) {
	for range 3 {
		if err := bluetooth.DefaultAdapter.Enable(); err != nil && !alreadyStarted(err) {
			t.Fatalf("starting it again failed: %v", err)
		}
	}
	if alreadyStarted(ole.NewError(0x80004005)) || alreadyStarted(errors.New("off")) {
		t.Error("a real failure was passed over")
	}
}

// The library drops what a phone writes to a characteristic with no handle.
func TestWhatAPhoneWritesHasSomewhereToGo(t *testing.T) {
	heard := 0
	for _, c := range uartService().Characteristics {
		if c.WriteEvent == nil {
			continue
		}
		heard++
		if c.Handle == nil {
			t.Errorf("writes to %s would be dropped", c.UUID)
		}
	}
	if heard != 1 {
		t.Errorf("%d characteristics take a phone's writes, want 1", heard)
	}
}

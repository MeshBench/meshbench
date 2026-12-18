package benchble

// Windows: WinRT's GATT service provider, through tinygo's bluetooth package.
// Offering the service is what advertises it, and Windows advertises it under
// the computer's own Bluetooth name: an app cannot choose another. Nor can it
// take the offer back, so the service stays registered until MeshBench quits;
// between nodes a phone that connects finds nobody writing to it, and the
// next node served is carried over the same service.

import (
	"fmt"
	"os"
	"sync"

	"tinygo.org/x/bluetooth"
)

var winrt struct {
	sync.Mutex
	offered bool
	tx      bluetooth.Characteristic
}

func airOpen(string) error {
	winrt.Lock()
	defer winrt.Unlock()
	if winrt.offered {
		return nil
	}
	a := bluetooth.DefaultAdapter
	if err := a.Enable(); err != nil {
		return fmt.Errorf("this computer's Bluetooth is off or missing: %w", err)
	}
	err := a.AddService(&bluetooth.Service{
		UUID: mustUUID(serviceUUID),
		Characteristics: []bluetooth.CharacteristicConfig{
			{
				UUID:  mustUUID(rxUUID),
				Flags: bluetooth.CharacteristicWritePermission | bluetooth.CharacteristicWriteWithoutResponsePermission,
				WriteEvent: func(_ bluetooth.Connection, _ int, v []byte) {
					// The library says nothing of subscriptions; a phone
					// app's first act is a write, so that stands in.
					subscribed.Store(true)
					deliver(append([]byte(nil), v...))
				},
			},
			{
				Handle: &winrt.tx,
				UUID:   mustUUID(txUUID),
				Flags:  bluetooth.CharacteristicNotifyPermission,
			},
		},
	})
	if err != nil {
		return fmt.Errorf("this computer's Bluetooth would not take the companion service: %w", err)
	}
	winrt.offered = true
	return nil
}

func airNotify(frame []byte) error {
	winrt.Lock()
	defer winrt.Unlock()
	_, err := winrt.tx.Write(frame)
	return err
}

// advertisedAs is the computer's own name, which is what Windows advertises.
func advertisedAs(string) string {
	if h, err := os.Hostname(); err == nil {
		return h
	}
	return "this computer"
}

// airClose has nothing to undo: see the note at the top.
func airClose() error { return nil }

// mustUUID parses one of the constants above, which cannot fail.
func mustUUID(s string) bluetooth.UUID {
	u, err := bluetooth.ParseUUID(s)
	if err != nil {
		panic(err)
	}
	return u
}

package benchble

import (
	"errors"
	"fmt"
	"syscall"
	"time"

	"github.com/go-ole/go-ole"
	winbt "github.com/saltosystems/winrt-go/windows/devices/bluetooth"
	"github.com/saltosystems/winrt-go/windows/devices/bluetooth/genericattributeprofile"
	"github.com/saltosystems/winrt-go/windows/foundation"
)

// probeUUID names the service radioReady asks Windows for. It is never
// advertised, so no phone sees it.
const probeUUID = "{B8B2D6F4-0C3B-4E0E-9C52-3E1F5D1A7C60}"

// radioReady asks Windows whether its Bluetooth would carry a service. With
// Bluetooth off Windows answers a request for one with no service and a
// reason, and the library uses the service without looking at either.
func radioReady() error {
	op, err := genericattributeprofile.GattServiceProviderCreateAsync(syscall.GUID(*ole.NewGUID(probeUUID)))
	if err != nil {
		return fmt.Errorf("this computer's Bluetooth did not answer: %w", err)
	}
	defer op.Release()
	if err := settle(op, 5*time.Second); err != nil {
		return err
	}
	raw, err := op.GetResults()
	if err != nil {
		return fmt.Errorf("this computer's Bluetooth did not answer: %w", err)
	}
	if raw == nil {
		return radioRefused(int32(winbt.BluetoothErrorOtherError))
	}
	res := (*genericattributeprofile.GattServiceProviderResult)(raw)
	defer res.Release()
	why, err := res.GetError()
	if err != nil {
		return fmt.Errorf("this computer's Bluetooth did not answer: %w", err)
	}
	if err := radioRefused(int32(why)); err != nil {
		return err
	}
	p, err := res.GetServiceProvider()
	if err != nil {
		return fmt.Errorf("this computer's Bluetooth did not answer: %w", err)
	}
	if p == nil {
		return radioRefused(int32(winbt.BluetoothErrorRadioNotAvailable))
	}
	p.Release()
	return nil
}

// alreadyStarted is Windows saying its runtime was started before, on this
// thread or for the whole program: the second node served meets it, and the
// library passes it on as a failure.
func alreadyStarted(err error) bool {
	const sFalse, changedMode = 1, 0x80010106
	var e *ole.OleError
	return errors.As(err, &e) && (e.Code() == sFalse || e.Code() == changedMode)
}

// settle waits for a Windows operation to end.
func settle(op *foundation.IAsyncOperation, limit time.Duration) error {
	var info *foundation.IAsyncInfo
	if err := op.PutQueryInterface(ole.NewGUID(foundation.GUIDIAsyncInfo), &info); err != nil {
		return fmt.Errorf("this computer's Bluetooth did not answer: %w", err)
	}
	defer info.Release()
	for end := time.Now().Add(limit); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		st, err := info.GetStatus()
		if err != nil {
			return fmt.Errorf("this computer's Bluetooth did not answer: %w", err)
		}
		switch st {
		case foundation.AsyncStatusCompleted:
			return nil
		case foundation.AsyncStatusError, foundation.AsyncStatusCanceled:
			return radioRefused(int32(winbt.BluetoothErrorOtherError))
		}
	}
	return errors.New("this computer's Bluetooth did not answer in time: turn it off and on in Windows' settings and try again, or connect over Wi-Fi instead")
}

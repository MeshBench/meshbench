package benchble

import "errors"

// The reasons Windows gives for not carrying a service, as WinRT's
// BluetoothError numbers them.
const (
	winSuccess          = 0
	winRadioNotThere    = 1
	winInUse            = 2
	winDisabledByPolicy = 5
	winNotSupported     = 6
	winDisabledByUser   = 7
	winConsentRequired  = 8
)

// radioRefused is one of those reasons as what to do about it, and nil for
// none.
func radioRefused(why int32) error {
	const wifi = ", or connect over Wi-Fi instead"
	switch why {
	case winSuccess:
		return nil
	case winRadioNotThere, winDisabledByUser:
		return errors.New("this computer's Bluetooth is off or missing: turn it on in Windows' settings, under Bluetooth & devices, and try again" + wifi)
	case winInUse:
		return errors.New("another program is using this computer's Bluetooth for the same service: close it and try again" + wifi)
	case winDisabledByPolicy:
		return errors.New("whoever manages this computer has turned its Bluetooth off for programs: ask them" + wifi)
	case winNotSupported:
		return errors.New("this computer's Bluetooth can connect to devices but cannot be found by a phone: a USB Bluetooth adapter may" + wifi)
	case winConsentRequired:
		return errors.New("this computer does not let programs use Bluetooth: allow it in Windows' settings, under Privacy & security, and try again" + wifi)
	}
	return errors.New("this computer's Bluetooth would not carry the node: turn it off and on in Windows' settings and try again" + wifi)
}

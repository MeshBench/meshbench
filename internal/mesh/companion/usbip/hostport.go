package usbip

// HostPort is a device as the operating system it is plugged into sees it.
type HostPort struct {
	// Port is the serial port's name there, COM3 or /dev/ttyUSB0, and empty
	// until the system has made one.
	Port string
	// Label is how the system names the device in its own lists, which is what
	// a browser's port picker shows. Empty where it goes by the device's own.
	Label string
	// NoDriver is a device the system has seen and has no driver for.
	NoDriver bool
	// Stopped is a device whose driver is installed and did not start.
	Stopped bool
}

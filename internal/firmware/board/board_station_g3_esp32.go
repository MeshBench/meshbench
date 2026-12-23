// The Station_G3_ESP32, as a hardware profile.
//
// One board to a file: a board is edited on its own, so a change to one
// cannot reach another by accident.
package board

import "github.com/MeshBench/meshbench/internal/mesh/energy"

var stationG3ESP32Board = Board{
	Name: "Station_G3_ESP32", MCU: "ESP32-S3", Radio: "SX1262", Vendor: "B&Q Consulting",
	MaxTxDBm: 27, FeedlineDB: 1.5, AntennaDBi: 2.15,
	SensitivityDBm: -136, NoiseFigureDB: 6, SleepUA: 5000,
	Battery:  energy.Battery{Chemistry: energy.LiIon, CapacityMAh: 0, Cells: 1, CutoffV: 3.2},
	Emulated: true,
	// Pins from variants/station_g3_esp32/platformio.ini. Same radio pins as
	// the G2, octal RAM like it, and a second MCU option published separately.
	QEMU: &QEMUWiring{
		Machine: "esp32s3", SPI: 3, NSS: 11, Busy: 47, DIO1: 48,
		PSRAMMB: 8, PSRAMOctal: true,
		// Serial is the USB port: ARDUINO_USB_CDC_ON_BOOT, in
		// boards/station-g3-esp32.json.
		ConsoleOnUSB: true,
		Verified:     true,
	},
	// An SH1106: the same panel with its columns two to the right.
	Hardware: &Panel{
		Screen: &Screen{
			Controller: "SH1106", Bus: BusI2C, Addr: 0x3C,
			WidthPx: 128, HeightPx: 64, Ink: Mono,
		},
		Parts: []Part{
			{Kind: Lamp, Name: "TX", Pin: 35},
			{Kind: Button, Name: "user", Pin: 38, ActiveLow: true},
		},
	},
	Notes: "Mains-powered with an external amplifier: the firmware asks the chip " +
		"for 7 dBm and about half a watt leaves the antenna. Check the licence " +
		"conditions before simulating it at full power. The amplifier and the " +
		"low-noise amplifier ahead of the receiver are each switched by their own " +
		"GPIO, neither of which is RadioLib's transmit-enable line, so a " +
		"front-end module is not the right shape for them and none is declared - " +
		"which means a firmware that leaves the amplifier out will not be caught " +
		"here.",
}

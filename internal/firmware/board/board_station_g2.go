// The Station_G2, as a hardware profile.
//
// One board to a file: a board is edited on its own, so a change to one
// cannot reach another by accident.
package board

import "github.com/MeshBench/meshbench/internal/mesh/energy"

var stationG2Board = Board{
	Name: "Station_G2", MCU: "ESP32-S3", Radio: "SX1262", Vendor: "B&Q Consulting",
	MaxTxDBm: 30, FeedlineDB: 1.5, AntennaDBi: 2.15,
	SensitivityDBm: -136, NoiseFigureDB: 7, SleepUA: 5000,
	Battery:  energy.Battery{Chemistry: energy.LiIon, CapacityMAh: 0, Cells: 1, CutoffV: 3.2},
	Emulated: true,
	// Pins from MeshCore's variants/station_g2/platformio.ini, the RAM and the
	// serial port from its boards/station-g2.json: qio_opi, and
	// ARDUINO_USB_CDC_ON_BOOT over the USB OTG controller.
	QEMU: &QEMUWiring{
		Machine: "esp32s3", SPI: 3, NSS: 11, Busy: 47, DIO1: 48,
		PSRAMMB: 8, PSRAMOctal: true,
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
			{Kind: Button, Name: "user", Pin: 38, ActiveLow: true},
		},
	},
	Notes: "Mains-powered with an external PA, so it is the only board here that " +
		"can legally run 30 dBm where the band plan allows it — and the only one " +
		"whose sleep current does not matter. Check the licence conditions before " +
		"simulating it at full power.",
}

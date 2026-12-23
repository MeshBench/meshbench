// The SenseCap_Solar, as a hardware profile.
//
// One board to a file: a board is edited on its own, so a change to one
// cannot reach another by accident.
package board

import "github.com/MeshBench/meshbench/internal/mesh/energy"

// seeedSenseCapSolarBoard is Seeed's SenseCAP Solar Node P1: an nRF52840 and
// an SX1262 in a weatherproof case with a solar panel, and the first board here
// with external flash.
//
// Named SenseCap_Solar because that is what MeshCore's envs and releases call
// it (SenseCap_Solar_repeater), and the name is what an image is fetched by.
//
// The radio sits where the Xiao_nrf52's does, because the board is built round
// the same module: variants/sensecap_solar/platformio.ini sets P_LORA_NSS=4 and
// P_LORA_DIO_1=1, which variant.cpp's g_ADigitalPinMap resolves to P0.04 and
// P0.03.
var seeedSenseCapSolarBoard = Board{
	Name: "SenseCap_Solar", MCU: "nRF52840", Radio: "SX1262", Vendor: "Seeed",
	MaxTxDBm: 22, FeedlineDB: 0.5, AntennaDBi: 2,
	SensitivityDBm: -137, NoiseFigureDB: 6, SleepUA: 50,
	// Not measured: the case takes 18650 cells it does not ship with, so the
	// pack is whatever the owner fitted. One cell is the least that runs it.
	Battery: energy.Battery{Chemistry: energy.LiIon, CapacityMAh: 3000, Cells: 1, CutoffV: 3.1},
	Panel: energy.Panel{PeakW: 1.5, TiltDeg: 0, AzimuthDeg: 180,
		SoilingFactor: 0.8, ChargeEfficiency: 0.75},
	// Four 18650 slots and a 5 V 1 A solar input, per Seeed's getting-started
	// wiki (wiki.seeedstudio.com/get_started_with_meshtastic_solar_node). In
	// parallel: SenseCapSolarBoard.h reads one cell's voltage.
	Supply:   &PowerInput{Slots: 4, Holder: "18650 button-top, 3.6 V", Parallel: true, Solar: true, SolarMaxV: 5},
	Emulated: true,
	Renode: &RenodeWiring{
		Platform: "platforms/cpus/nrf52840.repl",
		SPIBase:  0x4002F000,
		NssPort:  "gpio0",
		// The XIAO nRF52840 BLE bootloader Seeed's Solar Node page flashes:
		// USB 2886:0044. 0x0059 in MeshCore's board file is the application's.
		BootloaderVID: 0x2886,
		BootloaderPID: 0x0044,
		NssPin:        4,
		// variant.h: PIN_SPI_SCK 8, which variant.cpp maps to P1.13.
		RadioSCK: 45,
		IrqPort:  "gpio0",
		IrqPin:   3,
		// PIN_USER_BTN is D13, P1.01, pulled up by the board. Held high here so
		// an undriven input does not read as the button pressed.
		IdleHighPins: []GPIOPin{{Port: "gpio1", Pin: 1}},
		// The Adafruit nRF52 core builds Serial as a TinyUSB CDC device, so the
		// firmware's console is on USB and not on this part's UART.
		ConsoleOnUSB: true,
		// A P25Q16H, 2 MB, on the QSPI pins: variant.h names the part in
		// EXTERNAL_FLASH_DEVICES, and its PIN_QSPI_* defines are D21 to D26,
		// which variant.cpp maps to SCK P0.21, CSN P0.25, IO0 P0.20 and IO1
		// P0.24. The OTA build stages an update here and Stage0 copies it into
		// internal flash at the next boot, bit-banging these same pins.
		QSPI: &QSPIFlash{
			Part: "P25Q16H", SizeBytes: 2 << 20, JEDEC: 0x856015,
			SCK: 21, CSN: 25, IO0: 20, IO1: 24,
		},
	},
	// What the board shows and what can be pressed on it, from
	// variants/sensecap_solar in MeshCore: variant.h and variant.cpp for the
	// pins, SenseCapSolarBoard.h for the battery arithmetic. No screen.
	Hardware: &Panel{
		Parts: []Part{
			// LED_WHITE is D11, P0.15, and LED_BLUE D12, P0.19, which the
			// repeater flashes on transmit. LED_STATE_ON is 1.
			{Kind: Lamp, Name: "white", Pin: 15},
			{Kind: Lamp, Name: "blue (transmit)", Pin: 19},
			{Kind: Button, Name: "user", Pin: 33, ActiveLow: true},
			// getBattMilliVolts reads D16, P0.31, against a 3.0 V reference
			// through a 1M/512k divider: raw * 3.0 * 3.0 / 4.096 millivolts,
			// so a full 12-bit reading is 8997. VBAT_ENABLE, P0.14, is driven
			// low for the conversion.
			{Kind: Meter, Name: "battery", Pin: 31, FullScaleMV: 8997},
		},
	},

	Notes: "Seeed's SenseCAP Solar Node P1. Carries 2 MB of QSPI flash, where the " +
		"OTA builds stage an update before Stage0 installs it, and which is modelled " +
		"here so an update can be run end to end. Battery and panel figures are " +
		"typical rather than measured: the case takes cells it does not ship with.",
}

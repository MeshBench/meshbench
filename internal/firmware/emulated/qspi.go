package emulated

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// QSPIFlash is a NOR flash chip on the QSPI pins: see board.QSPIFlash, which
// it is copied from, and NRF52840_QSPI.cs, which is the chip.
type QSPIFlash struct {
	Part      string
	SizeBytes int
	JEDEC     uint32
	SCK, CSN  int
	IO0, IO1  int
}

// qspiBase is the controller's address on the nRF52840, and qspiIRQ its line.
const (
	qspiBase = 0x40029000
	qspiIRQ  = 41
)

// norTiming is how long a NOR flash part is busy, in microseconds: erasing a
// 4 KB sector and programming a 256-byte page.
type norTiming struct{ erase, program int }

// norTimings are the typical figures from each part's data sheet, by the name
// a variant's EXTERNAL_FLASH_DEVICES starts with.
var norTimings = map[string]norTiming{
	"P25Q16H":    {8000, 2000},
	"ZD25WQ16B":  {10000, 1300},
	"ZD25WQ32C":  {10000, 2000},
	"MX25R1635F": {40000, 850},
	"MX25R6435F": {40000, 850},
	"W25Q16JV":   {45000, 400},
	"W25Q128JV":  {45000, 400},
	"GD25Q64C":   {50000, 600},
}

// norTimingOf falls back to the figures most 3 V parts are near.
func norTimingOf(part string) norTiming {
	for name, t := range norTimings {
		if strings.HasPrefix(part, name) {
			return t
		}
	}
	return norTiming{45000, 400}
}

// qspiWiring is the platform description for the chip and its pins.
//
// Stage0 bit-bangs the chip on the same pins the controller uses, so the clock,
// chip select and IO0 are wired from the GPIO port into the model, and the model
// answers on IO1 through the port.
func qspiWiring(f *QSPIFlash) string {
	if f == nil {
		return ""
	}
	t := norTimingOf(f.Part)
	s := fmt.Sprintf(`
qspi: MTD.NRF52840_QSPI @ sysbus 0x%X
    gpio: gpio0
    sckPin: %d
    csPin: %d
    io0Pin: %d
    io1Pin: %d
    sizeBytes: %d
    jedecId: %d
    eraseMicros: %d
    programMicros: %d
    IRQ -> nvic@%d
`, qspiBase, f.SCK, f.CSN, f.IO0, f.IO1, f.SizeBytes, f.JEDEC, t.erase, t.program, qspiIRQ)
	for _, pin := range []int{f.SCK, f.CSN, f.IO0} {
		s += fmt.Sprintf("\ngpio0:\n    %d -> qspi@%d\n", pin, pin)
	}
	return s
}

// keptQSPI is where this node's external flash is kept between starts, named
// for the build as its internal storage is, so a reflashed board starts blank.
func (e *EmulatedNode) keptQSPI() string {
	sum := sha256.Sum256([]byte(e.Image))
	if b, err := os.ReadFile(e.Image); err == nil {
		sum = sha256.Sum256(b)
	}
	return filepath.Join(e.Dir, fmt.Sprintf("qspi-%x.bin", sum[:6]))
}

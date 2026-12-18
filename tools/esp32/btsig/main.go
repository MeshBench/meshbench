// Command btsig writes the signatures MeshBench finds an ESP32 image's
// Bluetooth controller entry points by.
//
// A published MeshCore image carries no symbols, so the functions the
// emulator redirects to its own controller - esp_bt_controller_init and the
// rest - have to be found by their code. That code is the same in every
// image built on one framework, except where the linker filled in an
// address: a call's target, a literal's offset, a jump's distance. btsig
// reads a build that has its symbols, takes each function's bytes, and
// blanks those operands, so what is left is what any image built on the same
// framework has at that function.
//
//	go run ./tools/esp32/btsig -chip esp32s3 -framework "arduino-esp32 2.0.17" \
//	    firmware.elf >> internal/firmware/emulated/btsignatures.json
//
// The output is one JSON object, a set; the file is a list of them.
package main

import (
	"debug/elf"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
)

// The functions the emulator redirects, by the name the esp32-vhci device
// gives each, and the two FreeRTOS calls its controller task needs.
var functions = map[string]string{
	"init":                 "esp_bt_controller_init",
	"enable":               "esp_bt_controller_enable",
	"get_status":           "esp_bt_controller_get_status",
	"check_send_available": "esp_vhci_host_check_send_available",
	"send_packet":          "esp_vhci_host_send_packet",
	"register_callback":    "esp_vhci_host_register_callback",
	"task_create":          "xTaskCreatePinnedToCore",
	"task_delay":           "vTaskDelay",
}

type signature struct {
	// Addr is where the reference build has it, which places each function
	// against the others: functions from one object keep their distances.
	Addr uint64 `json:"addr"`
	Code string `json:"code"`
	Mask string `json:"mask"`
}

type set struct {
	Chip      string               `json:"chip"`
	Framework string               `json:"framework"`
	Functions map[string]signature `json:"functions"`
}

func main() {
	chip := flag.String("chip", "", "esp32 or esp32s3")
	framework := flag.String("framework", "", "the framework the build was made on, said for the person reading")
	flag.Parse()
	if *chip == "" || *framework == "" || flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: btsig -chip esp32s3 -framework NAME firmware.elf")
		os.Exit(2)
	}
	out, err := sign(flag.Arg(0), *chip, *framework)
	if err != nil {
		fmt.Fprintln(os.Stderr, "btsig:", err)
		os.Exit(1)
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(b))
}

func sign(path, chip, framework string) (set, error) {
	f, err := elf.Open(path)
	if err != nil {
		return set{}, err
	}
	defer func() { _ = f.Close() }()
	syms, err := f.Symbols()
	if err != nil {
		return set{}, err
	}
	byName := map[string]elf.Symbol{}
	for _, s := range syms {
		byName[s.Name] = s
	}
	out := set{Chip: chip, Framework: framework, Functions: map[string]signature{}}
	for name, sym := range functions {
		s, ok := byName[sym]
		if !ok || s.Size == 0 {
			return set{}, fmt.Errorf("%s has no %s", path, sym)
		}
		code, err := read(f, s.Value, s.Size)
		if err != nil {
			return set{}, fmt.Errorf("%s: %w", sym, err)
		}
		out.Functions[name] = signature{Addr: s.Value, Code: hex.EncodeToString(code), Mask: hex.EncodeToString(mask(code))}
	}
	return out, nil
}

func read(f *elf.File, addr, size uint64) ([]byte, error) {
	for _, s := range f.Sections {
		if s.Type != elf.SHT_PROGBITS || addr < s.Addr || addr+size > s.Addr+s.Size {
			continue
		}
		b := make([]byte, size)
		_, err := s.ReadAt(b, int64(addr-s.Addr))
		return b, err
	}
	return nil, fmt.Errorf("no section holds %#x", addr)
}

// mask is 0xff for every byte that is the same in any link, and 0 for the
// operand bytes the linker chose: those of CALLn, J and L32R.
func mask(code []byte) []byte {
	m := make([]byte, len(code))
	for i := 0; i < len(code); {
		op0 := code[i] & 0x0f
		n := 3
		if op0 >= 8 && op0 <= 0x0d {
			n = 2
		}
		for k := 0; k < n && i+k < len(code); k++ {
			m[i+k] = 0xff
		}
		switch {
		case op0 == 5: // CALL0 to CALL12: the offset fills the rest
			m[i] = 0x3f
			clear(m[i+1 : min(i+3, len(m))])
		case op0 == 6 && code[i]&0x30 == 0: // J
			m[i] = 0x3f
			clear(m[i+1 : min(i+3, len(m))])
		case op0 == 1: // L32R: a 16-bit offset to its literal
			clear(m[i+1 : min(i+3, len(m))])
		}
		i += n
	}
	return m
}

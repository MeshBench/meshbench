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
//
// Zephyr's port of the controller wraps its own thread calls in FreeRTOS's
// shape, so its wrapper is named here beside the FreeRTOS call. Its sleep
// takes a 64-bit count of ticks, which a small one passed as 32 bits and a
// zero is.
var functions = map[string][]string{
	"init":                 {"esp_bt_controller_init"},
	"enable":               {"esp_bt_controller_enable"},
	"get_status":           {"esp_bt_controller_get_status"},
	"check_send_available": {"esp_vhci_host_check_send_available"},
	"send_packet":          {"esp_vhci_host_send_packet"},
	"register_callback":    {"esp_vhci_host_register_callback"},
	"deinit":               {"esp_bt_controller_deinit"},
	"disable":              {"esp_bt_controller_disable"},
	"tx_power_set":         {"esp_ble_tx_power_set"},
	"tx_power_get":         {"esp_ble_tx_power_get"},
	"task_create":          {"xTaskCreatePinnedToCore", "task_create_wrapper"},
	"task_delay":           {"vTaskDelay", "z_impl_k_sleep_ticks"},
}

// direct is the controller's own calls, for a framework that makes them itself
// rather than through ESP-IDF's: esp-radio, in Rust. It hands the controller a
// table of its operating system calls, so none of its own need finding. The
// name is the emulator's, and what follows a colon only tells two apart.
var direct = map[string][]string{
	"osi_register":           {"btdm_osi_funcs_register"},
	"init":                   {"btdm_controller_init"},
	"enable":                 {"btdm_controller_enable"},
	"deinit":                 {"btdm_controller_deinit"},
	"check_send_available":   {"API_vhci_host_check_send_available"},
	"send_packet":            {"API_vhci_host_send_packet"},
	"register_callback":      {"API_vhci_host_register_callback"},
	"yes:clock_source":       {"btdm_lpclk_select_src"},
	"yes:clock_divider":      {"btdm_lpclk_set_div"},
	"yes:awake":              {"btdm_power_state_active"},
	"nothing:sleep":          {"btdm_controller_enable_sleep"},
	"nothing:wake":           {"btdm_wakeup_request"},
	"nothing:waking":         {"btdm_in_wakeup_requesting_set"},
	"nothing:radio_priority": {"coex_pti_v2"},
}

// optional is what a linker drops from a build whose host never calls it.
var optional = map[string]bool{
	"get_status": true, "deinit": true, "disable": true, "tx_power_set": true, "tx_power_get": true,
}

type signature struct {
	// Addr is where the reference build has it, which places each function
	// against the others: functions from one object keep their distances.
	Addr uint64 `json:"addr"`
	Code string `json:"code"`
	Mask string `json:"mask"`
}

type set struct {
	Chip      string `json:"chip"`
	Framework string `json:"framework"`
	// Task is the controller task's stack in bytes, its priority and how long
	// it waits between looks, in the framework's ticks: ESP-IDF's own where
	// absent.
	Task *task `json:"task,omitempty"`
	// Direct is a set of the controller's own calls.
	Direct    bool                 `json:"direct,omitempty"`
	Functions map[string]signature `json:"functions"`
}

// task is what the framework gives the controller's own task.
type task struct {
	Stack int `json:"stack"`
	Prio  int `json:"prio"`
	Wait  int `json:"wait"`
}

func main() {
	chip := flag.String("chip", "", "esp32 or esp32s3")
	framework := flag.String("framework", "", "the framework the build was made on, said for the person reading")
	var t task
	flag.IntVar(&t.Stack, "stack", 0, "the controller task's stack in bytes, where it is not ESP-IDF's")
	flag.IntVar(&t.Prio, "prio", 0, "its priority")
	flag.IntVar(&t.Wait, "wait", 0, "how many of the framework's ticks make a millisecond")
	own := flag.Bool("direct", false, "sign the controller's own calls, from the vendor library linked by itself (linkblob.sh)")
	flag.Parse()
	if *chip == "" || *framework == "" || flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: btsig -chip esp32s3 -framework NAME firmware.elf")
		os.Exit(2)
	}
	names := functions
	if *own {
		names = direct
	}
	out, err := sign(flag.Arg(0), *chip, *framework, names)
	if err != nil {
		fmt.Fprintln(os.Stderr, "btsig:", err)
		os.Exit(1)
	}
	out.Direct = *own
	if t.Stack > 0 {
		out.Task = &t
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(b))
}

func sign(path, chip, framework string, functions map[string][]string) (set, error) {
	f, err := elf.Open(path)
	if err != nil {
		return set{}, err
	}
	defer func() { _ = f.Close() }()
	syms, err := f.Symbols()
	if err != nil {
		return set{}, err
	}
	out := set{Chip: chip, Framework: framework, Functions: map[string]signature{}}
	near, _ := lookup(syms, functions["init"], 0)
	for name, called := range functions {
		s, ok := lookup(syms, called, near.Value)
		if !ok && optional[name] {
			continue
		}
		if !ok {
			return set{}, fmt.Errorf("%s has none of %v", path, called)
		}
		code, err := read(f, s.Value, s.Size)
		if err != nil {
			return set{}, fmt.Errorf("%s: %w", s.Name, err)
		}
		out.Functions[name] = signature{Addr: s.Value, Code: hex.EncodeToString(code), Mask: hex.EncodeToString(mask(code))}
	}
	return out, nil
}

// lookup is the function a build has under one of these names. A static one
// can be there twice, once in each object that wraps it, and the controller's
// own is the one nearest its other calls.
func lookup(syms []elf.Symbol, names []string, near uint64) (elf.Symbol, bool) {
	var best elf.Symbol
	found := false
	away := func(s elf.Symbol) uint64 { return max(s.Value, near) - min(s.Value, near) }
	for _, name := range names {
		for _, s := range syms {
			if s.Name == name && s.Size > 0 && (!found || away(s) < away(best)) {
				best, found = s, true
			}
		}
		if found {
			return best, true
		}
	}
	return best, false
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

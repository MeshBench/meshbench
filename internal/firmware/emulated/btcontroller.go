package emulated

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

// btsignatures.json is written by tools/esp32/btsig from builds that have
// their symbols, one set a chip and framework.
//
//go:embed btsignatures.json
var btSignatureFile []byte

type btSignature struct {
	addr       uint32
	code, mask []byte
}

type btSet struct {
	chip, framework string
	functions       map[string]btSignature
}

func btSets() ([]btSet, error) {
	var raw []struct {
		Chip      string `json:"chip"`
		Framework string `json:"framework"`
		Functions map[string]struct {
			Addr uint32 `json:"addr"`
			Code string `json:"code"`
			Mask string `json:"mask"`
		} `json:"functions"`
	}
	if err := json.Unmarshal(btSignatureFile, &raw); err != nil {
		return nil, err
	}
	sets := make([]btSet, 0, len(raw))
	for _, r := range raw {
		s := btSet{chip: r.Chip, framework: r.Framework, functions: map[string]btSignature{}}
		for name, f := range r.Functions {
			code, err1 := hex.DecodeString(f.Code)
			mask, err2 := hex.DecodeString(f.Mask)
			if err := errors.Join(err1, err2); err != nil || len(code) != len(mask) {
				return nil, fmt.Errorf("btsignatures.json: %s %s is malformed", r.Chip, name)
			}
			s.functions[name] = btSignature{addr: f.Addr, code: code, mask: mask}
		}
		sets = append(sets, s)
	}
	return sets, nil
}

// Two of the controller's VHCI calls are matched whole: they are the same in
// every link and found exactly once. The rest of its calls are compiled into
// the same object, so each is looked for first where the reference build puts
// it against one already found, then by its longest unique prefix near them.
var (
	btAnchors = []string{"send_packet", "register_callback"}
	btNear    = []string{"check_send_available", "init", "enable", "get_status"}
	btTasks   = []string{"task_create", "task_delay"}
)

const (
	btNearWindow = 0x2000
	// The two FreeRTOS calls are both in tasks.c.
	btTaskSpread = 0x4000
	// A prefix shorter than this is too easily found by chance.
	btMinPrefix = 8
)

// ErrNoBluetoothController is a build whose controller entry points match no
// framework MeshBench has signatures for.
var ErrNoBluetoothController = errors.New("this build's Bluetooth controller is not " +
	"one MeshBench knows: it was built on a framework MeshBench has no signatures for")

// btControllerHooks finds, in a merged flash image, the controller entry
// points the emulator redirects, as the esp32-vhci device's hooks property.
func btControllerHooks(flash []byte, chip string) (string, error) {
	segs, err := appSegments(flash)
	if err != nil {
		return "", err
	}
	sets, err := btSets()
	if err != nil {
		return "", err
	}
	for _, set := range sets {
		if set.chip != chip {
			continue
		}
		if found, ok := set.find(segs); ok {
			names := make([]string, 0, len(found))
			for name := range found {
				names = append(names, name)
			}
			sort.Strings(names)
			pairs := make([]string, 0, len(names))
			for _, name := range names {
				pairs = append(pairs, fmt.Sprintf("%s=%#x", name, found[name]))
			}
			return strings.Join(pairs, ";"), nil
		}
	}
	return "", ErrNoBluetoothController
}

func (s btSet) find(segs []segment) (map[string]uint32, bool) {
	found := map[string]uint32{}
	lo, hi := ^uint32(0), uint32(0)
	for _, name := range btAnchors {
		sig := s.functions[name]
		hits := matches(segs, sig, len(sig.code), 0, ^uint32(0), 2)
		if len(hits) != 1 {
			return nil, false
		}
		found[name] = hits[0]
		lo, hi = min(lo, hits[0]), max(hi, hits[0])
	}
	s.placeByDistance(segs, found)
	for _, name := range btNear {
		if _, ok := found[name]; ok {
			continue
		}
		at, ok := longestUnique(segs, s.functions[name], lo-btNearWindow, hi+btNearWindow)
		if !ok {
			return nil, false
		}
		found[name] = at
	}
	s.placeByDistance(segs, found)
	for _, name := range btTasks {
		if _, ok := found[name]; ok {
			continue
		}
		at, ok := longestUnique(segs, s.functions[name], 0, ^uint32(0))
		if !ok {
			return nil, false
		}
		found[name] = at
		s.placeByDistance(segs, found)
	}
	a, b := found[btTasks[0]], found[btTasks[1]]
	if max(a, b)-min(a, b) > btTaskSpread {
		return nil, false
	}
	return found, true
}

// placeByDistance finds what it can at the distance the reference build puts
// it from a function already found, where the whole function matches.
func (s btSet) placeByDistance(segs []segment, found map[string]uint32) {
	for progress := true; progress; {
		progress = false
		for name, sig := range s.functions {
			if _, ok := found[name]; ok {
				continue
			}
			for other, at := range found {
				guess := at + sig.addr - s.functions[other].addr
				if b, ok := bytesAt(segs, guess, len(sig.code)); ok && maskedEqual(b, sig.code, sig.mask) {
					found[name], progress = guess, true
					break
				}
			}
		}
	}
}

// longestUnique is where the longest prefix of a function that is found only
// once in [lo, hi) starts. Past the first call the linker placed differently,
// the rest of a function can differ, so all of it is not asked for.
func longestUnique(segs []segment, sig btSignature, lo, hi uint32) (uint32, bool) {
	n := min(btMinPrefix, len(sig.code))
	cands := matches(segs, sig, n, lo, hi, 1<<20)
	var at uint32
	best := false
	for len(cands) > 0 {
		if len(cands) == 1 {
			at, best = cands[0], true
		}
		if n++; n > len(sig.code) {
			break
		}
		kept := cands[:0]
		for _, c := range cands {
			if b, ok := bytesAt(segs, c, n); ok && maskedEqual(b, sig.code[:n], sig.mask[:n]) {
				kept = append(kept, c)
			}
		}
		cands = kept
	}
	return at, best
}

func bytesAt(segs []segment, addr uint32, n int) ([]byte, bool) {
	for _, sg := range segs {
		if addr >= sg.addr && int(addr-sg.addr)+n <= len(sg.data) {
			return sg.data[addr-sg.addr : int(addr-sg.addr)+n], true
		}
	}
	return nil, false
}

// matches lists where the first n bytes of a signature are found in
// [lo, hi), stopping at limit.
func matches(segs []segment, sig btSignature, n int, lo, hi uint32, limit int) []uint32 {
	var hits []uint32
	for _, sg := range segs {
		for i := 0; i+n <= len(sg.data); i++ {
			addr := sg.addr + uint32(i)
			if addr < lo || addr >= hi || sg.data[i] != sig.code[0] {
				continue
			}
			if maskedEqual(sg.data[i:i+n], sig.code[:n], sig.mask[:n]) {
				hits = append(hits, addr)
				if len(hits) >= limit {
					return hits
				}
			}
		}
	}
	return hits
}

func maskedEqual(a, b, mask []byte) bool {
	for i := range a {
		if (a[i]^b[i])&mask[i] != 0 {
			return false
		}
	}
	return true
}

type segment struct {
	addr uint32
	data []byte
}

// appSegments reads the application a merged image boots: the partition
// table at 0x8000 names it, and its header lists where each segment loads.
func appSegments(flash []byte) ([]segment, error) {
	const table = 0x8000
	app := -1
	for off := table; off+32 <= len(flash) && off < table+0xc00; off += 32 {
		e := flash[off : off+32]
		if !bytes.Equal(e[:2], []byte{0xaa, 0x50}) {
			break
		}
		// type app; factory (0x00) or the first OTA slot (0x10)
		if e[2] == 0 && (e[3] == 0x00 || e[3] == 0x10) {
			if o := int(binary.LittleEndian.Uint32(e[4:])); app < 0 || e[3] == 0x00 {
				app = o
			}
		}
	}
	if app < 0 || app+24 > len(flash) || flash[app] != 0xe9 {
		return nil, errors.New("no application in this image to look for a Bluetooth controller in")
	}
	n, off := int(flash[app+1]), app+24
	segs := make([]segment, 0, n)
	for range n {
		if off+8 > len(flash) {
			return nil, errors.New("the application in this image is cut short")
		}
		addr := binary.LittleEndian.Uint32(flash[off:])
		size := int(binary.LittleEndian.Uint32(flash[off+4:]))
		if off+8+size > len(flash) {
			return nil, errors.New("the application in this image is cut short")
		}
		segs = append(segs, segment{addr: addr, data: flash[off+8 : off+8+size]})
		off += 8 + size
	}
	return segs, nil
}

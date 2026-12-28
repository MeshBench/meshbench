package board

import (
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

// heldBootloader is a backend that can say what its board holds beneath its
// application and put the maker's back: the emulated boards.
type heldBootloader interface {
	BootloaderHeld() emulated.BootloaderState
	RestoreBootloader() error
	ChooseBootloader(file string) error
	CheckBootloader(file string) error
}

// registerBoardBootloader: what a board holds beneath its application, and
// putting its maker's back. A board keeps its bootloader and SoftDevice when
// its application changes, so one an update installed is still there after
// the node is pinned to another build; this is where that is seen and undone.
func registerBoardBootloader(st *state.Store, s *session.Sim) {
	st.Handle("node.bootloader", func(w *state.World, p any) (any, error) {
		name, held, err := bootloaderOf(s, p, "node.bootloader")
		if err != nil {
			return nil, err
		}
		st := held.BootloaderHeld()
		return map[string]any{"node": name, "bootloader": st.Bootloader, "softdevice": st.SoftDevice,
			"from": st.From, "fits": st.Fits, "protocol": st.Protocol, "note": st.Note}, nil
	})
	// Restarted around the forgetting, as a board is reflashed powered down:
	// a bootloader still running would write itself back the next time it
	// recorded anything.
	st.Handle("node.bootloader_restore", func(w *state.World, p any) (any, error) {
		name, held, err := bootloaderOf(s, p, "node.bootloader_restore")
		if err != nil {
			return nil, err
		}
		if err := s.StopFirmware(w, name, "putting its maker's bootloader back"); err != nil {
			return nil, err
		}
		if err := held.RestoreBootloader(); err != nil {
			return nil, err
		}
		if err := s.StartFirmware(w, name, "behind its maker's bootloader"); err != nil {
			return nil, err
		}
		return map[string]any{"node": name, "restored": true}, nil
	})
}

// registerBoardBootloaderUse: a bootloader of somebody's own beneath the build
// a node runs. It is the build's from then on, whichever node runs it.
func registerBoardBootloaderUse(st *state.Store, s *session.Sim) {
	st.Handle("node.bootloader_use", func(w *state.World, p any) (any, error) {
		name, held, err := bootloaderOf(s, p, "node.bootloader_use")
		if err != nil {
			return nil, err
		}
		path, _ := session.StringField(p, "path")
		// Judged before the board is stopped, so a file that will not do leaves
		// it running.
		if err := held.CheckBootloader(path); err != nil {
			return nil, err
		}
		if err := s.StopFirmware(w, name, "changing its bootloader"); err != nil {
			return nil, err
		}
		if err := held.ChooseBootloader(path); err != nil {
			return nil, err
		}
		if err := s.StartFirmware(w, name, "behind its bootloader"); err != nil {
			return nil, err
		}
		return map[string]any{"node": name, "chosen": path != ""}, nil
	})
}

func bootloaderOf(s *session.Sim, p any, verb string) (string, heldBootloader, error) {
	name, _ := session.StringField(p, "node")
	if name == "" {
		return "", nil, session.BadParams("%s needs a node", verb)
	}
	n, found := s.LiveEngine().NodeByName(name)
	if !found || n.Firmware == nil {
		return "", nil, fmt.Errorf("%s is not running: start it to read what its board holds", name)
	}
	held, ok := n.Firmware.Backend.(heldBootloader)
	if !ok {
		return "", nil, fmt.Errorf("%s runs on this computer rather than on an emulated board, so it has no bootloader", name)
	}
	return name, held, nil
}

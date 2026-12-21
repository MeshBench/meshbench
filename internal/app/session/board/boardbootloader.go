package board

import (
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
)

// heldBootloader is a backend that can say what its board holds beneath its
// application and put the maker's back: the emulated nRF52 boards.
type heldBootloader interface {
	BootloaderHeld() emulated.BootloaderState
	RestoreBootloader() error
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
			"from": st.From, "fits": st.Fits, "note": st.Note}, nil
	})
	st.Handle("node.bootloader_restore", func(w *state.World, p any) (any, error) {
		name, held, err := bootloaderOf(s, p, "node.bootloader_restore")
		if err != nil {
			return nil, err
		}
		if err := held.RestoreBootloader(); err != nil {
			return nil, err
		}
		return map[string]any{"node": name, "restored": true,
			"note": "the maker's bootloader is back from the node's next start: restart it to boot behind it"}, nil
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
		return "", nil, fmt.Errorf("%s is not an emulated nRF52 board, and only those have a bootloader "+
			"and SoftDevice beneath the application", name)
	}
	return name, held, nil
}

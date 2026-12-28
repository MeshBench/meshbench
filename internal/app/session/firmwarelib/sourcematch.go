package firmwarelib

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/diag/plain"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
	"github.com/MeshBench/meshbench/internal/firmware/sources"
)

// registerSourceMatch: which board each name a source publishes is, and what
// its programs need on one.
func registerSourceMatch(st *state.Store) {
	st.Handle("firmware.source.names", func(_ *state.World, p any) (any, error) {
		src, err := sourceCalled(session.PrimaryString(p, "source"))
		if err != nil {
			return nil, err
		}
		bs, unread, _, err := readBuilds(src)
		if err != nil {
			return nil, err
		}
		names := sources.Names(src, bs, unread)
		return map[string]any{"source": src.ID, "names": names, "count": len(names)}, nil
	})
	st.Handle("firmware.source.needs", func(w *state.World, p any) (any, error) {
		return setNeeds(w, p)
	})
}

func setNeeds(w *state.World, p any) (any, error) {
	id, name := session.PrimaryString(p, "source"), namedOf(p, "name")
	src, err := sourceCalled(id)
	if err != nil {
		return nil, err
	}
	if name == "" {
		return nil, session.BadParams("firmware.source.needs needs name: the board as the source publishes it")
	}
	n := sources.Need{Name: name, Role: firmware.CanonicalRole(namedOf(p, "role")), Variant: namedOf(p, "variant")}
	for _, x := range src.Needs {
		if strings.EqualFold(x.Name, name) && x.Role == n.Role && x.Variant == n.Variant {
			n = x
		}
	}
	device := namedOf(p, "device")
	if boot, ok := session.NamedField(p, "bootloader"); ok {
		if err := looksLikeBootloader(boot, firstOf(device, deviceNamed(src, name))); err != nil {
			return nil, err
		}
		n.Bootloader = boot
	}
	if on, ok := session.BoolOf(p, "card_required"); ok {
		n.CardRequired = on
	}
	if _, err := sourceStore().SetNeed(id, n, device); err != nil {
		return nil, err
	}
	w.Say("changed what " + src.Name + "'s builds for " + name + " need")
	return map[string]any{"source": id, "name": name, "bootloader": n.Bootloader, "card_required": n.CardRequired}, nil
}

// sourceCalled is the source with an id.
func sourceCalled(id string) (sources.Source, error) {
	all, err := sourceStore().List()
	if err != nil {
		return sources.Source{}, err
	}
	for _, x := range all {
		if x.ID == id {
			return x, nil
		}
	}
	return sources.Source{}, session.BadParams("no source called %q", id)
}

// deviceNamed is the board a source's name is taken for.
func deviceNamed(src sources.Source, name string) string {
	for _, n := range sources.Names(src, []sources.Build{{Board: name}}, nil) {
		if n.Name == name {
			return n.Device
		}
	}
	return ""
}

// looksLikeBootloader refuses a file that cannot be one for the board. What is
// in it is checked against each build as it is fetched.
func looksLikeBootloader(file, device string) error {
	if file == "" {
		return nil
	}
	if _, err := os.Stat(file); err != nil {
		return fmt.Errorf("there is no file at %s", file)
	}
	ext, want := strings.ToLower(filepath.Ext(file)), []string{".bin"}
	if b, err := board.BoardByName(device); err == nil && strings.HasPrefix(b.MCU, "nRF52") {
		want = []string{".zip", ".hex"}
	}
	for _, x := range want {
		if ext == x {
			return nil
		}
	}
	return fmt.Errorf("%s is not a bootloader for this board: it takes a %s", filepath.Base(file), strings.Join(want, " or a "))
}

// putNeeds gives a build just fetched what its program needs. A bootloader
// that does not go with it leaves the build as its publisher made it, and says
// so.
func putNeeds(w *state.World, b sources.Build, theirs, image string) error {
	set := firmware.LoadBuildSettings(image)
	set.Bootloader = theirs
	set.CardRequired = set.CardRequired || b.Needs.CardRequired
	if own := b.Needs.Bootloader; own != "" {
		if err := emulated.SetBootloader(&set, own, image); err != nil {
			set.Bootloader, set.BootloaderSource = theirs, ""
			w.Warn(fmt.Sprintf("%s was fetched without the bootloader chosen for it: %s", b.File, plain.Why(err)))
		}
	}
	return firmware.SaveBuildSettings(image, set)
}

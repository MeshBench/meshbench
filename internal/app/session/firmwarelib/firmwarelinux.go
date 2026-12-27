package firmwarelib

import (
	"bytes"
	"encoding/json"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
	"github.com/MeshBench/meshbench/internal/firmware/linuxvm"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// linuxOf reads firmware.update's linux parameter: a launch to set, or null
// or false to say the build is not a Linux program after all. present is
// false where the caller did not mention it.
func linuxOf(p any) (launch *firmware.LinuxLaunch, present bool, err error) {
	m, _ := p.(map[string]any)
	v, present := m["linux"]
	if !present {
		return nil, false, nil
	}
	if v == nil || v == false {
		return nil, true, nil
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, true, session.BadParams("linux: %v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var l firmware.LinuxLaunch
	if err := dec.Decode(&l); err != nil {
		return nil, true, session.BadParams("linux takes args, env, spidev, gpiochip, "+
			"dio1, busy, nss and reset: %v", err)
	}
	if err := l.Check(); err != nil {
		return nil, true, session.BadParams("%v", err)
	}
	return &l, true, nil
}

// onlyInVM is the launch a build starts with where the Linux VM is the only
// place on this computer it can run, or nil. Left unset it would be a build
// that imports and then cannot start, for want of a tick nobody mentioned.
func onlyInVM(path string) *firmware.LinuxLaunch {
	if !linuxvm.Wanted() || emulated.InspectFile(path).OS != "linux" {
		return nil
	}
	l := firmware.LinuxPresets[0].Launch
	return &l
}

// linuxDetails is what firmware.details says about starting a build as a
// Linux program: its launch, if it has one, and what a new one starts from.
func linuxDetails(out map[string]any, set firmware.BuildSettings, native bool) {
	if !native {
		return
	}
	out["linux"] = set.Linux
	out["linux_presets"] = firmware.LinuxPresets
	out["linux_placeholders"] = firmware.LinuxPlaceholders
	// Where such a build runs on this computer: directly, or in the Linux VM
	// where this is not a Linux computer.
	out["linux_runs_in"] = "this computer"
	if linuxvm.Wanted() {
		out["linux_runs_in"] = "a Linux VM"
	}
}

// registerNodeLinux is one node's own Linux launch: what its build says, what
// the node says instead, and which of them it starts with.
func registerNodeLinux(st *state.Store, s *session.Sim) {
	st.Handle("node.linux", func(w *state.World, p any) (any, error) {
		name := session.PrimaryString(p, "node")
		n, ok := s.NodeSpec(name)
		if !ok {
			return nil, session.BadParams("no node named %q", name)
		}
		build := nodeBuildLinux(w, s, n)
		own, set, err := linuxOf(p)
		if err != nil {
			return nil, err
		}
		if set {
			if own != nil && build == nil {
				return nil, session.BadParams("%s runs %s, which is not a Linux program: "+
					"tick Linux program in that build's details first", name, n.Firmware.Version)
			}
			if err := s.SetNodeLinux(name, own); err != nil {
				return nil, err
			}
			n.Firmware.Linux = own
			w.Say(name + "'s Linux wiring changes at its next start")
		}
		runs := build
		if build != nil && n.Firmware.Linux != nil {
			runs = n.Firmware.Linux
		}
		return map[string]any{"node": name, "build": n.Firmware.Version,
			"build_linux": build, "own": n.Firmware.Linux, "runs": runs}, nil
	})
}

// nodeBuildLinux is the Linux launch of the build a node is pinned to, nil
// where that build is not a Linux program or not on this machine.
func nodeBuildLinux(w *state.World, s *session.Sim, n scenario.Node) *firmware.LinuxLaunch {
	if n.Firmware.Board != "" {
		return nil
	}
	if len(w.Library) == 0 {
		fillLibrary(s, w)
	}
	role := firmware.CanonicalRole(string(n.Firmware.Role))
	for _, r := range w.Library {
		if r.Native && r.OnDisk && r.Version == n.Firmware.Version && (role == "" || r.Role == role) {
			return r.Settings.Linux
		}
	}
	return nil
}

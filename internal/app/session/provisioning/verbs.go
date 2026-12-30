// Package provisioning holds the provisioning settings verbs - reading them,
// changing what a future run provisions with, and re-provisioning the running
// nodes. Split out of internal/app/session; the Provisioning type and its logic
// stay in core because the experiment matrix shares them, so this reaches them
// through the accessors session exports and registers its verbs from init.
package provisioning

import (
	"fmt"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

func registerProvisioningSettings(st *state.Store, s *session.Sim) {
	st.Handle("provisioning.get", func(w *state.World, _ any) (any, error) {
		return s.Provisioning().Describe(), nil
	})

	st.Handle("provisioning.set", func(w *state.World, p any) (any, error) {
		pr := s.Provisioning()
		if _, asked := session.NamedNum(p, "advert_hops"); asked {
			return nil, session.BadParams("MeshCore has no advert.hops setting: flood_max_advert is the limit it has")
		}
		stagger, err := session.NamedNumInRange("provisioning.set", "stagger_ms", p,
			float64(pr.StaggerMs), 0, session.MaxStaggerMs)
		if err != nil {
			return nil, err
		}
		for name, set := range map[string]func(bool){
			"set_name":         func(v bool) { pr.SetName = v },
			"set_position":     func(v bool) { pr.SetPosition = v },
			"set_clock":        func(v bool) { pr.SetClock = v },
			"set_radio":        func(v bool) { pr.SetRadio = v },
			"region_from_area": func(v bool) { pr.RegionFromArea = v },
			"default_scope":    func(v bool) { pr.DefaultScope = v },
		} {
			if v, ok := session.BoolField(p, name); ok {
				set(v)
			}
		}
		if v, ok := session.NamedNum(p, "advert_minutes"); ok {
			pr.AdvertMinutes = int(v)
		}
		pr.StaggerMs = int(stagger)
		if v, ok := session.NamedNum(p, "flood_max_advert"); ok {
			pr.FloodMaxAdvert = int(v)
		}
		if v, ok := session.NamedNum(p, "path_hash_mode"); ok {
			pr.PathHashMode = int(v)
		}
		if v, ok := session.NamedNum(p, "comp_path_hash_mode"); ok {
			pr.CompPathHashMode = int(v)
		}
		if v, ok := session.NamedField(p, "loop_detect"); ok {
			pr.LoopDetect = v
		}
		if v, ok := session.NamedField(p, "cad"); ok {
			pr.CadMode = v
		}
		if v, ok := session.NamedField(p, "extra"); ok {
			pr.Extra = v
		}
		w.Provisioning, w.ProvisioningNode = nil, ""
		w.Say("provisioning changed; the next start uses it")
		return pr.Describe(), nil
	})

	st.Handle("provisioning.apply", func(w *state.World, _ any) (any, error) {
		if s.Engine() == nil {
			return nil, fmt.Errorf("no network loaded")
		}
		sent := 0
		for _, n := range s.Nodes() {
			en, ok := s.Engine().NodeByName(n.Name)
			if !ok || en.Firmware == nil {
				continue
			}
			if n.Kind == scenario.Companion {
				if err := s.TellRadio(s.Engine(), en); err != nil {
					return nil, fmt.Errorf("%s: %w", n.Name, err)
				}
			}
			// The start's own list, regions and all, and nothing for a build
			// that does not take MeshCore's commands.
			for _, line := range s.ProvisionLinesFor(n, session.ExpArm{}) {
				if line.Comment {
					continue
				}
				if err := en.Firmware.Bridge.TypeLine(line.Command); err != nil {
					return nil, fmt.Errorf("%s: %w", n.Name, err)
				}
			}
			sent++
		}
		w.Say(fmt.Sprintf("re-provisioned %d running nodes", sent))
		return map[string]any{"nodes": sent}, nil
	})
}

func init() { session.RegisterDomain(registerProvisioningSettings) }

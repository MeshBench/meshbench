package firmwarelib

import (
	"bytes"
	"encoding/json"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/firmware"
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

// linuxDetails is what firmware.details says about starting a build as a
// Linux program: its launch, if it has one, and what a new one starts from.
func linuxDetails(out map[string]any, set firmware.BuildSettings, native bool) {
	if !native {
		return
	}
	out["linux"] = set.Linux
	out["linux_presets"] = firmware.LinuxPresets
	out["linux_placeholders"] = firmware.LinuxPlaceholders
}

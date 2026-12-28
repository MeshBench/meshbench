package session

import (
	"fmt"
	"strconv"

	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/mesh/proto"
	"github.com/MeshBench/meshbench/internal/sim/engine"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// tempRadioMinutes is how long the radio settings sent at start hold before
// the firmware goes back to its stored ones, which are the same settings.
const tempRadioMinutes = 1440

// radioCommands puts a node on the network's radio settings from its console.
// MeshCore stores "set radio" and uses it from the next boot, so tempradio
// follows it to change the radio now.
func radioCommands(r scenario.RadioConfig) []string {
	if r.CentreHz <= 0 || r.BandwidthHz <= 0 {
		return nil
	}
	short := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	set := fmt.Sprintf("%s,%s,%d,%d", short(r.CentreHz/1e6), short(r.BandwidthHz/1000),
		r.SpreadFactor, r.CodingRate+4)
	return []string{
		"set radio " + set,
		fmt.Sprintf("tempradio %s,%d", set, tempRadioMinutes),
	}
}

// tellCompanionRadio is radioCommands for a companion, which has no console.
// A published companion image is left to the app that connects to it.
func tellCompanionRadio(eng *engine.Engine, en *engine.Node) error {
	n := en.Spec()
	r := n.Radio
	if n.Kind != scenario.Companion || publishedCompanion(n) || r.CentreHz <= 0 || r.BandwidthHz <= 0 {
		return nil
	}
	return eng.CompanionStream(en).Type(compFrame(proto.SetRadioParams(
		uint32(r.CentreHz/1000), uint32(r.BandwidthHz), uint8(r.SpreadFactor), uint8(r.CodingRate+4))))
}

// TellRadio gives a node that has just started the network's radio settings,
// where these settings ask for it and the build takes MeshCore's commands.
func (s *Sim) TellRadio(eng *engine.Engine, en *engine.Node) error {
	n := en.Spec()
	if !s.provisioning().SetRadio || dialectOf(n, firmware.ListInstalled(firmware.DefaultCacheDir())) != "" {
		return nil
	}
	if n.Kind == scenario.Companion {
		return tellCompanionRadio(eng, en)
	}
	fw := eng.FirmwareOf(en)
	if fw == nil {
		return nil
	}
	for _, c := range radioCommands(n.Radio) {
		if err := fw.Bridge.TypeLine(c); err != nil {
			return err
		}
	}
	return nil
}

// tellCompanionRadios gives every companion that is up the network's radio
// settings. The console lines the rest of the network is sent do not reach one.
func (s *Sim) tellCompanionRadios(eng *engine.Engine, nodes []scenario.Node) {
	for _, n := range nodes {
		if n.Kind != scenario.Companion {
			continue
		}
		if en, ok := eng.NodeByName(n.Name); ok && eng.FirmwareOf(en) != nil {
			_ = s.TellRadio(eng, en)
		}
	}
}

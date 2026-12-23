package session

import (
	"reflect"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// An experiment listed the settings for itself, and left out the radio realism
// and the network's own frequency: its answers came from another model than the
// run beside them. A field added to the engine and not here fails this.
func TestTheEngineIsToldEverySettingTheSessionHas(t *testing.T) {
	s := &Sim{freqMHz: 868.5, excessLossDB: 18, rfMode: "waveform", unverifiedWiring: true,
		pinned:  []scenario.PinnedLink{{A: "a", B: "b", LossDB: 120}},
		realism: state.RFRealism{OscPPM: 1, MultipathDB: 2, FadingHz: 3, ImplLossDB: 4, SaturationDBm: -5}}
	c := reflect.ValueOf(s.EngineConfig(7))
	// The engine's own, which no session sets.
	own := map[string]bool{"ProfileStepM": true, "FirmwareTickTimeout": true}
	for i := range c.NumField() {
		if name := c.Type().Field(i).Name; c.Field(i).IsZero() && !own[name] {
			t.Errorf("%s is left unset", name)
		}
	}
}

// A repeater site's year on solar, for the selected node.
//
// Through internal/energy, which runs the year hourly rather than daily: the
// thing being tested is whether the pack gets through the night, and a daily
// energy balance cannot see a night.
//
// The duty cycle comes from the run rather than from a form. A site sized
// against a guessed duty is a site sized against a guess, and the simulator is
// sitting right there having measured the real one.
package session

import (
	"errors"
	"os"
	"sync/atomic"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/mesh/energy"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// EnergyEnabled reports whether the solar site study is switched on. It is off
// by default: the model is not yet trusted (#254), and a plausible-looking
// worst-day figure from an untrusted model is worse than none. Set
// MESHBENCH_ENERGY to any non-empty value to run the work in progress.
func EnergyEnabled() bool { return os.Getenv("MESHBENCH_ENERGY") != "" || energyOn.Load() }

// energyOn is the same switch thrown from a window or a script, for whoever
// has read the caveat and wants the numbers anyway.
var energyOn atomic.Bool

// Supply is what powers one node, where it differs from the stated hilltop:
// its battery, its panel as mounted, and a year of measured weather at its
// square when one has been fetched. A zero field keeps the default.
type Supply struct {
	Battery energy.Battery
	Panel   energy.Panel
	// NoPanel is a node with no solar at all, which a zero Panel cannot say:
	// zero means "the stated panel".
	NoPanel bool
	// NoBattery is a board with no cells fitted, for the same reason: a zero
	// capacity reads as "not said" and takes the default pack.
	NoBattery bool
	// Hours is a measured year (8760 of them) or nil for the stated months.
	Hours []energy.Hour
	// WeatherYear is which year Hours is, for saying so.
	WeatherYear int
	// Lat and Lon place the panel where the node has no place of its own -
	// a breadboard node sits on a bench, not a hill - and are zero to use
	// the node's position.
	Lat, Lon float64
}

// Where is the point the sun is worked out for: the supply's own place when
// it has one, otherwise the node's.
func (sp Supply) Where(n scenario.Node) (lat, lon float64) {
	if sp.Lat != 0 || sp.Lon != 0 {
		return sp.Lat, sp.Lon
	}
	return n.Position.Lat, n.Position.Lon
}

// SetSupply records what powers a node; Supply reads it back.
func (s *Sim) SetSupply(name string, sp Supply) {
	if s.supplies == nil {
		s.supplies = map[string]Supply{}
	}
	s.supplies[name] = sp
}

// Supply is the node's recorded supply, with the defaults filled in.
func (s *Sim) Supply(name string) Supply {
	sp := s.supplies[name]
	if sp.NoBattery {
		sp.Battery = energy.Battery{}
	} else if sp.Battery.CapacityMAh <= 0 {
		sp.Battery = defaultBattery
	}
	if sp.NoPanel {
		sp.Panel = energy.Panel{}
	} else if sp.Panel == (energy.Panel{}) {
		sp.Panel = defaultPanel
	}
	return sp
}

// DefaultBattery and DefaultPanel are what a node has until its power is set,
// and what one put back after "none" starts from rather than an empty part.
func DefaultBattery() energy.Battery { return defaultBattery }

// DefaultPanel is the panel counterpart of DefaultBattery.
func DefaultPanel() energy.Panel { return defaultPanel }

// StatedWeather is the monthly cloud and temperature the year falls back on
// without a measured year, so the live ledger and the year agree.
func StatedWeather() (cloud, tempC [12]float64) { return ukCloud, ukTempC }

// NodeLoad is the current a node draws by radio state, the same figures the
// year is run on.
func NodeLoad() energy.Load { return defaultLoad }

// ErrEnergyDisabled is what the energy verbs return while the feature is off,
// so a script gets a reason rather than a wrong number.
var ErrEnergyDisabled = errors.New(
	"energy monitoring is not ready and is disabled; energy.enable turns the unfinished model on for this session")

// A typical UK hilltop repeater, stated here so that changing it is a decision
// rather than a discovery. These are the defaults the panel starts from; the
// point of the panel is to change them and watch the worst day move.
var (
	defaultBattery = energy.Battery{
		Chemistry: energy.LiFePO4, CapacityMAh: 20000, Cells: 4,
		// The regulator's dropout, not the cell's floor: a node dies when its
		// 3.3 V rail collapses, not when the cell is empty.
		CutoffV: 10.0,
	}
	defaultPanel = energy.Panel{
		PeakW: 50, TiltDeg: 50, AzimuthDeg: 180, SoilingFactor: 0.8,
	}
	// The transmit current is the SX1262's own curve against output power.
	// Without it a transmission cost nothing, and two builds that differ only
	// in how much they send came out identical.
	defaultLoad = energy.Load{SleepUA: 20, IdleMA: 12, RxMA: 14, TxMA: energy.SX1262TxCurrentMA}
	// Scotland, monthly mean cloud cover and temperature. Not climate data -
	// that is a separate problem - but stated numbers rather than an implied
	// clear sky, which would make every site look like it works.
	ukCloud = [12]float64{0.75, 0.72, 0.68, 0.62, 0.58, 0.60, 0.62, 0.63, 0.65, 0.70, 0.76, 0.78}
	ukTempC = [12]float64{4, 4, 6, 8, 11, 14, 16, 16, 13, 10, 6, 4}
)

// EnergyFor simulates a year at one node, using the duty cycle the run
// measured for it.
func EnergyFor(n scenario.Node, dutyPct float64, sp Supply) (*state.Energy, error) {
	return energyYear(n, dutyPct, 0, sp)
}

// EnergyAtDraw simulates a year at one node drawing drawMA on average, as its
// board was measured drawing: what two firmwares on one board differ by.
func EnergyAtDraw(n scenario.Node, drawMA float64, sp Supply) (*state.Energy, error) {
	return energyYear(n, 0, drawMA, sp)
}

func energyYear(n scenario.Node, dutyPct, drawMA float64, sp Supply) (*state.Energy, error) {
	lat, lon := sp.Where(n)
	tx := dutyPct / 100
	if tx < 0 {
		tx = 0
	}
	site := energy.Site{
		Name: n.Name, LatDeg: lat, LonDeg: lon,
		Battery: sp.Battery, Panel: sp.Panel, Load: defaultLoad, Hours: sp.Hours,
		// Whatever is not transmitting is listening: a repeater's receiver is
		// what sets its battery life, not its transmitter, and assuming it
		// sleeps between packets would flatter the site by a factor.
		Duty:         energy.Duty{TxFraction: tx, RxFraction: 1 - tx},
		TxPowerDBm:   n.TxPowerDBm,
		DrawMA:       drawMA,
		CloudByMonth: ukCloud,
		TempCByMonth: ukTempC,
	}
	res, err := energy.SimulateYear(site)
	if err != nil {
		return nil, err
	}
	out := &state.Energy{
		Node: n.Name, WorstSoC: res.WorstSoC, WorstDay: res.WorstDay,
		DeadDays: res.DeadDays, AutonomyDays: res.AutonomyDays,
		DutyPct: dutyPct,
		SoC:     make([]float64, 0, len(res.Days)),
	}
	for _, d := range res.Days {
		out.SoC = append(out.SoC, d.MinSoC)
	}
	return out, nil
}

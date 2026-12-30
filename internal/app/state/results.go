// What a run produced, in the shapes the panels read: sweeps, budgets,
// energy, routes, imports and the measurements taken against reality.
package state

import (
	"math"
	"time"
)

// ArmSummary is one arm of an experiment, averaged over its seeds.
type ArmSummary struct {
	Arm string
	// Runs is how many seeds measured something, and Failed how many came back
	// with an error instead. Separate because a failed cell counts nothing
	// rather than counting zero, and averaging its zeros in turned an arm that
	// did not run into the worst result the sweep had ever produced. Runs at
	// zero means every metric below is absent, not measured as none.
	Runs      int
	Failed    int
	TX        float64
	RX        float64
	Delivered float64
	Redundant float64
	Collided  float64
	AirtimeMs float64
	// RXSpread is how much the seeds of this arm disagree, as a fraction of
	// its own mean: half the range, so it reads as a ±. Zero means every seed
	// returned the same number, which is one draw repeated rather than a
	// spread - and a difference between arms cannot be called larger than a
	// noise nobody has measured.
	RXSpread float64
	// IRQSuppressed and BusyMs are what the arm's chips counted over a cell,
	// summed across nodes and averaged across seeds: events the firmware's
	// IrqMask kept out, and how long the detection flags were up. Two
	// firmwares that deliver identically can differ only here. Each Has is
	// false where no seed's chip counted it, which is a dash and not a zero.
	IRQSuppressed, BusyMs  float64
	HasSuppressed, HasBusy bool
	// PerSecond is receptions in each second after the burst, summed over this
	// arm's seeds. The shape of the flood rather than its total.
	PerSecond []int
}

// RunRow is one cell of the matrix: an arm at a seed, and where it has got to.
//
// Per run rather than per arm because a sweep is watched while it runs, and an
// arm summary says nothing until every seed of it has finished.
type RunRow struct {
	Arm   string
	Seed  uint64
	State string // queued, running, done, failed
	// Result is what came back, or why nothing did.
	Result string
}

// Matrix is one metric over arms and seeds.
//
// Values is row-major, arms down and seeds across, and NaN marks a cell that
// was not run. Not zero: a run that did not happen and a run that measured
// nothing are different claims, and a heatmap that draws them the same colour
// tells the reader the wrong one.
type Matrix struct {
	Metric string
	Arms   []string
	Seeds  []uint64
	Values []float64
	// BySeed says whether the second arm beat the first on every seed or only
	// on some, where the arms are alternatives. A load sweep's are not, and
	// has none.
	BySeed string
	// Sent is how many messages each arm of a load sweep offered in one run,
	// which its deliveries are read against. Nil for an experiment, whose arms
	// all send the same ones.
	Sent []int
}

// MatrixRow is one arm over all its seeds: the mean, and how far the runs
// spread, so one lucky seed is not mistaken for the arm.
type MatrixRow struct {
	Arm             string
	Mean, Low, High float64
	Runs            int
}

// Rows is each arm's summary. An arm that never ran has no runs, and its
// numbers mean nothing.
func (m *Matrix) Rows() []MatrixRow {
	out := make([]MatrixRow, len(m.Arms))
	n := len(m.Seeds)
	for i, arm := range m.Arms {
		r := MatrixRow{Arm: arm}
		for _, v := range m.Values[i*n : i*n+n] {
			if math.IsNaN(v) {
				continue
			}
			if r.Runs == 0 {
				r.Low, r.High = v, v
			}
			r.Low, r.High = min(r.Low, v), max(r.High, v)
			r.Mean += v
			r.Runs++
		}
		if r.Runs > 0 {
			r.Mean /= float64(r.Runs)
		}
		out[i] = r
	}
	return out
}

// Energy is a year at one site.
//
// SoC is the daily minimum state of charge, not the daily mean: a pack that
// averages half full and empties every night at three is a pack that does not
// work, and the mean is the number that hides it.
type Energy struct {
	Node         string
	DutyPct      float64
	SoC          []float64
	WorstSoC     float64
	WorstDay     int
	DeadDays     int
	AutonomyDays float64
}

// Send is one scheduled line at a node, from the fixture.
type Send struct {
	Node    string
	AtMs    uint32
	EveryMs uint32
	Command string
}

// Assertion is one claim the fixture makes about a run.
type Assertion struct {
	Kind     string
	Node     string
	WithinMs uint32
	AtLeast  int
	AtMost   int
	MaxPct   float64
}

// Endpoint is one companion served to a client.
type Endpoint struct {
	Node string
	Kind string
	// Addr is where to point a client: the machine's own address and the
	// port, not the address the listener was bound to. A TCP companion is
	// bound to every interface, and "0.0.0.0:5301" is a thing nobody can
	// type into a client on another machine.
	Addr string
	// Addrs is every address this endpoint answers on, for a machine with
	// more than one - a laptop on wifi and ethernet is two, and which one
	// the other end can reach is not this program's to guess.
	Addrs    []string
	Attached bool
}

// SDRSource is one observer currently served as an rtl_tcp source.
type SDRSource struct {
	Node     string
	Addr     string
	RateHz   float64
	Attached bool
}

// BuildingPoly is one footprint the map can draw: the outer ring in
// lat/lon and the material that decides its colour. Data only - the
// session produces it, the toolkit consumes it, and neither imports the
// other's world.
type BuildingPoly struct {
	Ring     [][2]float64
	Material string
}

// RouteSearch is the planner's search in hand: which pair it is for, whether
// it is still going, and why it stopped if it failed. A reader waits on this,
// not on the status line, which any other verb may overwrite meanwhile.
type RouteSearch struct {
	From, To string
	Busy     bool
	Failed   string
	// Gap is where the way between them breaks today, nil when they are
	// already joined or nothing has been measured.
	Gap *RouteGap
}

// RouteGap is the two nodes nearest each other across a break in the network.
type RouteGap struct {
	A, B string
	Km   float64
}

// ReplaySource is a CoreScope deployment being read for a recorded day: its
// observers once listed, and the day last fetched from one of them onto disk,
// where replay.frames reads it like any other capture.
type ReplaySource struct {
	URL       string
	Observers []ReplayObserver
	// Busy names what is being fetched, "observers" or "day", and Failed why
	// the last fetch stopped short.
	Busy, Failed string
	// Observer, Day, Path and Frames are the last day fetched, and Read of
	// Of how far a fetch still going has got, in transmissions.
	Observer, Day, Path string
	Frames, Read, Of    int
}

// ReplayObserver is one of the deployment's observers.
type ReplayObserver struct {
	ID, Name string
	Packets  int
	LastSeen string
}

// Route is one way to connect two points, from the planner.
type Route struct {
	NewSites     int
	Hops         int
	LongestHopKm float64
	Through      string
	// Path is every point along it, and Masts the ones that would be built.
	Path  [][2]float64
	Masts []Mast
	// Why the first route is first; empty on the rest.
	Why string
}

// Mast is a place a route would have a new repeater, and the node nearest it.
type Mast struct {
	Lat, Lon, GroundM, HeightM float64
	Near                       string
	NearKm                     float64
}

// Import is what a fetch found, before anything is committed.
type Import struct {
	// URL is the site, or the file's name; Kind is corescope, beacon or file.
	URL, Kind         string
	Records           int
	Nodes             int
	SkippedNoPosition int
	SkippedOutside    int
	Uncertain         int
	Participants      int
	// NoiseReported is how many report the noise where they stand.
	NoiseReported  int
	TypicalNoiseDB float64
	// UnnamedRegions is how many messages in the traffic read carry a region
	// that nobody has named.
	UnnamedRegions int
}

// Observed is one reception on the real network.
type Observed struct {
	At       time.Time
	Receiver string
	Origin   string
	// Transmitter is who put this copy on the air - the RF endpoint the SNR
	// belongs to, whatever the hop count.
	Transmitter string
	HopCount    int
	HasSNR      bool
	SNRdB       float64
	PacketID    string
}

// Residuals is the model measured against those receptions.
//
// A bias and a spread rather than a verdict: "3 dB optimistic on this network"
// is something somebody can correct for, and "validation failed" is not.
type Residuals struct {
	Matched   int
	Unmatched int
	// Why the unmatched failed, separately: an observation naming a node this
	// scenario does not have is a scope problem, one whose pair has no
	// measured link is a warm-up problem, and the sum of the two looking like
	// one number is how a matching failure stayed undiagnosed.
	OffScenario int
	NoLink      int
	// Censored counts matched pairs whose prediction sits past the modem's
	// reporting ceiling: they say "at least this optimistic", which is a
	// bound, not a number, so they are counted here and left out of the fit.
	Censored int
	MedianDB float64
	IQRdB    float64
	// Check is which links work, for real and here. Nil when the source does
	// not say who missed what.
	Check *LinkCheck
}

// LinkCheck is the model's yes or no on each link beside the real one, from
// how much of what a node sent each observer heard and missed.
type LinkCheck struct {
	// Works, Never and Marginal count the real links by how much was heard.
	// Right is how many that work the model says work.
	Works, Never, Marginal, Right int
	// MissedCount work and the model says not; InventedCount do not and it
	// says so. The lists are the worst few of each.
	MissedCount, InventedCount int
	Missed, Invented           []CheckedLink
	// EvenLossDB is the excess loss that would get as many wrong each way.
	EvenLossDB float64
	HasEven    bool
}

// CheckedLink is one direction of one link. Listed is false where the model
// has it too weak to list, and MarginDB then means nothing.
type CheckedLink struct {
	From, To    string
	Sent, Heard int
	MarginDB    float64
	Listed      bool
}

// BudgetTerm is one line of a link budget: a named quantity in decibels and
// whether it adds or takes away.
//
// Carried as terms rather than as a total because the total is the one thing
// somebody can already read off the map. What a budget panel is for is which
// term is the reason.
type BudgetTerm struct {
	Name string
	DB   float64
}

// Budget is one direction of one link, broken down.
type Budget struct {
	From, To string
	Terms    []BudgetTerm
	// MarginDB is the running total after every term, and is what the map
	// draws. Kept so the panel and the map cannot disagree by rounding.
	MarginDB float64
}

// Score is one node's counters.
type Score struct {
	Name           string
	Sent           int
	Heard          int
	AirtimeMs      float64
	DutyCyclePct   float64
	UniqueDelivery int
	RedundantRelay int
}

// Build is one firmware image on this machine.
//
// What is in the cache is the only thing that decides what a node can run: a
// build that failed to download and one in daily use look identical from
// anywhere else.
type Build struct {
	Native  bool
	Version string
	Role    string
	Board   string
	Bytes   int64
	Path    string
}

// ResourceRow is one thing the application downloads at runtime, as the panel
// and the verbs see it.
//
// Estimated says whether Bytes was measured or guessed, because a guess
// presented as a survey is exactly what a page about disk usage must not do.
// Auto is whether the application may fetch it without being asked - not the
// same question as whether it is present, which is State.
type ResourceRow struct {
	Kind      string
	Name      string
	Version   string
	Path      string
	Bytes     int64
	Estimated bool
	State     string
	// Outdated is a copy here of another release than Version; Installed is
	// that release, or empty when nobody noted it.
	Outdated  bool
	Installed string
	Why       string
	Auto      bool
	Fetchable bool
	// HowTo is how to obtain this when the panel cannot, so a row that is
	// not a button is still an answer.
	HowTo string
	// HowToPanel is the panel that can get it, for a row that cannot.
	HowToPanel string
	Licensed   bool
}

// LicenceText is one resource's terms, and which resource they belong to.
//
// Kind and Name as well as the text, because the panel shows them against the
// row that asked: terms displayed under the wrong resource are worse than no
// terms at all.
type LicenceText struct {
	Kind, Name, Version, Text string
}

// BoardCapabilityCell is one board's one capability: "untested", "passed",
// "failed" or "n/a", with Detail carrying the reason for anything that is
// not a plain pass.
type BoardCapabilityCell struct {
	Capability string
	State      string
	Detail     string
}

// BoardRow is one board's whole line in the capability matrix.
type BoardRow struct {
	Board      string
	Version    string
	Cells      []BoardCapabilityCell
	Stale      bool
	MeasuredAt string
}

// Feed is the live feed from a deployment: pulled once an hour while it is
// followed, each pull compared with the model as it lands.
type Feed struct {
	URL       string
	Following bool
	// Last is when the last pull landed and Next when the next one starts,
	// zero when none is due.
	Last, Next time.Time
	// History is what each pull found, oldest first, the last day of them.
	History []FeedPoint
}

// FeedPoint is one pull: how many receptions matched a link, and by how
// much the model was off, as the residuals' median.
type FeedPoint struct {
	At       time.Time
	Matched  int
	MedianDB float64
}

// copy is the feed with its own history, so a snapshot does not share the
// slice the store goes on appending to.
func (f Feed) copy() Feed {
	f.History = append([]FeedPoint(nil), f.History...)
	return f
}

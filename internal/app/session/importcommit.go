// Bringing a real network in, and working out what it holds.
//
// The Gio build could describe an import and nothing else: it counted what a
// deployment had and then dropped it on the floor. The order below matters and
// every step in it has been skipped at least once, with the failure looking
// like bad RF rather than a missing step - which is why they are separate
// verbs rather than one button.
package session

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/world/provider"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// importState is what has been fetched but not yet applied.
type importState struct {
	url      string
	records  []provider.NodeRecord
	imported []scenario.Node
	packets  []provider.PacketRecord
	inferred map[string]*provider.Inferred
}

// inferReading is how the reading goroutine hands its work back to the store:
// the packets it read and the matcher that names their regions, both prepared
// off the store thread because one is a large read and the other a network
// call. A matcher of nil is honest - the regions stay unnamed rather than
// guessed - but the CoreScope path always supplies one.
type inferReading struct {
	packets []provider.PacketRecord
	matcher provider.RegionMatcher
}

func registerImport(st *state.Store, s *Sim) {
	st.Handle("import.set_source", func(w *state.World, p any) (any, error) {
		url, _ := stringField(p, "url")
		if url == "" {
			return nil, fmt.Errorf("import.set_source needs a url")
		}
		// A trailing slash is what anybody pastes from a browser, and the
		// provider joins paths with a bare "/", so it asks for
		// //api/receptions and gets the site's HTML back. Trimmed here rather
		// than in the provider, because this is where a person's typing
		// arrives.
		url = strings.TrimRight(url, "/")
		if s.imp == nil {
			s.imp = &importState{}
		}
		s.imp.url = url
		w.Say("import source: " + url)
		return map[string]any{"url": url}, nil
	})

	st.Handle("import.fetch", func(w *state.World, p any) (any, error) {
		url, _ := stringField(p, "url")
		if s.imp == nil {
			s.imp = &importState{}
		}
		if url != "" {
			s.imp.url = url
		}
		if s.imp.url == "" {
			return nil, fmt.Errorf("no import source set")
		}
		cs := &provider.CoreScope{BaseURL: s.imp.url}
		records, err := cs.Nodes(context.Background())
		if err != nil {
			return nil, err
		}
		res, err := scenario.Import(records, importOptions(s, float64(w.MarginKm)))
		if err != nil {
			return nil, err
		}
		s.imp.records = records
		s.imp.imported = s.imp.imported[:0]
		for _, im := range res.Nodes {
			s.imp.imported = append(s.imp.imported, im.Node)
		}
		w.Import = &state.Import{
			URL: s.imp.url, Records: len(records), Nodes: len(res.Nodes),
			SkippedNoPosition: res.SkippedNoPosition,
			SkippedOutside:    res.SkippedOutside,
			Uncertain:         res.Uncertain, Participants: res.Participants,
		}
		w.Say(fmt.Sprintf("fetched %d nodes, %d usable", len(records), len(res.Nodes)))
		return map[string]any{
			"records": len(records), "nodes": len(res.Nodes),
			"skipped_no_position": res.SkippedNoPosition,
			"uncertain":           res.Uncertain,
		}, nil
	})

	st.Handle("import.commit", func(w *state.World, p any) (any, error) {
		if s.imp == nil || len(s.imp.imported) == 0 {
			return nil, fmt.Errorf("nothing fetched to commit")
		}
		strategy, _ := stringField(p, "strategy")
		if strategy == "" {
			strategy = "replace-all"
		}
		var nodes []scenario.Node
		switch strategy {
		case "replace-all":
			nodes = append(nodes, s.imp.imported...)
		case "add":
			nodes = append(nodes, s.nodes...)
			have := map[string]bool{}
			for _, n := range s.nodes {
				have[n.Name] = true
			}
			for _, n := range s.imp.imported {
				if !have[n.Name] {
					nodes = append(nodes, n)
				}
			}
		default:
			return nil, fmt.Errorf("no strategy %q; there is replace-all and add", strategy)
		}
		// Before the build, so the engine is made from nodes that name a
		// version rather than from nodes that do not.
		if n := pinLatestBuilds(nodes); n > 0 {
			w.Say(fmt.Sprintf(
				"pinned %d imported node(s) to the newest build on this machine; "+
					"change it in the Firmware panel", n))
		}
		s.buildSeeded(nodes, 869.618, s.seed)
		w.Nodes = stateNodes(nodes)
		// Links as a job, not here.
		//
		// Every pair is a path loss over real terrain: 676 imported nodes is
		// 228,000 of them, which is minutes. Computing that inside the handler
		// blocks the store goroutine, so nothing draws and no other verb is
		// answered - and from outside a commit that takes four minutes and a
		// commit that hung are the same thing.
		w.Links = nil
		s.warm(st, len(nodes))
		w.Say(fmt.Sprintf("committed %d nodes (%s); measuring links", len(nodes), strategy))
		return map[string]any{"nodes": len(nodes), "strategy": strategy}, nil
	})

	st.Handle("infer.run", func(w *state.World, p any) (any, error) {
		if s.imp == nil || s.imp.url == "" {
			return nil, fmt.Errorf("no import source set")
		}
		hours := 168.0
		if v, ok := numField(p, "hours"); ok && v > 0 {
			hours = v
		}
		id := "infer"
		w.Jobs = append(w.Jobs, state.Job{ID: id, What: "reading traffic", Total: 1})
		url := s.imp.url
		// The window is what the caller asked for, and until recently it was
		// accepted, echoed back and then dropped: every import read the most
		// recent 40,000 packets whatever it said. On ScotMesh that is under two
		// days, so a week's worth of regions came back missing the quiet ones and
		// the answer looked like a mesh that had gone silent rather than a
		// truncated read.
		since := time.Now().Add(-time.Duration(hours * float64(time.Hour)))
		go func() {
			cs := &provider.CoreScope{BaseURL: url}
			progress := func(n int) {
				_, _ = st.Do(context.Background(), "infer.progress", n)
			}
			packets, err := cs.PacketsSince(context.Background(), since, progress)
			if err != nil {
				_, _ = st.Do(context.Background(), "import.failed", err.Error())
				return
			}
			// Name the regions, not merely detect that traffic was scoped: the
			// candidates are the regions CoreScope has seen, and a transport
			// code checked against a candidate's key turns "relays something
			// scoped" into "relays #ioi". Without this a whole import comes back
			// with every node region-less, which still relays every unscoped
			// flood and drops every scoped one without a word - the silence
			// the shipped fixtures were missing.
			// Fetched here, off the store thread, because it is a network call;
			// best-effort, since an unnamed region is still honestly reported as
			// scoped rather than guessed.
			var matcher provider.RegionMatcher
			if names, rerr := cs.Regions(context.Background()); rerr == nil && len(names) > 0 {
				matcher = provider.NewNamedRegions(names)
			}
			_, _ = st.Do(context.Background(), "infer.result",
				inferReading{packets: packets, matcher: matcher})
		}()
		return map[string]any{"reading": true, "hours": hours}, nil
	})

	st.HandleInternal("infer.progress", func(w *state.World, p any) (any, error) {
		n, ok := p.(int)
		if !ok {
			return nil, wrongCallback("infer.progress")
		}
		for i := range w.Jobs {
			if w.Jobs[i].ID == "infer" {
				// No denominator: the walk ends on a timestamp rather than a
				// count, so a percentage here would be invented.
				w.Jobs[i].Done = n
				w.Jobs[i].What = fmt.Sprintf("reading traffic, %d packets", n)
			}
		}
		return nil, nil
	})

	// infer.result is how the reading goroutine hands its packets back. It was
	// reachable from the socket like every other verb, and from out there it
	// arrived with no packets: the version that ignored that replaced a
	// completed inference with an empty one, so a mesh that had just been
	// imported correctly went silent and nothing said why. The socket refuses
	// it now; the check stays, for a caller in here that gets it wrong.
	st.HandleInternal("infer.result", func(w *state.World, p any) (any, error) {
		r, ok := p.(inferReading)
		if !ok {
			return nil, badParams("infer.result is the reader's own callback; " +
				"use infer.run to start a read")
		}
		if s.imp == nil {
			s.imp = &importState{}
		}
		s.imp.packets = r.packets
		s.imp.inferred = provider.InferFromPackets(r.packets, r.matcher)
		holders := map[string]int{}
		for _, in := range s.imp.inferred {
			for _, rn := range in.Regions {
				holders[rn]++
			}
		}
		w.Jobs = finishJob(w.Jobs, "infer")
		w.Say(fmt.Sprintf("read %d packets, %d nodes seen", len(r.packets), len(s.imp.inferred)))
		return map[string]any{
			"packets": len(r.packets), "nodes": len(s.imp.inferred),
			"regions": holders,
		}, nil
	})

	st.Handle("infer.apply", func(w *state.World, _ any) (any, error) {
		if s.imp == nil || len(s.imp.inferred) == 0 {
			return nil, fmt.Errorf("nothing inferred yet")
		}
		// A packet names the nodes on its path by public key - that is what
		// CoreScope's resolved_path carries - so the inference is keyed by key,
		// not by the display name. Match on the key an imported node kept from
		// the feed, and fall back to the name for anything placed by hand or a
		// feed that resolved a name. Matching on name alone credited almost
		// nobody: a whole import came back with a handful of regions where the
		// traffic proved hundreds.
		find := func(name, key string) (*provider.Inferred, bool) {
			if key != "" {
				if in, ok := s.imp.inferred[key]; ok && len(in.Regions) > 0 {
					return in, true
				}
			}
			if in, ok := s.imp.inferred[name]; ok && len(in.Regions) > 0 {
				return in, true
			}
			return nil, false
		}
		// One walk, so the match is made once. The snapshot used to be walked
		// separately and matched on the display name alone, because the row
		// carries no key - which is the same fault the key match was written to
		// cure, left in place on the side a person actually looks at: the verb
		// answered 44 and the map coloured 4. The key belongs to the scenario
		// node, so the row is found from it rather than asked to know its own.
		live := 0
		n := s.updateNodes(w, func(n *scenario.Node, row *state.Node) bool {
			in, ok := find(n.Name, n.PublicKey)
			if !ok {
				return false
			}
			old := n.Regions
			n.Regions = append([]string(nil), in.Regions...)
			if in.DefaultScope != "" {
				n.DefaultScope = in.DefaultScope
			}
			if row != nil {
				row.Regions = append([]string(nil), n.Regions...)
				// The scope as well as the regions. The map draws what a node
				// originates under, and leaving it behind made a node that had
				// just been given a scope read as sending unscoped.
				row.DefaultScope = n.DefaultScope
			}
			// And the running node, not only the model: applied after
			// firmware.start, the regions reached the scenario and the map and
			// the node relayed under what it booted with. Usually apply runs
			// before start and there is nothing up to reach.
			if s.ApplyRegionsLive(n.Name, old, *n) {
				live++
			}
			return true
		})
		say := fmt.Sprintf("applied regions to %d nodes", n)
		if live > 0 {
			say += fmt.Sprintf(", %d already running and re-provisioned", live)
		}
		w.Say(say)
		return map[string]any{"applied": n, "live": live}, nil
	})
}

func importOptions(s *Sim, marginKm float64) scenario.ImportOptions {
	o := scenario.ImportOptions{
		DefaultBoard: "RAK_4631",
		Radio: scenario.RadioConfig{
			CentreHz: 869.618e6, BandwidthHz: 62.5e3,
			SpreadFactor: 8, CodingRate: 4,
		},
		MaxUncertaintyKm: 1,
	}
	// The study area, if one has been accepted, applied here rather than
	// afterwards.
	//
	// The importer has taken a Region since it was written and workbench1
	// passed one; this stopped passing it, so a national feed imported whole
	// and the only way to narrow it was to commit all of it and prune. That
	// is not the same cost: committing 454 nodes measures every pair against
	// the terrain and the buildings - tens of thousands of link profiles -
	// and then throws most of the answer away. Applied at the import, the
	// work is only ever done for the nodes that were wanted.
	o.Region = s.importRegion(marginKm)
	return o
}

// importRegion is the accepted study area as the importer wants it, or nil
// when none has been accepted and every node should come in.
func (s *Sim) importRegion(marginKm float64) *scenario.Region {
	if len(s.areas) == 0 {
		return nil
	}
	if marginKm <= 0 {
		marginKm = scenario.DefaultMarginKm
	}
	// Participates, not Contains: a repeater just outside the border still
	// relays to and interferes with the nodes inside, and dropping it makes
	// the mesh behave better than reality. Those arrive as participants.
	return &scenario.Region{Boundaries: s.areas, MarginKm: marginKm}
}

// stateNodes is the interface's view of a scenario: the only way a scenario
// node becomes a world node.
//
// There were two, and what they disagreed about was invisible. The fixture and
// checkpoint path set no Hardware and no card fields, so every node opened from
// a project reported an empty board over the socket and no card slot at all
// until somebody happened to touch its firmware; this one set no TrueRF, so a
// hybrid receiver imported from a feed took calculated verdicts. Each builder
// was exercised by its own tests and each passed. The first node is selected,
// matching the interface's rule that opening a network puts the cursor on
// something.
func stateNodes(nodes []scenario.Node) []state.Node {
	need := buildsNeedingCards()
	out := make([]state.Node, 0, len(nodes))
	for i, n := range nodes {
		slot := boardHasCardSlot(n.Board)
		required := need[n.Firmware.Board+"\x00"+n.Firmware.Version] && slot
		build := n.Firmware.Version
		if n.Firmware.Blank {
			build = "what was flashed onto it"
		}
		out = append(out, state.Node{
			CardSlot: slot, CardRequired: required,
			CardFitted: n.HasCard(slot, required), CardFile: cardFileFor(n),
			CardShared: n.CardFile != "",
			Name:       n.Name, Kind: string(n.Kind),
			Lat: n.Position.Lat, Lon: n.Position.Lon,
			HeightM: n.HeightAGLm, TxDBm: n.TxPowerDBm,
			Regions: n.Regions, DefaultScope: n.DefaultScope,
			Firmware: build, Board: n.Firmware.Board,
			Hardware: n.Board,
			TrueRF:   n.TrueRF,
			Selected: i == 0,
			// The antenna as well as everything else. This converter serves
			// import, placement and the bulk verbs, and left without them a
			// network that had just been imported drew no pattern and offered
			// no antenna to edit, while the same network loaded from a fixture
			// did both.
			Pattern: patternOf(n),
			Antenna: antennaOf(n),
		})
	}
	return out
}

func finishJob(jobs []state.Job, id string) []state.Job {
	for i := range jobs {
		if jobs[i].ID == id {
			jobs[i].Finished, jobs[i].Done = true, jobs[i].Total
		}
	}
	return jobs
}

var (
	_ = sort.Strings
	_ = strings.TrimSpace
	_ = time.Now
)

// pinLatestBuilds gives every imported node the newest native build installed
// for the role its kind runs.
//
// An import carries no firmware version - a deployment's feed says what a node
// is and where it stands, not which MeshCore it should be simulated with - and
// nothing filled the gap. So a committed import left every node with an empty
// version, started them anyway through the override path where the version is
// never consulted, counted all of them as running, and produced no traffic at
// all: 562 nodes, two simulated minutes, zero events.
//
// The newest meshcore-native release rather than a fixed tag, whether or not
// it is on this disk yet: the start gate offers the download, as it does for
// any node whose build is missing. Offline, or before the release list has
// ever been read, it falls back to the newest build that is on disk. A node
// that already names a version keeps it, so an "add" onto a scenario somebody
// has pinned by hand is untouched.
//
// Silent where the cache is empty. The start gate is the place that says "no
// firmware for N of M nodes", it names them, and it is a better sentence than
// anything this could say from here.
func pinLatestBuilds(nodes []scenario.Node) int {
	latest := latestNativeByRole()
	for role, v := range newestPublishedNative() {
		latest[role] = v
	}
	return pinFrom(nodes, latest)
}

// nativeReleases is one catalogue for the session's lifetime, so its list is
// read once every few minutes rather than once an import.
var nativeReleases = &firmware.NativeCatalogue{CacheDir: firmware.DefaultCacheDir()}

// newestPublishedNative is the newest meshcore-native release of each role,
// or nothing when the list cannot be read within two seconds.
func newestPublishedNative() map[string]string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	imgs, err := nativeReleases.List(ctx)
	if err != nil {
		return nil
	}
	return firmware.NewestOfficial(imgs)
}

// pinFrom is the decision on its own, so it can be tested without a cache.
func pinFrom(nodes []scenario.Node, latest map[string]string) int {
	if len(latest) == 0 {
		return 0
	}
	pinned := 0
	for i := range nodes {
		if !nodes[i].Kind.RunsFirmware() || nodes[i].Firmware.Version != "" {
			continue
		}
		role := nodes[i].Firmware.Role
		if role == "" {
			role = nodes[i].Kind.Application()
		}
		v, ok := latest[string(role)]
		if !ok {
			continue
		}
		nodes[i].Firmware.Role = role
		nodes[i].Firmware.Version = v
		pinned++
	}
	return pinned
}

// latestNativeByRole is the newest installed host build per role.
//
// Newest by the binary's own modification time, which is literally "the
// newest build on this machine". Version order will not do: ListInstalled
// sorts by the version string, and repeater-v1.17.1 sorts before
// repeater-v1.9.0, so with both installed a string order pinned v1.9 and
// called it the latest - and a local build, which sorts before every tag,
// could never be the newest even when it was built this morning. Board images
// are skipped: an imported node has no hardware named for it, and a board
// image only means anything alongside the board it was built for.
func latestNativeByRole() map[string]string {
	installed := firmware.ListInstalled(firmware.DefaultCacheDir())
	return newestByRole(installed, func(b firmware.Installed) time.Time {
		fi, err := os.Stat(b.Path)
		if err != nil {
			return time.Time{}
		}
		return fi.ModTime()
	})
}

// newestByRole is the decision on its own, with the clock injected, so it can
// be tested without a firmware cache on disk.
func newestByRole(installed []firmware.Installed,
	builtAt func(firmware.Installed) time.Time) map[string]string {
	out := map[string]string{}
	when := map[string]time.Time{}
	for _, b := range installed {
		if !b.Native || b.Role == "" || b.Version == "" {
			continue
		}
		at := builtAt(b)
		if seen, ok := when[b.Role]; ok && !at.After(seen) {
			continue
		}
		when[b.Role] = at
		out[b.Role] = b.Version
	}
	return out
}

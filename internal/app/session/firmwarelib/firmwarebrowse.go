package firmwarelib

import (
	"io/fs"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
	"github.com/MeshBench/meshbench/internal/firmware/linuxvm"
	"github.com/MeshBench/meshbench/internal/firmware/sources"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// browseRow is one chosen file as the import table shows it: what the file
// says it is, what it would be imported as, whether it runs there and why
// not, and the nodes on the bench it fits.
type browseRow struct {
	Path   string             `json:"path"`
	File   string             `json:"file"`
	Facts  emulated.FileFacts `json:"facts"`
	Board  string             `json:"board"`
	Boards []string           `json:"boards"`
	Role   string             `json:"role"`
	Label  string             `json:"label"`
	Runs   bool               `json:"runs"`
	Why    string             `json:"why,omitempty"`
	Nodes  []string           `json:"nodes"`
	// Taken is the nodes this file fits that a file before it in the same
	// table already goes to, each with that file: a node runs one build, so
	// the first in the table has it, rather than whichever was imported last.
	Taken map[string]string `json:"taken,omitempty"`
}

// claim gives the row the nodes no earlier row has, and records the rest.
func (r *browseRow) claim(claimed map[string]string) {
	free := r.Nodes[:0]
	for _, n := range r.Nodes {
		if by, ok := claimed[n]; ok {
			if r.Taken == nil {
				r.Taken = map[string]string{}
			}
			r.Taken[n] = by
			continue
		}
		claimed[n] = r.File
		free = append(free, n)
	}
	r.Nodes = free
}

// browseItem is a file and what somebody chose for it, each field optional.
// skip marks a file left out of the import, which is still read but claims
// no node.
type browseItem struct {
	path, board, role, label string
	skip                     bool
}

// maxBrowse is the most files one folder adds, so a folder chosen by mistake
// - a home directory - answers with a table rather than a hang.
const maxBrowse = 200

// browseExts are the forms a build arrives in. A file with none is read too,
// because a build for a computer usually has no extension at all.
var browseExts = map[string]bool{".uf2": true, ".bin": true, ".hex": true, ".elf": true, ".zip": true, ".exe": true, "": true}

func registerFirmwareBrowse(st *state.Store, s *session.Sim) {
	st.Handle("firmware.inspect", func(_ *state.World, p any) (any, error) {
		items, err := browseItems(p)
		if err != nil {
			return nil, err
		}
		rows := make([]browseRow, 0, len(items))
		claimed := map[string]string{}
		for _, it := range items {
			r := inspectRow(s.Nodes(), it)
			if !it.skip {
				r.claim(claimed)
			}
			rows = append(rows, r)
		}
		return map[string]any{"rows": rows, "count": len(rows)}, nil
	})
	registerFirmwareImportMany(st)
}

// browseItems reads paths (files or folders) and items (a file with what was
// chosen for it), folders opened into the build files inside them.
func browseItems(p any) ([]browseItem, error) {
	m, _ := p.(map[string]any)
	var out []browseItem
	paths, _ := m["paths"].([]any)
	for _, v := range paths {
		if s, ok := v.(string); ok && s != "" {
			out = append(out, expand(s)...)
		}
	}
	list, _ := m["items"].([]any)
	for _, v := range list {
		im, _ := v.(map[string]any)
		path, _ := im["path"].(string)
		if path == "" {
			return nil, session.BadParams("firmware.inspect: every item needs a path")
		}
		it := browseItem{path: path}
		it.board, _ = im["board"].(string)
		it.role, _ = im["role"].(string)
		it.label, _ = im["label"].(string)
		it.skip, _ = im["skip"].(bool)
		out = append(out, it)
	}
	if len(out) == 0 {
		return nil, session.BadParams("firmware.inspect needs paths (files or folders) or items, and found no build files in them")
	}
	return out, nil
}

// expand is a file as itself, or a folder as the build files under it, to
// the same depth the folder source reads.
func expand(path string) []browseItem {
	var out []browseItem
	_ = filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil || len(out) >= maxBrowse {
			return nil //nolint:nilerr // an unreadable corner is skipped, not the whole folder
		}
		if d.IsDir() {
			if rel, _ := filepath.Rel(path, p); strings.Count(rel, string(filepath.Separator)) >= 5 ||
				(p != path && strings.HasPrefix(d.Name(), ".") && d.Name() != ".pio") {
				return filepath.SkipDir
			}
			return nil
		}
		if p != path && emulated.IsESPPart(p) {
			return nil // part of the build beside it
		}
		if p == path || browseExts[strings.ToLower(filepath.Ext(p))] {
			out = append(out, browseItem{path: p})
		}
		return nil
	})
	return out
}

func inspectRow(nodes []scenario.Node, it browseItem) browseRow {
	f := emulated.InspectFile(it.path)
	r := browseRow{Path: it.path, File: filepath.Base(it.path), Facts: f, Nodes: []string{}}
	named, _ := sources.NameOf(strings.TrimSuffix(it.path, filepath.Ext(it.path)) + ".bin")
	r.Boards = boardsFor(f)
	r.Board = it.board
	if r.Board == "" && !f.Host {
		r.Board = guessBoard(f, sources.Device(named.Board), r.Boards, nodes)
	}
	r.Role = firmware.CanonicalRole(it.role)
	if r.Role == "" {
		r.Role = named.Role
	}
	if r.Role == "" {
		r.Role = onlyRole(nodes, r.Board, f.Host)
	}
	r.Label = it.label
	if r.Label == "" {
		r.Label = named.Version
	}
	if r.Label == "" && named.Board != "" && sources.NamedByEnvironment(r.File) {
		r.Label = "local" // named by the environment it was built in, which is its board and role
	}
	if r.Label == "" {
		r.Label = strings.TrimSuffix(r.File, filepath.Ext(r.File))
	}
	r.Why = whyNot(f, r.Board, r.Role)
	r.Runs = r.Why == ""
	if r.Runs {
		r.Nodes = fits(nodes, r.Board, r.Role, f.Host)
	}
	return r
}

// boardsFor is every emulated board the file starts on.
func boardsFor(f emulated.FileFacts) []string {
	ok, _ := board.EmulatableBoards()
	out := []string{}
	for _, b := range ok {
		if !f.Host && f.WhyNotOn(b.MCU) == "" {
			out = append(out, b.Name)
		}
	}
	sort.Strings(out)
	return out
}

// guessBoard is the board a file is most likely for: the one its name says,
// else the board most of the bench's nodes of its kind are, else the only
// one it can be. A guess is shown and can be changed; it is never "" where a
// board fits.
func guessBoard(f emulated.FileFacts, named string, boards []string, nodes []scenario.Node) string {
	if named != "" {
		return named
	}
	count := map[string]int{}
	best := ""
	for _, n := range nodes {
		for _, b := range boards {
			if n.Board == b {
				count[b]++
				if count[b] > count[best] {
					best = b
				}
			}
		}
	}
	if best == "" && len(boards) > 0 {
		best = boards[0]
	}
	return best
}

// onlyRole is the application every node on that board runs, where they all
// run the same one, so a file whose name says nothing takes the obvious role.
func onlyRole(nodes []scenario.Node, b string, host bool) string {
	role := ""
	for _, n := range nodes {
		if !onBoard(n, b, host) {
			continue
		}
		if r := session.NodeRole(n); role == "" {
			role = r
		} else if r != role {
			return ""
		}
	}
	return role
}

func onBoard(n scenario.Node, b string, host bool) bool {
	if host {
		return n.Firmware.Board == ""
	}
	return b != "" && (n.Board == b || n.Firmware.Board == b)
}

func fits(nodes []scenario.Node, b, role string, host bool) []string {
	out := []string{}
	for _, n := range nodes {
		if onBoard(n, b, host) && session.NodeRole(n) == role {
			out = append(out, n.Name)
		}
	}
	return out
}

// whyNot is why the file will not run as chosen, or "".
func whyNot(f emulated.FileFacts, b, role string) string {
	switch {
	case f.Host:
		if why := hostWhyNot(f, runtime.GOOS, runtime.GOARCH, linuxvm.Wanted()); why != "" {
			return why
		}
	case b == "":
		if f.Format == "unknown" || f.Format == "zip" {
			return f.WhyNotOn("")
		}
		return whyNoBoard(f)
	default:
		p, err := board.BoardByName(b)
		if err != nil {
			return "MeshBench has no profile for " + b
		}
		if why := f.WhyNotOn(p.MCU); why != "" {
			return why
		}
	}
	if role == "" {
		return "choose the application it is: repeater, companion, room server or sensor"
	}
	return ""
}

// hostWhyNot is why a program for a computer will not run on this one, a
// computer of the system and processor given. Where the Linux VM runs Linux
// programs, vm, it is the VM's processor that counts and not the computer's.
func hostWhyNot(f emulated.FileFacts, goos, goarch string, vm bool) string {
	system := map[string]string{"linux": "Linux", "windows": "Windows", "darwin": "macOS"}
	arch := map[string]string{"amd64": "x86-64", "arm64": "arm64"}[goarch]
	switch {
	case f.OS == "linux" && vm:
		if f.Chip != "x86-64" {
			return "built for " + f.Chip + ", and the Linux virtual machine that runs Linux programs is x86-64"
		}
	case f.OS != goos:
		return "a program for " + system[f.OS] + ", and this computer runs " + system[goos]
	case f.Chip != arch && f.Chip != "universal":
		return "built for " + f.Chip + ", and this computer is " + arch
	}
	return ""
}

// whyNoBoard is why no emulated board takes a file: the reason a board with
// its chip gives, where there is one, which is the part worth fixing.
func whyNoBoard(f emulated.FileFacts) string {
	ok, _ := board.EmulatableBoards()
	for _, b := range ok {
		if b.MCU == f.Chip {
			return f.WhyNotOn(b.MCU)
		}
	}
	return "no board MeshBench emulates takes it: " + f.What
}

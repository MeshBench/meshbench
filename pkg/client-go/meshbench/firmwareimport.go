package meshbench

import (
	"context"
)

// Import takes a build from a path - the one way a locally built image gets
// into the library.
//
// label is what the library will know it by and what a node pins. Left empty
// it is a timestamp, so importing twice gives two builds rather than one that
// quietly replaced the other - which matters the moment you want to put the
// new one on a node and delete the old.
func (f Firmware) Import(ctx context.Context, path string, role Role, board Board,
	label string) (Build, error) {
	p := map[string]any{"path": path, "role": role}
	if board != "" {
		p["board"] = board
	}
	if label != "" {
		p["label"] = label
	}
	var out Build
	return out, f.w.CallInto(ctx, "firmware.import", p, &out)
}

// FileRow is one file as Inspect reads it: what it is, what it would be
// imported as, whether it runs there and why not, and the nodes it fits.
type FileRow struct {
	Path   string         `json:"path"`
	File   string         `json:"file"`
	Facts  map[string]any `json:"facts"`
	Board  string         `json:"board"`
	Boards []string       `json:"boards"`
	Role   string         `json:"role"`
	Label  string         `json:"label"`
	Runs   bool           `json:"runs"`
	Why    string         `json:"why"`
	Nodes  []string       `json:"nodes"`
}

// Inspect says what each file or folder of builds is, importing nothing: the
// dry run behind ImportMany.
func (f Firmware) Inspect(ctx context.Context, paths ...string) ([]FileRow, error) {
	var out struct {
		Rows []FileRow `json:"rows"`
	}
	err := f.w.CallInto(ctx, "firmware.inspect", map[string]any{"paths": paths}, &out)
	return out.Rows, err
}

// ImportItem is one file for ImportMany; what is left empty is answered as
// Inspect answers it.
type ImportItem struct {
	Path  string `json:"path"`
	Board string `json:"board,omitempty"`
	Role  string `json:"role,omitempty"`
	Label string `json:"label,omitempty"`
}

// Imported is one file's outcome from ImportMany.
type Imported struct {
	File    string   `json:"file"`
	Version string   `json:"version"`
	Board   string   `json:"board"`
	Role    string   `json:"role"`
	Why     string   `json:"why"`
	Pinned  []string `json:"pinned"`
}

// ImportMany imports several builds at once. pin puts each on the nodes it
// fits, and apply restarts the running ones on it now.
func (f Firmware) ImportMany(ctx context.Context, items []ImportItem, pin, apply bool) ([]Imported, error) {
	var out struct {
		Rows []Imported `json:"rows"`
	}
	err := f.w.CallInto(ctx, "firmware.import_many",
		map[string]any{"items": items, "pin": pin, "apply": apply}, &out)
	return out.Rows, err
}

// Watch takes a build again whenever the file it was imported from changes,
// and restarts the nodes running it; on false stops.
func (f Firmware) Watch(ctx context.Context, version string, board Board, on bool) error {
	return f.w.CallInto(ctx, "firmware.watch",
		map[string]any{"version": version, "board": board, "on": on}, nil)
}

// Watched is a build being watched and the file it is taken from.
type Watched struct {
	Version   string `json:"version"`
	Role      string `json:"role"`
	Board     string `json:"board"`
	Source    string `json:"source"`
	SourceSum string `json:"source_sum"`
}

// Watching lists the builds being watched.
func (f Firmware) Watching(ctx context.Context) ([]Watched, error) {
	var out struct {
		Builds []Watched `json:"builds"`
	}
	err := f.w.CallInto(ctx, "firmware.watching", map[string]any{}, &out)
	return out.Builds, err
}

// Reload takes a build again from its file now, and answers the running nodes
// it restarted.
func (f Firmware) Reload(ctx context.Context, version string, board Board) ([]string, error) {
	var out struct {
		Restarted []string `json:"restarted"`
	}
	err := f.w.CallInto(ctx, "firmware.reload", map[string]any{"version": version, "board": board}, &out)
	return out.Restarted, err
}

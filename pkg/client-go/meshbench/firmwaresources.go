package meshbench

import (
	"context"
	"maps"
)

// The sources a build can come from: MeshCore's own releases, forks, a folder
// of your own builds. GitHub is asked only by CheckSources.

// Sources lists every source and what was last read from each.
func (f Firmware) Sources(ctx context.Context) ([]map[string]any, error) {
	var out struct {
		Sources []map[string]any `json:"sources"`
	}
	return out.Sources, f.w.CallInto(ctx, "firmware.sources", nil, &out)
}

// CheckSources asks GitHub what each source has published, or one source when
// id is given. It returns once the check has started.
func (f Firmware) CheckSources(ctx context.Context, id string) error {
	p := map[string]any{}
	if id != "" {
		p["source"] = id
	}
	return f.w.Do(ctx, "firmware.sources.check", p)
}

// AddSource adds a GitHub owner/name, a web page or a folder, and returns its id.
func (f Firmware) AddSource(ctx context.Context, where, name string) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	return out.ID, f.w.CallInto(ctx, "firmware.source.add", map[string]any{"where": where, "name": name}, &out)
}

// EditSource changes a source: where, name, note or pre (its pre-releases).
// What is left out stays, and reset puts a listed one back as it came.
func (f Firmware) EditSource(ctx context.Context, id string, changes map[string]any) error {
	p := map[string]any{"source": id}
	maps.Copy(p, changes)
	return f.w.Do(ctx, "firmware.source.edit", p)
}

// SourceNames is every name a source publishes under, and the board each is.
func (f Firmware) SourceNames(ctx context.Context, id string) ([]map[string]any, error) {
	var out struct {
		Names []map[string]any `json:"names"`
	}
	err := f.w.CallInto(ctx, "firmware.source.names", map[string]any{"source": id}, &out)
	return out.Names, err
}

// SourceNeeds says what a source's builds for a board need: role and variant
// pick the program, then device, bootloader or card_required.
func (f Firmware) SourceNeeds(ctx context.Context, id, name string, needs map[string]any) error {
	p := map[string]any{"source": id, "name": name}
	maps.Copy(p, needs)
	return f.w.Do(ctx, "firmware.source.needs", p)
}

// RemoveSource takes away a source that was added. A listed one stays.
func (f Firmware) RemoveSource(ctx context.Context, id string) error {
	return f.w.Do(ctx, "firmware.source.remove", map[string]any{"source": id})
}

// SourceBuilds is every build the sources offer for a device ("" for all,
// "this computer" for builds that run here), and role ("" for any). Builds
// only real hardware can run are left out unless flashOnly.
func (f Firmware) SourceBuilds(ctx context.Context, device, role string, flashOnly bool) ([]map[string]any, error) {
	var out struct {
		Builds []map[string]any `json:"builds"`
	}
	p := map[string]any{"device": device, "role": role, "flash_only": flashOnly}
	err := f.w.CallInto(ctx, "firmware.builds", p, &out)
	return out.Builds, err
}

// BuildFilter narrows Devices and Shelf; every part that is set has to hold.
// Variant is how a companion connects or what else its name adds: ble, usb.
type BuildFilter struct {
	Source, Role, Variant string
	OnDisk                bool
}

func (b BuildFilter) params() map[string]any {
	return map[string]any{"source": b.Source, "role": b.Role, "variant": b.Variant, "on_disk": b.OnDisk}
}

// Devices is every device a build exists for, this computer first.
func (f Firmware) Devices(ctx context.Context, by BuildFilter) ([]map[string]any, error) {
	var out struct {
		Devices []map[string]any `json:"devices"`
	}
	err := f.w.CallInto(ctx, "firmware.devices", by.params(), &out)
	return out.Devices, err
}

// Shelf is the builds for a device ("" for all, "this computer" for builds
// that run on it), a line per publisher and program, newest first, published
// and downloaded together.
func (f Firmware) Shelf(ctx context.Context, device string, by BuildFilter) ([]map[string]any, error) {
	var out struct {
		Lines []map[string]any `json:"lines"`
	}
	p := by.params()
	p["device"] = device
	err := f.w.CallInto(ctx, "firmware.shelf", p, &out)
	return out.Lines, err
}

// Fleet is what the network's nodes run, a group per build, with the newer
// release where there is one.
func (f Firmware) Fleet(ctx context.Context) ([]map[string]any, error) {
	var out struct {
		Groups []map[string]any `json:"groups"`
	}
	err := f.w.CallInto(ctx, "firmware.fleet", nil, &out)
	return out.Groups, err
}

// Fetch puts one source's build in the library. It returns once the fetch
// has started: wait on the job. version says which release, where several have
// a file of that name; empty is the newest.
func (f Firmware) Fetch(ctx context.Context, source, file, version string) error {
	return f.w.Do(ctx, "firmware.source.fetch", map[string]any{"source": source, "file": file, "version": version})
}

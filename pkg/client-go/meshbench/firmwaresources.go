package meshbench

import "context"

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

// AddSource adds a GitHub owner/name or a folder, and returns its id.
func (f Firmware) AddSource(ctx context.Context, where, name string) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	return out.ID, f.w.CallInto(ctx, "firmware.source.add", map[string]any{"where": where, "name": name}, &out)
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
	return out.Builds, f.w.CallInto(ctx, "firmware.builds", p, &out)
}

// Fetch puts one source's build in the library. It returns once the fetch
// has started: wait on the job.
func (f Firmware) Fetch(ctx context.Context, source, file string) error {
	return f.w.Do(ctx, "firmware.source.fetch", map[string]any{"source": source, "file": file})
}

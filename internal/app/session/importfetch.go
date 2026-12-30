package session

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/world/provider"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// Where nodes can be brought in from.
const (
	importCoreScope = "corescope"
	importBeacon    = "beacon"
	importFile      = "file"
)

func registerImportFetch(st *state.Store, s *Sim) {
	st.Handle("import.fetch", func(w *state.World, p any) (any, error) {
		url, _ := stringField(p, "url")
		kind, _ := namedField(p, "kind")
		token, _ := namedField(p, "token")
		if s.imp == nil {
			s.imp = &importState{}
		}
		if url != "" {
			at, err := WebAddress(url)
			if err != nil {
				return nil, err
			}
			s.imp.url, s.imp.kind = at, importCoreScope
		}
		if kind != "" {
			s.imp.kind = kind
		}
		if s.imp.url == "" || s.imp.kind == importFile {
			return nil, fmt.Errorf("no import source set")
		}
		var from interface {
			Nodes(context.Context) ([]provider.NodeRecord, error)
		}
		switch s.imp.kind {
		case importCoreScope, "":
			from = &provider.CoreScope{BaseURL: s.imp.url}
		case importBeacon:
			from = &provider.Beacon{BaseURL: s.imp.url, Token: token}
		default:
			return nil, badParams("there is no kind of site called %q; there is corescope and beacon", kind)
		}
		records, err := from.Nodes(context.Background())
		if err != nil {
			return nil, err
		}
		return s.fetched(w, records)
	})

	st.Handle("import.file", func(w *state.World, p any) (any, error) {
		path, _ := stringField(p, "path")
		if path == "" {
			return nil, badParams("import.file needs the path of a CSV, KML, KMZ or GPX file")
		}
		records, err := provider.ReadPositions(path)
		if err != nil {
			return nil, err
		}
		if s.imp == nil {
			s.imp = &importState{}
		}
		s.imp.url, s.imp.kind = filepath.Base(path), importFile
		return s.fetched(w, records)
	})
}

// fetched holds what a source gave until it is committed, and says what
// committing it would bring.
func (s *Sim) fetched(w *state.World, records []provider.NodeRecord) (any, error) {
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
		URL: s.imp.url, Kind: s.imp.kind, Records: len(records), Nodes: len(res.Nodes),
		SkippedNoPosition: res.SkippedNoPosition,
		SkippedOutside:    res.SkippedOutside,
		Uncertain:         res.Uncertain, Participants: res.Participants,
		NoiseReported: res.NoiseReported, TypicalNoiseDB: res.TypicalNoiseDB,
	}
	w.Say(fmt.Sprintf("fetched %d nodes, %d usable", len(records), len(res.Nodes)))
	return map[string]any{
		"records": len(records), "nodes": len(res.Nodes),
		"skipped_no_position": res.SkippedNoPosition,
		"uncertain":           res.Uncertain,
		"noise_reported":      res.NoiseReported,
		"typical_noise_db":    res.TypicalNoiseDB,
	}, nil
}

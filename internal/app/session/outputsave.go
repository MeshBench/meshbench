package session

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/MeshBench/meshbench/internal/app/control"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/diag/plain"
	"github.com/MeshBench/meshbench/internal/firmware"
)

func registerOutputSave(st *state.Store, s *Sim) {
	st.Handle("node.output_save", func(w *state.World, p any) (any, error) {
		name, _ := stringField(p, "node")
		to, _ := namedField(p, "to")
		if name == "" || to == "" {
			return nil, badParams("node.output_save needs a node, and the path to write to")
		}
		source, _ := namedField(p, "source")
		if source == "" {
			source = "serial"
		}
		emulated, err := s.nodeIsEmulated(w, name)
		if err != nil {
			return nil, err
		}
		path, note, err := outputFile(firmware.NodeWorkDir(name), source, emulated)
		if err != nil {
			return nil, err
		}
		if path == "" {
			return nil, control.WithCode(control.Conflict, errors.New(note))
		}
		b, err := os.ReadFile(path)
		if os.IsNotExist(err) || (err == nil && len(bytes.TrimSpace(b)) == 0) {
			return nil, control.WithCode(control.Conflict, fmt.Errorf("%s has printed nothing there to save", name))
		}
		if err != nil {
			return nil, plain.Error(err)
		}
		lines := printableLines(b)
		if err := os.WriteFile(to, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
			return nil, plain.Error(err)
		}
		w.Say(fmt.Sprintf("saved %d lines from %s to %s", len(lines), name, to))
		return map[string]any{"node": name, "source": source, "lines": len(lines), "path": to}, nil
	})
}

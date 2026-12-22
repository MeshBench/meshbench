package session

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// An exported log is read by somebody else: it says which build wrote it, and
// does not carry the person's own folder, which has their name in it.
func TestAnExportedLogSaysItsBuildAndNotWhoseItIs(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	from, to := filepath.Join(home, "a.log"), filepath.Join(home, "b.log")
	if err := os.WriteFile(from, []byte("opened "+filepath.Join(home, "net.json")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := exportLog(from, to); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(to)
	if err != nil {
		t.Fatal(err)
	}
	if s := string(b); !strings.HasPrefix(s, "MeshBench ") || strings.Contains(s, home) || !strings.Contains(s, "opened ~") {
		t.Errorf("exported %q", s)
	}
}

// Reading is not history: a panel left open filled it with its own questions.
func TestReadsStayOutOfTheHistory(t *testing.T) {
	st, ctx := bulkSession(t, "a", "b")
	for _, v := range []string{"warnings.list", "firmware.sources", "experiment.state"} {
		_, _ = st.Do(ctx, v, nil)
	}
	_, _ = st.Do(ctx, "node.antenna", map[string]any{"node": "a"})
	ask(t, st, ctx, "node.rename", map[string]any{"node": "a", "to": "c"})
	_, got := st.Journal()
	if last := got[len(got)-1]; last.Verb != "node.rename" {
		t.Errorf("the last thing done reads %s", last.Verb)
	}
	for _, e := range got {
		if e.Verb == "warnings.list" || e.Verb == "node.antenna" || e.Verb == "experiment.state" {
			t.Errorf("%s was kept as something somebody did", e.Verb)
		}
	}
}

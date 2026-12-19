package firmwarelib

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
)

func TestParseRefReadsBranchesAndPullRequests(t *testing.T) {
	for _, c := range []struct{ repo, ref, refspec, label, url string }{
		{"meshcore-dev/MeshCore", "#4110", "pull/4110/head", "pr4110", "https://github.com/meshcore-dev/MeshCore.git"},
		{"meshcore-dev/MeshCore", "PR 19", "pull/19/head", "pr19", "https://github.com/meshcore-dev/MeshCore.git"},
		{"A13xB0/MeshCore", "feat/packet-ttl", "feat/packet-ttl", "feat-packet-ttl", "https://github.com/A13xB0/MeshCore.git"},
	} {
		r, err := parseRef(c.repo, c.ref)
		if err != nil || r.refspec != c.refspec || r.label != c.label || r.url != c.url {
			t.Errorf("%s %s: %+v %v", c.repo, c.ref, r, err)
		}
	}
	for _, bad := range [][2]string{{"not a repo", "dev"}, {"a/b", "--upload-pack=x"}} {
		if _, err := parseRef(bad[0], bad[1]); err == nil {
			t.Errorf("%q %q was accepted", bad[0], bad[1])
		}
	}
}

// A branch of a repository on this computer is fetched into the cache and
// handed to the build, which sees that branch's tree.
func TestBuildRefFetchesTheBranchAndBuildsIt(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	repo := t.TempDir()
	git := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q", "-b", "main")
	if err := os.MkdirAll(filepath.Join(repo, "examples", "simple_repeater"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(repo, "examples", "simple_repeater", "main.cpp"), nil, 0o644)
	_ = os.WriteFile(filepath.Join(repo, "marker.txt"), []byte("on main\n"), 0o644)
	git("add", ".")
	git("commit", "-q", "-m", "main")
	git("checkout", "-q", "-b", "feature")
	_ = os.WriteFile(filepath.Join(repo, "marker.txt"), []byte("on the feature branch\n"), 0o644)
	git("commit", "-q", "-am", "feature")
	git("checkout", "-q", "main")

	native := t.TempDir()
	_ = os.WriteFile(filepath.Join(native, "build.sh"), []byte("#!/bin/bash\ncat \"$MESHCORE/marker.txt\"\nexit 1\n"), 0o755)
	t.Setenv("MESHCORE_NATIVE", native)
	t.Setenv("MESHCORE_CRYPTO", t.TempDir())
	t.Setenv("MESHCORE_RADIOLIB", t.TempDir())
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("LOCALAPPDATA", cache)

	store := state.New(10)
	session.Register(store, &session.Sim{})
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	go store.Run(ctx)
	if _, err := store.Do(ctx, "firmware.build_ref", map[string]any{"repo": repo, "ref": "feature", "role": "simple_repeater"}); err != nil {
		t.Fatal(err)
	}
	for ctx.Err() == nil {
		r, _ := store.Do(ctx, "firmware.build_result", nil)
		// The record is the session's last build, which another test may have
		// left: wait for this checkout's.
		if m, _ := r.(map[string]any); m["ok"] == false && strings.Contains(fmt.Sprint(m["source"]), "checkouts") {
			tail, _ := m["tail"].([]string)
			if !strings.Contains(strings.Join(tail, "\n"), "on the feature branch") {
				t.Fatalf("the build did not see the branch: %q (%v)", tail, m["reason"])
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("never reported")
}

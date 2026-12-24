package firmwarelib

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/MeshBench/meshbench/internal/app/control"
	"github.com/MeshBench/meshbench/internal/app/session"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
)

// Testing somebody's branch or pull request meant cloning it by hand, finding
// the checkout's path and handing it to firmware.build. firmware.build_ref
// does the fetch: one commit, into the firmware cache, then the same build,
// so a failure is reported exactly as firmware.build's is.
func registerFirmwareBuildRef(st *state.Store, _ *session.Sim) {
	st.Handle("firmware.build_ref", func(w *state.World, p any) (any, error) {
		repo, _ := session.NamedField(p, "repo")
		ref := session.PrimaryString(p, "ref")
		if ref == "" {
			return nil, control.WithCode(control.BadParams, fmt.Errorf(
				"firmware.build_ref needs a ref: a branch name, or a pull request as #123"))
		}
		if repo == "" {
			repo = "meshcore-dev/MeshCore"
		}
		r, err := parseRef(repo, ref)
		if err != nil {
			return nil, control.WithCode(control.BadParams, err)
		}
		roles := buildRoles
		if only, ok := session.NamedField(p, "role"); ok && only != "" {
			roles = []string{firmware.CanonicalRole(only)}
		}
		label, _ := session.NamedField(p, "label")
		if label == "" {
			label = r.label
		}
		id := "firmware-build"
		// The record is reset here, before the work starts, so a caller that
		// reads it next sees this build pending rather than the last one's
		// outcome.
		lastBuild.set(map[string]any{"pending": true, "source": r.dir, "repo": repo, "ref": r.what})
		w.Say(fmt.Sprintf("fetching %s from %s to build it", r.what, repo))
		go func() {
			dir, err := fetchRef(st, id, r)
			if err != nil {
				return
			}
			buildFirmware(st, id, dir, label, roles)
		}()
		return map[string]any{"building": roles, "repo": repo, "ref": r.what, "label": label, "job": id, "checkout": r.dir}, nil
	})
}

// gitRef is one thing to fetch: from where, which refspec, and what to call it.
type gitRef struct {
	url, refspec, what, label, dir string
}

var (
	prNumber   = regexp.MustCompile(`^(?:#|pr\s*|pull/)?(\d+)$`)
	safeLabel  = regexp.MustCompile(`[^A-Za-z0-9._-]+`)
	githubRepo = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
)

// parseRef reads where and what: a repository as owner/name, a URL or a
// directory on this computer, and a ref as a branch, a tag or a pull request
// written #123, pr 123 or pull/123.
func parseRef(repo, ref string) (gitRef, error) {
	r := gitRef{}
	switch {
	case dirExists(repo):
		r.url = repo
	case githubRepo.MatchString(repo):
		r.url = "https://github.com/" + strings.TrimSuffix(repo, ".git") + ".git"
	case strings.Contains(repo, "://") || strings.HasPrefix(repo, "git@"):
		r.url = repo
	default:
		return r, fmt.Errorf("%q is not a repository: owner/name for GitHub, a URL, or a folder on this computer", repo)
	}
	ref = strings.TrimSpace(ref)
	if m := prNumber.FindStringSubmatch(strings.ToLower(ref)); m != nil {
		r.refspec, r.what, r.label = "pull/"+m[1]+"/head", "pull request #"+m[1], "pr"+m[1]
	} else {
		if strings.HasPrefix(ref, "-") {
			return r, fmt.Errorf("%q is not a branch name", ref)
		}
		r.refspec, r.what, r.label = ref, ref, safeLabel.ReplaceAllString(ref, "-")
	}
	name := safeLabel.ReplaceAllString(strings.TrimSuffix(filepath.Base(r.url), ".git"), "-")
	r.dir = filepath.Join(firmware.DefaultCacheDir(), "checkouts", name+"-"+r.label)
	return r, nil
}

// fetchRef puts the one commit in a fresh directory, reporting through the
// build's own job so a script waits on one thing.
func fetchRef(st *state.Store, id string, r gitRef) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	_, _ = st.Do(ctx, "job.progress", state.Job{ID: id, What: "fetching " + r.what})
	if repo, ok := r.github(); ok {
		err := firmware.FetchGitHub(ctx, repo, r.ref(), r.dir)
		_, noGit := exec.LookPath("git")
		switch {
		case err == nil:
			return r.dir, nil
		// Git may hold a login for a private repository, so where there is
		// one it is asked before this gives up.
		case !errors.Is(err, firmware.ErrNoSuchSource) || noGit != nil:
			reason := "could not fetch " + r.what + ": " + err.Error()
			if errors.Is(err, firmware.ErrNoSuchSource) {
				reason = "nothing on GitHub at " + repo + " called " + r.what + ". Check both names; a private repository looks the same from here"
			}
			buildStopped(ctx, st, id, map[string]any{"role": "", "source": r.dir, "repo": r.url, "reason": reason, "tail": []string{}, "log": ""})
			return "", err
		}
	}
	return gitFetch(ctx, st, id, r)
}

// github is the owner/name a ref is fetched from, where that is GitHub.
func (r gitRef) github() (string, bool) {
	repo, ok := strings.CutPrefix(r.url, "https://github.com/")
	repo = strings.TrimSuffix(strings.TrimSuffix(repo, "/"), ".git")
	return repo, ok && githubRepo.MatchString(repo)
}

// ref is the refspec as GitHub's archives name it.
func (r gitRef) ref() string {
	if strings.HasPrefix(r.refspec, "pull/") {
		return "refs/" + r.refspec
	}
	return r.refspec
}

// gitFetch is the same with git: a folder on this computer, another site, or
// a repository only a login can see.
func gitFetch(ctx context.Context, st *state.Store, id string, r gitRef) (string, error) {
	var out bytes.Buffer
	run := func(args ...string) error {
		//nolint:gosec // G204: git itself, and a ref starting with "-" is refused before here
		cmd := firmware.HideConsole(exec.CommandContext(ctx, "git", args...))
		cmd.Dir, cmd.Stdout, cmd.Stderr = r.dir, &out, &out
		cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
		return cmd.Run()
	}
	err := os.RemoveAll(r.dir)
	if err == nil {
		err = os.MkdirAll(r.dir, 0o755)
	}
	for _, args := range [][]string{{"init", "-q"}, {"fetch", "-q", "--depth", "1", r.url, r.refspec}, {"checkout", "-q", "FETCH_HEAD"}} {
		if err != nil {
			break
		}
		err = run(args...)
	}
	if err != nil {
		reason := whyNoFetch(r, out.String(), err)
		tail := strings.Split(strings.TrimSpace(out.String()), "\n")
		buildStopped(ctx, st, id, map[string]any{"role": "", "source": r.dir, "repo": r.url, "reason": reason, "tail": tail, "log": ""})
		return "", err
	}
	return r.dir, nil
}

// whyNoFetch is why git could not bring a ref, in words. Git's own say
// "couldn't find remote ref" for a branch nobody made and "could not read
// Username" for a repository that is not there.
func whyNoFetch(r gitRef, said string, err error) string {
	from := strings.TrimSuffix(strings.TrimPrefix(r.url, "https://github.com/"), ".git")
	low := strings.ToLower(said)
	switch {
	case errors.Is(err, exec.ErrNotFound):
		return "fetching from " + from + " needs git, which this computer has not got; a repository on GitHub does not"
	case strings.Contains(low, "couldn't find remote ref"):
		if strings.HasPrefix(r.refspec, "pull/") {
			return from + " has no " + r.what
		}
		return from + " has no branch or tag called " + r.what
	case strings.Contains(low, "could not resolve host") || strings.Contains(low, "failed to connect"):
		return "this computer could not reach the site " + from + " is on; is it offline?"
	case strings.Contains(low, "repository not found") || strings.Contains(low, "could not read username") ||
		strings.Contains(low, "does not appear to be a git repository") || strings.Contains(low, "authentication failed"):
		return "there is no repository at " + from + ", or it is private"
	}
	return fmt.Sprintf("could not fetch %s from %s: %v", r.what, from, err)
}

func dirExists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

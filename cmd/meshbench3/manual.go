package main

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/MeshBench/meshbench/internal/app/resource"
	inwords "github.com/MeshBench/meshbench/internal/diag/plain"
)

// ManualCopy says whether the manual is on this computer, and since when.
type ManualCopy struct {
	Have    bool   `json:"have"`
	Fetched string `json:"fetched"`
}

// Manual is the state of the offline copy of the manual.
func (b *Bridge) Manual() ManualCopy {
	m := resource.DefaultManual()
	if m.Index() == "" {
		return ManualCopy{}
	}
	return ManualCopy{Have: true, Fetched: m.Fetched().Format("2 January 2006")}
}

// FetchManual takes a copy of the manual as published now, so Help works with
// no network. A minute is far longer than the site takes on any connection
// that could finish it.
func (b *Bridge) FetchManual() Result {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := resource.DefaultManual().Fetch(ctx, nil); err != nil {
		return notKept(err)
	}
	return Result{OK: true, Said: "The manual is on this computer; Help opens it from here now"}
}

// notKept says why the manual could not be copied, in the words every other
// download uses.
func notKept(err error) Result {
	return Result{Said: "The manual was not copied: " + inwords.Why(err)}
}

var manualPage = regexp.MustCompile(`^[a-z0-9-]+$`)

// OpenManual opens a page of the offline copy in the desktop's browser: the
// front page for "", otherwise one by its name, as board-view. A name that is
// not a page is refused rather than opening the front page instead.
func (b *Bridge) OpenManual(page string) Result {
	m := resource.DefaultManual()
	idx := m.Index()
	if idx == "" {
		return Result{Said: "The manual is not on this computer yet; keep a copy first"}
	}
	p := idx
	if page != "" {
		if !manualPage.MatchString(page) {
			return Result{Said: page + " is not a page name"}
		}
		p = filepath.Join(filepath.Dir(idx), page+".html")
		if _, err := os.Stat(p); err != nil {
			return Result{Said: "The manual has no page called " + page}
		}
	}
	if b.app == nil {
		return Result{Said: "no window to open it from"}
	}
	if err := b.app.Browser.OpenFile(p); err != nil {
		return Result{Said: "could not open the manual: " + err.Error()}
	}
	return Result{OK: true, Said: "Opened the manual from this computer"}
}

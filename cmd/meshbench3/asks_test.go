package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// The page asks some verbs by name, and one that is not on the list is refused
// with a sentence no panel shows: the table it was for just stays empty.
func TestEveryVerbThePageAsksIsAllowed(t *testing.T) {
	ask := regexp.MustCompile(`\bB[BF]?\.Ask\('([a-z_.]+)'`)
	wraps := regexp.MustCompile(`=> B\.Ask\([a-z]+, [a-z]+\) }`)
	seen := 0
	err := filepath.WalkDir("frontend/src", func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if wraps.Match(src) {
			t.Errorf("%s passes B.Ask on for any verb: a button given it is refused, so pass B and its Do", path)
		}
		for _, m := range ask.FindAllSubmatch(src, -1) {
			seen++
			if verb := string(m[1]); !asks[verb] {
				t.Errorf("%s asks %s, which files.go does not allow", path, verb)
			}
		}
		return nil
	})
	if err != nil || seen == 0 {
		t.Fatalf("read %d asks: %v", seen, err)
	}
}

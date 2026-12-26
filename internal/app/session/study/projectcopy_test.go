package study

import "testing"

// The window's recovery copy writes where it is told and leaves no half file.
func TestACopyNeedsAWholePath(t *testing.T) {
	st, _ := aStudy(t)
	if _, err := st.Do(t.Context(), "project.copy", "a.json"); err == nil {
		t.Error("a relative path was written somewhere")
	}
}

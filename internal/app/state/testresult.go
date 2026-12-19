package state

// TestResult is one check a script recorded: what it was, whether it
// passed, what was wanted and what came back, and when in the run.
type TestResult struct {
	Name string `json:"name"`
	Pass bool   `json:"pass"`
	Want string `json:"want,omitempty"`
	Got  string `json:"got,omitempty"`
	Note string `json:"note,omitempty"`
	AtMs uint32 `json:"at_ms"`
}

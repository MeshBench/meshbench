package firmwarelib

import "os"

// The graphics driver keeps its shader cache under the cache home, on threads
// of its own that outlive the test that opened the card, so a test's own
// folder was being written to while it was deleted. See internal/cachehome_test.go.
func init() { _ = os.Setenv("MESA_SHADER_CACHE_DISABLE", "true") }

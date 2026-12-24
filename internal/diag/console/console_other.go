//go:build !windows

package console

// Every other platform keeps its standard handles, so a message written to
// stderr reaches whoever ran the command, a panic reaches it too, and there is
// nothing to adopt or to write down.

// Adopt has nothing to do here.
func Adopt() {}

// RecordCrashes has nothing to do here.
func RecordCrashes() {}

// ReportFatal has nowhere better to say it, and answers no path.
func ReportFatal(string) string { return "" }

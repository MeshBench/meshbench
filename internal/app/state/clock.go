package state

// Clock is the date and time the run stands for. ZeroUnixMs is what the run's
// zero reads as now, so the time of day is that plus NowMs; Zone is the place
// whose local time is shown beside UTC, empty for none.
type Clock struct {
	ZeroUnixMs int64
	Zone       string
}

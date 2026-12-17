package session

import "testing"

// The console as it really reads: time stamp, the log's reply arrow, then
// the firmware's own "> ". The parser once expected the bare answer and so
// never matched anything a node said.
func TestARadioReplyIsReadAsTheConsoleWritesIt(t *testing.T) {
	r, ok := parseRadioReply([]string{
		"  12.690  get radio", "  12.690    -> > 869.6199951,62.5,8,5",
		"  12.690  get tx", "  12.690    -> > 22",
	})
	if !ok || r.SF != 8 || r.CR != 5 || r.BwHz != 62500 || r.TxDBm != 22 {
		t.Fatalf("read %+v, %v", r, ok)
	}
	if _, ok := parseRadioReply([]string{"  12.690  get radio"}); ok {
		t.Error("a question with no answer read as an answer")
	}
}

func TestCodingRateIsComparedInOneConvention(t *testing.T) {
	model := scenarioRadio{FreqMHz: 869.618, BwHz: 62500, SF: 8, CR: 1, TxDBm: 22}
	if d := model.differences(scenarioRadio{FreqMHz: 869.618, BwHz: 62500, SF: 8, CR: 5, TxDBm: 22}); len(d) != 0 {
		t.Errorf("4/5 against 4/5 differed: %v", d)
	}
	model.CR = 4
	if d := model.differences(scenarioRadio{FreqMHz: 869.618, BwHz: 62500, SF: 8, CR: 5, TxDBm: 22}); len(d) != 1 {
		t.Errorf("4/8 against 4/5 should differ once: %v", d)
	}
}

package board

import (
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// working is a node on a board, listening, with every setting as the network
// has it. Each test spoils one thing.
func working(t *testing.T, board string) subject {
	t.Helper()
	b, err := hw.BoardByName(board)
	if err != nil {
		t.Fatal(err)
	}
	return subject{
		board: &b, wantDBm: 20, upMs: 60000,
		want: scenario.RadioConfig{CentreHz: 869.618e6, BandwidthHz: 62500, SpreadFactor: 8, CodingRate: 4},
		stat: state.NodeStat{Running: true, IRQReads: 40, Heard: 3, Radio: state.RadioState{
			Reported: true, Boosted: true, TxPowerDBm: 20, Mode: chipModeRecv, SF: 8, CR: 8,
			FreqHz: 869618000, BandwidthHz: 62500, IRQMask: 0x0262, DIO1Mask: irqRxDone, DIO1Reported: true,
		}},
	}
}

func find(t *testing.T, s subject, name string) row {
	t.Helper()
	for _, r := range rowsOf(s) {
		if r.Name == name {
			return r
		}
	}
	t.Fatalf("no row named %q", name)
	return row{}
}

func want(t *testing.T, s subject, name string, v verdict) row {
	t.Helper()
	r := find(t, s, name)
	if r.Verdict != v {
		t.Errorf("%s: %q found %q, want %q", name, r.Verdict, r.Found, v)
	}
	return r
}

func TestAWorkingBoardHasNothingWrongWithIt(t *testing.T) {
	s := working(t, "Heltec_v3")
	s.stat.Screen = &state.Screen{Width: 128, Height: 64, On: true}
	for _, r := range rowsOf(s) {
		if r.Verdict == isFault || r.Verdict == needsLook {
			t.Errorf("%s: %s, found %q", r.Name, r.Verdict, r.Found)
		}
	}
	if got := summarise(s, rowsOf(s)); !strings.HasPrefix(got, "Everything") {
		t.Errorf("summary %q", got)
	}
}

// The older board view printed the chip's channel and modulation and called
// both of them agreement without comparing them with anything.
func TestARadioOnAnotherChannelIsNotCalledAgreement(t *testing.T) {
	s := working(t, "Heltec_v3")
	s.stat.Radio.FreqHz = 868000000
	if r := want(t, s, "Frequency", isFault); r.See != "node.radio" {
		t.Errorf("see %q, want node.radio", r.See)
	}
	s = working(t, "Heltec_v3")
	s.stat.Radio.SF = 10
	want(t, s, "Modulation", isFault)
	s = working(t, "Heltec_v3")
	s.stat.Radio.CR = 5
	want(t, s, "Modulation", needsLook)
}

// A board sets its radio up a register at a time, and every one of these was
// seen on a Heltec V3 that was perfectly well a few seconds later.
func TestABoardThatHasJustStartedIsNotFaulty(t *testing.T) {
	s := working(t, "Heltec_v3")
	s.stat.Radio.FreqHz, s.stat.Radio.IRQMask, s.stat.Radio.Boosted = 868000000, 0, false
	s.upMs = settleMs - 1
	rows := settling(s, rowsOf(s))
	if n := countOf(rows); n[isFault] != 0 || n[needsLook] != 0 {
		t.Errorf("judged too soon: %v", n)
	}
	if got := summarise(s, rows); !strings.HasPrefix(got, "Just started") {
		t.Errorf("summary %q", got)
	}
	s.upMs = settleMs
	if n := countOf(settling(s, rowsOf(s))); n[isFault] == 0 {
		t.Error("still excused once it has had its time")
	}
}

// FemOut is 1, and the older board view read anything but zero as switched in,
// so the one state it was there to catch was reported as working.
func TestAnAmplifierLeftOutIsNotReadAsSwitchedIn(t *testing.T) {
	s := working(t, "Heltec_t096")
	s.stat.Radio.FemAtTx = uint8(firmware.FemOut)
	want(t, s, "Amplifier", isFault)
	s.stat.Radio.FemAtTx = uint8(firmware.FemIn)
	want(t, s, "Amplifier", isFine)
	s.stat.Radio.FemAtTx = uint8(firmware.FemUnknown)
	want(t, s, "Amplifier", isWaiting)
}

func TestTheAmplifiersGainCountsTowardsThePower(t *testing.T) {
	s := working(t, "Heltec_t096")
	s.stat.Radio.TxPowerDBm, s.wantDBm = 9, 22
	want(t, s, "Transmit power", isFine)
}

func TestAPowerNeverSetIsNotZeroOrAgreement(t *testing.T) {
	s := working(t, "Heltec_v3")
	s.stat.Radio.TxPowerDBm = state.TxPowerUnset
	if r := want(t, s, "Transmit power", needsLook); r.Found != "never set" {
		t.Errorf("found %q", r.Found)
	}
}

// The line is pointed at the end of a transmission while one is going out,
// which is not a board that cannot hear.
func TestThePacketLineIsJudgedOnlyWhileListening(t *testing.T) {
	s := working(t, "Heltec_v3")
	s.stat.Radio.DIO1Mask = 0x0001
	want(t, s, "Packet line (DIO1)", isFault)
	s.stat.Radio.Mode = 2
	want(t, s, "Packet line (DIO1)", isWaiting)
}

func TestInterruptsNobodyReadsAreAFaultOnlyOnceAPacketHasCome(t *testing.T) {
	s := working(t, "Heltec_v3")
	s.stat.IRQReads = 0
	want(t, s, "Interrupts", isFault)
	s.stat.Heard = 0
	want(t, s, "Interrupts", isWaiting)
}

// A board that is off is silent because it is off.
func TestABoardThatIsOffHasNoFaults(t *testing.T) {
	for _, b := range hw.Boards() {
		s := working(t, b.Name)
		s.stat = state.NodeStat{}
		for _, r := range rowsOf(s) {
			if r.Verdict == isFault || r.Verdict == needsLook {
				t.Errorf("%s, off: %s is %s", b.Name, r.Name, r.Verdict)
			}
		}
	}
}

// A chip that its firmware switched off leaves its last radio settings behind,
// and an emulator still running. Neither makes it a working board or a broken one.
func TestABoardItsFirmwareSwitchedOffIsNotJudged(t *testing.T) {
	s := working(t, "RAK_4631")
	s.switchedOff = true
	s.stat.Radio.FreqHz, s.stat.Radio.IRQMask = 868000000, 0
	rows := rowsOf(s)
	for _, r := range rows {
		if r.Verdict == isFault || r.Verdict == needsLook {
			t.Errorf("%s is %s, found %q", r.Name, r.Verdict, r.Found)
		}
	}
	if got := summarise(s, rows); !strings.HasPrefix(got, "Switched off") {
		t.Errorf("summary %q", got)
	}
}

// A battery that drains is what the board reads, so the row has to follow it.
func TestTheBatteryMeterReadsTheBatteryItWasGiven(t *testing.T) {
	s := working(t, "RAK_4631")
	meters := s.board.Hardware.PartsOfKind(hw.Meter)
	if len(meters) == 0 {
		t.Fatal("the board has no battery meter to test with")
	}
	if r := partRow(s, meters[0]); r.Found != "reads a full battery" {
		t.Errorf("given no battery, found %q", r.Found)
	}
	s.spec.CellV = 3.42
	if r := partRow(s, meters[0]); r.Found != "reads 3.42 V" {
		t.Errorf("at 3.42 V, found %q", r.Found)
	}
}

func TestEveryRowOfEveryBoardExplainsItself(t *testing.T) {
	for _, b := range hw.Boards() {
		for _, running := range []bool{true, false} {
			s := working(t, b.Name)
			s.stat.Running = running
			seen := map[string]bool{}
			for _, r := range rowsOf(s) {
				if r.Name == "" || r.Expected == "" || r.Found == "" || r.Why == "" || r.Verdict == "" {
					t.Errorf("%s: a row is missing something: %+v", b.Name, r)
				}
				if seen[r.Name+r.Where] {
					t.Errorf("%s: two rows are both %q at %q", b.Name, r.Name, r.Where)
				}
				seen[r.Name+r.Where] = true
			}
		}
	}
}

func TestANodeWithNoBoardIsCheckedForItsRadioAlone(t *testing.T) {
	s := working(t, "Heltec_v3")
	s.board = nil
	for _, r := range rowsOf(s) {
		if r.Group != "Radio" {
			t.Errorf("%s is in %s", r.Name, r.Group)
		}
	}
}

func TestPinsAreNamedAsTheBoardsOwnDocumentsNameThem(t *testing.T) {
	if r := find(t, working(t, "RAK_4631"), "Radio select (NSS)"); r.Where != "P1.10" {
		t.Errorf("RAK4631 select at %q, want P1.10", r.Where)
	}
	if r := find(t, working(t, "Heltec_v3"), "Packet line (DIO1)"); r.Where != "GPIO 14" {
		t.Errorf("Heltec V3 DIO1 at %q, want GPIO 14", r.Where)
	}
}

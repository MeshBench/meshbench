package scenario_test

import (
	"strings"
	"testing"

	"github.com/MeshBench/meshbench/internal/rf/antenna"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

func repeater() scenario.Node {
	return scenario.Node{
		Name:       "GB7XYZ",
		Kind:       scenario.SimpleRepeater,
		Position:   scenario.LatLon{Lat: 56.62, Lon: -3.86},
		HeightAGLm: 12,
		Antenna: antenna.Mounted{
			Pattern:      antenna.Collinear{GainDBiPeak: 6},
			Polarisation: "vertical",
		},
		Radio:         scenario.RadioConfig{CentreHz: 869.525e6, BandwidthHz: 250e3, SpreadFactor: 10, CodingRate: 1},
		TxPowerDBm:    27,
		NoiseFigureDB: 6,
	}
}

func observer() scenario.Node {
	n := repeater()
	n.Name = "obs-1"
	n.Kind = scenario.SDRObserver
	n.TxPowerDBm = 0
	return n
}

func TestValidNodesValidate(t *testing.T) {
	for _, n := range []scenario.Node{repeater(), observer()} {
		if err := n.Validate(); err != nil {
			t.Errorf("%s: %v", n.Name, err)
		}
	}
}

// An observer that is quietly allowed a transmit power is the worst kind of
// mistake here: whichever way round the user's intent was, the mesh that comes
// out still looks entirely plausible.
func TestObserverMayNotTransmit(t *testing.T) {
	n := observer()
	n.TxPowerDBm = 27
	err := n.Validate()
	if err == nil {
		t.Fatal("an observer with 27 dBm of transmit power was accepted")
	}
	if !strings.Contains(err.Error(), "transmits nothing") {
		t.Errorf("error should say why: %v", err)
	}
}

// An observer has no modem, so the modem settings must not be required of it.
// Demanding them would be a rule that exists only because the struct is shared.
func TestObserverNeedsNoModemSettings(t *testing.T) {
	n := observer()
	n.Radio.SpreadFactor = 0
	n.Radio.CodingRate = 0
	if err := n.Validate(); err != nil {
		t.Errorf("an observer should not need SF or coding rate: %v", err)
	}
}

func TestTransmitterNeedsPowerAndModem(t *testing.T) {
	cases := map[string]func(*scenario.Node){
		"spreading factor": func(n *scenario.Node) { n.Radio.SpreadFactor = 13 },
		"coding rate":      func(n *scenario.Node) { n.Radio.CodingRate = 9 },
		"transmits, but":   func(n *scenario.Node) { n.TxPowerDBm = 0 },
		"below ground":     func(n *scenario.Node) { n.HeightAGLm = -1 },
		"antenna pattern":  func(n *scenario.Node) { n.Antenna.Pattern = nil },
	}
	for want, break_ := range cases {
		n := repeater()
		break_(&n)
		err := n.Validate()
		if err == nil {
			t.Errorf("%s: accepted", want)
			continue
		}
		if !strings.Contains(err.Error(), want) {
			t.Errorf("want an error mentioning %q, got: %v", want, err)
		}
	}
}

func TestKindsAgreeOnWhoTransmits(t *testing.T) {
	for _, k := range []scenario.Kind{scenario.SimpleRepeater, scenario.AdvancedRepeater, scenario.Companion} {
		if !k.Transmits() || !k.RunsFirmware() {
			t.Errorf("%s should transmit and run firmware", k)
		}
	}
	if scenario.SDRObserver.Transmits() || scenario.SDRObserver.RunsFirmware() {
		t.Error("an SDR observer neither transmits nor runs firmware")
	}
}

func TestUnknownKindIsRejected(t *testing.T) {
	n := repeater()
	n.Kind = "gateway"
	if err := n.Validate(); err == nil {
		t.Fatal("an unknown kind was accepted")
	}
}

func TestObserverNodeBecomesAnInstrument(t *testing.T) {
	n := observer()
	o, err := n.Observer()
	if err != nil {
		t.Fatal(err)
	}
	if o.Name != n.Name || o.CentreHz != n.Radio.CentreHz || o.SampleRateHz != n.Radio.BandwidthHz {
		t.Errorf("observer %+v does not match the node it came from", o)
	}
	if _, err := repeater().Observer(); err == nil {
		t.Error("a repeater was handed out as an SDR observer")
	}
}

// A companion is one application built for several transports. The role and the
// transport are separate settings of it, and a firmware reference written the
// old way - a composite role name - resolves to the same pair as one written
// the new way, so the runner downstream compares one role and one transport
// rather than four role strings (#256).
func TestFirmwareRefCompanion(t *testing.T) {
	cases := []struct {
		name      string
		ref       scenario.FirmwareRef
		role      scenario.Role
		transport string
	}{
		{
			name:      "composite usb role",
			ref:       scenario.FirmwareRef{Role: scenario.RoleCompanionRadioUSB},
			role:      scenario.RoleCompanionRadio,
			transport: "usb",
		},
		{
			name:      "composite ble role",
			ref:       scenario.FirmwareRef{Role: scenario.RoleCompanionRadioBLE},
			role:      scenario.RoleCompanionRadio,
			transport: "ble",
		},
		{
			name:      "role and transport field agree",
			ref:       scenario.FirmwareRef{Role: scenario.RoleCompanionRadio, Transport: "usb"},
			role:      scenario.RoleCompanionRadio,
			transport: "usb",
		},
		{
			name:      "plain companion carries no transport of its own",
			ref:       scenario.FirmwareRef{Role: scenario.RoleCompanionRadio},
			role:      scenario.RoleCompanionRadio,
			transport: "",
		},
		{
			name:      "a non-companion role has no transport",
			ref:       scenario.FirmwareRef{Role: scenario.RoleSimpleRepeater},
			role:      scenario.RoleSimpleRepeater,
			transport: "",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			role, transport := c.ref.Companion()
			if role != c.role || transport != c.transport {
				t.Errorf("Companion() = (%q, %q), want (%q, %q)",
					role, transport, c.role, c.transport)
			}
		})
	}
}

func TestANodeIsWhatItsFirmwareIs(t *testing.T) {
	for _, c := range []struct {
		was  scenario.Kind
		app  scenario.Role
		want scenario.Kind
	}{
		{scenario.Companion, "simple_repeater", scenario.SimpleRepeater},
		{scenario.Companion, "simple_repeater_observer", scenario.SimpleRepeater},
		{scenario.SimpleRepeater, scenario.RoleCompanionRadioBLE, scenario.Companion},
		{scenario.SimpleRepeater, scenario.RoleSimpleRoomServer, scenario.RoomServer},
		{scenario.AdvancedRepeater, scenario.RoleSimpleRepeater, scenario.AdvancedRepeater},
		{scenario.Companion, scenario.RoleCompanionRadioUSB, scenario.Companion},
		{scenario.Companion, "firmware", scenario.Companion},
		{scenario.Emitter, scenario.RoleSimpleRepeater, scenario.Emitter},
	} {
		if got := c.was.Running(c.app); got != c.want {
			t.Errorf("%s given %s is %s, want %s", c.was, c.app, got, c.want)
		}
	}
}

package benchble

import (
	"strings"
	"testing"

	"github.com/godbus/dbus/v5"
)

type bluezObjects = map[dbus.ObjectPath]map[string]map[string]dbus.Variant

func adapterThat(on, advertises bool) bluezObjects {
	ifaces := map[string]map[string]dbus.Variant{
		"org.bluez.Adapter1": {"Powered": dbus.MakeVariant(on)},
	}
	if advertises {
		ifaces["org.bluez.GattManager1"] = nil
		ifaces["org.bluez.LEAdvertisingManager1"] = nil
	}
	return bluezObjects{"/org/bluez/hci0": ifaces}
}

// Off, missing and unable are three things to do something different about.
// Off used to come back as whatever BlueZ answered an advertisement with.
func TestWhichIsInTheWayOfAdvertising(t *testing.T) {
	for want, objs := range map[string]bluezObjects{
		"Bluetooth is off":                        adapterThat(false, true),
		"no Bluetooth adapter: plug one in":       {"/org/bluez": {"org.bluez.AgentManager1": nil}},
		"no Bluetooth adapter that can advertise": adapterThat(true, false),
	} {
		if _, err := pickAdapter(objs); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("got %v, want %q", err, want)
		}
	}
	if p, err := pickAdapter(adapterThat(true, true)); err != nil || p != "/org/bluez/hci0" {
		t.Errorf("an adapter that is on and able: %q, %v", p, err)
	}
}

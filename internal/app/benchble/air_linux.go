package benchble

// Linux: BlueZ, over the system bus. The service is a GATT application and
// the advertisement an LEAdvertisement1, both exported by this process and
// registered with the adapter. Done here rather than through a Bluetooth
// library because the one that offers it advertises as non-connectable and
// renames the computer's adapter to the advertised name, and does not answer
// StartNotify.

import (
	"errors"
	"fmt"
	"sync"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"

	"github.com/MeshBench/meshbench/internal/diag"
)

const (
	appPath  = dbus.ObjectPath("/org/meshbench/ble")
	svcPath  = appPath + "/service0"
	rxPath   = svcPath + "/char0"
	txPath   = svcPath + "/char1"
	advPath  = appPath + "/advert0"
	gattChar = "org.bluez.GattCharacteristic1"
)

// bluez is the one connection, while a node is served, and what is exported
// on it.
var bluez struct {
	sync.Mutex
	conn    *dbus.Conn
	adapter dbus.BusObject
	tx      *prop.Properties
	adv     *prop.Properties
}

// advertisedAs is the name it is given: it advertises under it.
func advertisedAs(local string) string { return local }

func airOpen(local string) error {
	bluez.Lock()
	defer bluez.Unlock()
	// Registered afresh each time: BlueZ forgets the service when it restarts,
	// and Bluetooth may have been switched off since the last node.
	if err := register(); err != nil {
		return err
	}
	bluez.adv.SetMust("org.bluez.LEAdvertisement1", "LocalName", local)
	err := bluez.adapter.Call("org.bluez.LEAdvertisingManager1.RegisterAdvertisement", 0, advPath, map[string]dbus.Variant{}).Err
	if err != nil {
		disconnect()
		return fmt.Errorf("this computer's Bluetooth would not advertise: %w", err)
	}
	return nil
}

func airNotify(frame []byte) error {
	bluez.Lock()
	defer bluez.Unlock()
	if bluez.tx == nil {
		return errors.New("not registered")
	}
	// A change of Value is what BlueZ sends to each subscribed phone.
	return bluez.tx.Set(gattChar, "Value", dbus.MakeVariant(frame))
}

func airClose() error {
	bluez.Lock()
	defer bluez.Unlock()
	if bluez.conn == nil {
		return nil
	}
	err := bluez.adapter.Call("org.bluez.LEAdvertisingManager1.UnregisterAdvertisement", 0, advPath).Err
	disconnect()
	return err
}

// disconnect leaves the bus, which takes back everything registered on it.
func disconnect() {
	_ = bluez.conn.Close()
	bluez.conn, bluez.adapter, bluez.tx, bluez.adv = nil, nil, nil, nil
}

// register exports the companion service and the advertisement and registers
// the service with the first adapter that offers GATT and advertising.
func register() error {
	conn, err := dbus.ConnectSystemBus()
	if err != nil {
		return fmt.Errorf("this computer's Bluetooth service (BlueZ) cannot be reached: %w", err)
	}
	path, err := findAdapter(conn)
	if err != nil {
		_ = conn.Close()
		return err
	}
	adapter := conn.Object("org.bluez", path)
	tx, adv, err := export(conn)
	if err != nil {
		_ = conn.Close()
		return err
	}
	if err := adapter.Call("org.bluez.GattManager1.RegisterApplication", 0, appPath, map[string]dbus.Variant{}).Err; err != nil {
		_ = conn.Close()
		return fmt.Errorf("this computer's Bluetooth would not take the companion service: %w", err)
	}
	bluez.conn, bluez.adapter, bluez.tx, bluez.adv = conn, adapter, tx, adv
	return nil
}

// findAdapter is the first adapter that is on and can both serve GATT and
// advertise.
func findAdapter(conn *dbus.Conn) (dbus.ObjectPath, error) {
	var objs map[dbus.ObjectPath]map[string]map[string]dbus.Variant
	err := conn.Object("org.bluez", "/").Call("org.freedesktop.DBus.ObjectManager.GetManagedObjects", 0).Store(&objs)
	if err != nil {
		diag.Printf("bluetooth", "asking BlueZ for its adapters: %v", err)
		return "", errors.New("this computer's Bluetooth service (BlueZ) is not running: " +
			"start the bluetooth service and try again, or connect over Wi-Fi instead")
	}
	return pickAdapter(objs)
}

// pickAdapter chooses from what BlueZ says it has, or says which of the three
// is in the way: none, one that cannot do this, or one switched off.
func pickAdapter(objs map[dbus.ObjectPath]map[string]map[string]dbus.Variant) (dbus.ObjectPath, error) {
	var any, off bool
	for p, ifaces := range objs {
		adapter, ok := ifaces["org.bluez.Adapter1"]
		if !ok {
			continue
		}
		any = true
		if on, said := adapter["Powered"].Value().(bool); said && !on {
			off = true
			continue
		}
		_, gatt := ifaces["org.bluez.GattManager1"]
		_, adv := ifaces["org.bluez.LEAdvertisingManager1"]
		if gatt && adv {
			return p, nil
		}
	}
	switch {
	case off:
		return "", errors.New("this computer's Bluetooth is off: turn it on in the system's settings and try again, or connect over Wi-Fi instead")
	case any:
		return "", errors.New("this computer has no Bluetooth adapter that can advertise: connect over Wi-Fi instead")
	}
	return "", errors.New("this computer has no Bluetooth adapter: plug one in, or connect over Wi-Fi instead")
}

// export puts the service, its two characteristics and the advertisement on
// the bus, and returns the properties of the two that change.
func export(conn *dbus.Conn) (tx, adv *prop.Properties, err error) {
	objects := map[dbus.ObjectPath]map[string]map[string]dbus.Variant{
		svcPath: {"org.bluez.GattService1": {
			"UUID": dbus.MakeVariant(serviceUUID), "Primary": dbus.MakeVariant(true),
		}},
		rxPath: {gattChar: {
			"UUID": dbus.MakeVariant(rxUUID), "Service": dbus.MakeVariant(svcPath),
			"Flags": dbus.MakeVariant([]string{"write", "write-without-response"}),
		}},
		txPath: {gattChar: {
			"UUID": dbus.MakeVariant(txUUID), "Service": dbus.MakeVariant(svcPath),
			"Flags": dbus.MakeVariant([]string{"notify"}), "Value": dbus.MakeVariant([]byte{}),
		}},
	}
	if err := conn.Export(manager(objects), appPath, "org.freedesktop.DBus.ObjectManager"); err != nil {
		return nil, nil, err
	}
	if err := conn.Export(rxChar{}, rxPath, gattChar); err != nil {
		return nil, nil, err
	}
	if err := conn.Export(txChar{}, txPath, gattChar); err != nil {
		return nil, nil, err
	}
	tx, err = prop.Export(conn, txPath, prop.Map{gattChar: {
		"UUID":    {Value: txUUID},
		"Service": {Value: svcPath},
		"Flags":   {Value: []string{"notify"}},
		"Value":   {Value: []byte{}, Emit: prop.EmitTrue},
	}})
	if err != nil {
		return nil, nil, err
	}
	adv, err = prop.Export(conn, advPath, prop.Map{"org.bluez.LEAdvertisement1": {
		// A peripheral: connectable, which a broadcast is not.
		"Type":         {Value: "peripheral"},
		"ServiceUUIDs": {Value: []string{serviceUUID}},
		"LocalName":    {Value: "", Writable: true},
	}})
	if err != nil {
		return nil, nil, err
	}
	return tx, adv, conn.Export(released{}, advPath, "org.bluez.LEAdvertisement1")
}

// manager answers BlueZ's question of what the application holds.
type manager map[dbus.ObjectPath]map[string]map[string]dbus.Variant

func (m manager) GetManagedObjects() (map[dbus.ObjectPath]map[string]map[string]dbus.Variant, *dbus.Error) {
	return m, nil
}

// rxChar is where the phone writes.
type rxChar struct{}

func (rxChar) WriteValue(value []byte, _ map[string]dbus.Variant) *dbus.Error {
	deliver(append([]byte(nil), value...))
	return nil
}

// txChar is what the phone subscribes to. BlueZ sends a notification for
// every change of its Value to whoever has subscribed, and says when a phone
// starts and stops.
type txChar struct{}

func (txChar) StartNotify() *dbus.Error { subscribed.Store(true); return nil }
func (txChar) StopNotify() *dbus.Error  { subscribed.Store(false); return nil }

// released is told when BlueZ drops the advertisement on its own account.
type released struct{}

func (released) Release() *dbus.Error { return nil }

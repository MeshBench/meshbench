package benchble

// macOS: CoreBluetooth's peripheral manager, through cbgo. macOS asks the
// person, once, whether MeshBench (or the terminal that started it) may use
// Bluetooth; until they say yes the manager never powers on.

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/tinygo-org/cbgo"
)

// cbWait is how long CoreBluetooth gets to answer each step.
const cbWait = 10 * time.Second

var cb struct {
	sync.Mutex
	pm      cbgo.PeripheralManager
	tx      cbgo.MutableCharacteristic
	d       *cbDelegate
	offered bool
}

// advertisedAs is the name it is given: it advertises under it.
func advertisedAs(local string) string { return local }

func airOpen(local string) error {
	cb.Lock()
	defer cb.Unlock()
	if !cb.offered {
		if err := offer(); err != nil {
			return err
		}
	}
	cb.d.reset()
	if err := cb.pm.StartAdvertising(cbgo.AdvData{
		LocalName:    local,
		ServiceUUIDs: []cbgo.UUID{cbgo.MustParseUUID(serviceUUID)},
	}); err != nil {
		return fmt.Errorf("this computer's Bluetooth would not advertise: %w", err)
	}
	return cb.d.wait("advertising")
}

func airNotify(frame []byte) error {
	cb.Lock()
	defer cb.Unlock()
	for !cb.pm.UpdateValue(frame, cb.tx.Characteristic(), nil) {
		// The queue to the phone is full; it says when there is room.
		select {
		case <-cb.d.ready:
		case <-time.After(cbWait):
			return errors.New("the phone stopped taking notifications")
		}
	}
	return nil
}

func airClose() error {
	cb.Lock()
	defer cb.Unlock()
	cb.pm.StopAdvertising()
	return nil
}

// offer powers the manager on and adds the companion service, once.
func offer() error {
	cb.d = &cbDelegate{step: make(chan error, 1), ready: make(chan struct{}, 1)}
	cb.pm = cbgo.NewPeripheralManager(nil)
	cb.pm.SetDelegate(cb.d)
	if err := cb.d.wait("power"); err != nil {
		return errors.New("this computer's Bluetooth is off, or MeshBench has not been allowed to use it: System Settings › Privacy & Security › Bluetooth")
	}
	rx := cbgo.NewMutableCharacteristic(cbgo.MustParseUUID(rxUUID),
		cbgo.CharacteristicPropertyWrite|cbgo.CharacteristicPropertyWriteWithoutResponse,
		nil, cbgo.AttributePermissionsWriteable)
	cb.tx = cbgo.NewMutableCharacteristic(cbgo.MustParseUUID(txUUID),
		cbgo.CharacteristicPropertyNotify, nil, cbgo.AttributePermissionsReadable)
	svc := cbgo.NewMutableService(cbgo.MustParseUUID(serviceUUID), true)
	svc.SetCharacteristics([]cbgo.MutableCharacteristic{rx, cb.tx})
	cb.pm.AddService(svc)
	if err := cb.d.wait("service"); err != nil {
		return fmt.Errorf("this computer's Bluetooth would not take the companion service: %w", err)
	}
	cb.offered = true
	return nil
}

// cbDelegate turns CoreBluetooth's callbacks into answers the calls above
// wait for, and the phone's writes into frames for the node.
type cbDelegate struct {
	cbgo.PeripheralManagerDelegateBase
	step  chan error
	ready chan struct{}
}

func (d *cbDelegate) reset() {
	select {
	case <-d.step:
	default:
	}
}

func (d *cbDelegate) wait(what string) error {
	select {
	case err := <-d.step:
		return err
	case <-time.After(cbWait):
		return fmt.Errorf("no answer about %s within %s", what, cbWait)
	}
}

func (d *cbDelegate) answer(err error) {
	select {
	case d.step <- err:
	default:
	}
}

func (d *cbDelegate) PeripheralManagerDidUpdateState(pm cbgo.PeripheralManager) {
	if pm.State() == cbgo.ManagerStatePoweredOn {
		d.answer(nil)
	}
}

func (d *cbDelegate) DidAddService(_ cbgo.PeripheralManager, _ cbgo.Service, err error) {
	d.answer(err)
}

func (d *cbDelegate) DidStartAdvertising(_ cbgo.PeripheralManager, err error) {
	d.answer(err)
}

func (d *cbDelegate) CentralDidSubscribe(cbgo.PeripheralManager, cbgo.Central, cbgo.Characteristic) {
	subscribed.Store(true)
}

func (d *cbDelegate) CentralDidUnsubscribe(cbgo.PeripheralManager, cbgo.Central, cbgo.Characteristic) {
	subscribed.Store(false)
}

func (d *cbDelegate) IsReadyToUpdateSubscribers(cbgo.PeripheralManager) {
	select {
	case d.ready <- struct{}{}:
	default:
	}
}

func (d *cbDelegate) DidReceiveWriteRequests(pm cbgo.PeripheralManager, reqs []cbgo.ATTRequest) {
	for _, r := range reqs {
		deliver(append([]byte(nil), r.Value()...))
	}
	if len(reqs) > 0 {
		pm.RespondToRequest(reqs[0], cbgo.ATTErrorSuccess)
	}
}

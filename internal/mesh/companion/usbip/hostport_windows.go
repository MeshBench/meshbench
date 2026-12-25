package usbip

import (
	"fmt"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const usbEnum = `SYSTEM\CurrentControlSet\Enum\USB\`

// OnHost finds the device's COM port, from what Windows keeps on every USB
// device it has seen. A device of several interfaces has its port on a child
// of its own, tied to it by a prefix.
func (d *Device) OnHost() HostPort {
	id := fmt.Sprintf("VID_%04X&PID_%04X", d.VID, d.PID)
	if p, ok := portAt(usbEnum + id + `\` + d.Serial); ok {
		return p
	}
	prefix := regText(usbEnum+id+`\`+d.Serial, "ParentIdPrefix")
	if prefix == "" {
		return HostPort{NoDriver: regText(usbEnum+id+`\`+d.Serial, "Service") == "" && regHas(usbEnum+id+`\`+d.Serial)}
	}
	for _, mi := range regKeys(strings.TrimSuffix(usbEnum, `\`)) {
		if !strings.HasPrefix(strings.ToUpper(mi), id+"&MI_") {
			continue
		}
		for _, inst := range regKeys(usbEnum + mi) {
			if strings.HasPrefix(strings.ToLower(inst), strings.ToLower(prefix)) {
				if p, ok := portAt(usbEnum + mi + `\` + inst); ok {
					return p
				}
			}
		}
	}
	return HostPort{}
}

// portAt reads the port one device entry was given, and whether it is there:
// Windows remembers the name long after the device has gone, and lists the
// ports that are open for business apart.
func portAt(key string) (HostPort, bool) {
	name := regText(key+`\Device Parameters`, "PortName")
	if name == "" {
		return HostPort{}, false
	}
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\DEVICEMAP\SERIALCOMM`, registry.QUERY_VALUE)
	if err != nil {
		return HostPort{Stopped: true}, true
	}
	defer func() { _ = k.Close() }()
	names, _ := k.ReadValueNames(-1)
	for _, n := range names {
		if v, _, err := k.GetStringValue(n); err == nil && strings.EqualFold(v, name) {
			return HostPort{Port: name, Label: regText(key, "FriendlyName")}, true
		}
	}
	return HostPort{Stopped: true}, true
}

func regHas(path string) bool {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	_ = k.Close()
	return true
}

func regText(path, name string) string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer func() { _ = k.Close() }()
	v, _, _ := k.GetStringValue(name)
	return v
}

func regKeys(path string) []string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return nil
	}
	defer func() { _ = k.Close() }()
	names, _ := k.ReadSubKeyNames(-1)
	return names
}

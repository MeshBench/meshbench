package session

import (
	"net"
	"sort"
	"strings"
)

// hostAddr is one of this computer's own addresses, and what it is on.
type hostAddr struct {
	ip     net.IP
	name   string
	tunnel bool // a point-to-point interface, or one holding an address alone
	noMAC  bool
}

// reachableAddrs turns a bound address into the ones another machine can
// use: this computer's own addresses, with the port that was bound, the one a
// phone on the same network can reach first.
//
// Loopback last rather than dropped: on a machine with no network it is the
// only answer there is, and a client on this computer can always use it.
func reachableAddrs(bound string) []string {
	_, port, err := net.SplitHostPort(bound)
	if err != nil {
		return nil
	}
	hosts, err := hostAddrs()
	if err != nil {
		return nil
	}
	var out []string
	for _, h := range nearestFirst(hosts) {
		out = append(out, net.JoinHostPort(h.ip.String(), port))
	}
	return append(out, net.JoinHostPort("127.0.0.1", port))
}

func hostAddrs() ([]hostAddr, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	var out []hostAddr
	for _, i := range ifaces {
		if i.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, err := i.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ip, ok := a.(*net.IPNet)
			// IPv4 only: a link-local IPv6 address carries a zone that most
			// clients will not accept typed in, and every one of these is
			// meant to be typed in.
			if !ok || ip.IP.To4() == nil || ip.IP.IsLoopback() {
				continue
			}
			ones, bits := ip.Mask.Size()
			out = append(out, hostAddr{
				ip: ip.IP, name: i.Name, noMAC: len(i.HardwareAddr) == 0,
				tunnel: i.Flags&net.FlagPointToPoint != 0 || ones == bits,
			})
		}
	}
	return out, nil
}

// nearestFirst orders addresses by how likely a phone in the same room is to
// reach them. The system lists a VPN ahead of the Wi-Fi as often as not, and
// the first address is the one shown to be typed in.
func nearestFirst(in []hostAddr) []hostAddr {
	out := append([]hostAddr(nil), in...)
	sort.SliceStable(out, func(a, b int) bool { return farness(out[a]) < farness(out[b]) })
	return out
}

func farness(h hostAddr) int {
	switch {
	case h.ip.IsLinkLocalUnicast():
		return 3 // no network gave it an address
	case h.tunnel || h.noMAC:
		return 2
	case virtualSwitch(h.name):
		return 1
	}
	return 0
}

// virtualSwitch is an interface between this computer and its own containers
// or virtual machines, by the names those programs give them.
func virtualSwitch(name string) bool {
	n := strings.ToLower(name)
	for _, p := range []string{"docker", "br-", "veth", "virbr", "vmnet", "vboxnet", "vethernet", "virtualbox", "vmware", "bridge1", "podman", "cni"} {
		if strings.HasPrefix(n, p) {
			return true
		}
	}
	return false
}

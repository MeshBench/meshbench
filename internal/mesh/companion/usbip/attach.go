package usbip

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
)

// Import asks a server for a device as an operating system's own client does,
// and answers the connection its traffic then runs over, with the two numbers
// the kernel wants beside it.
func Import(ctx context.Context, server, busid string) (c *net.TCPConn, devid, speed uint32, err error) {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", server)
	if err != nil {
		return nil, 0, 0, err
	}
	c, ok := conn.(*net.TCPConn)
	if !ok {
		return nil, 0, 0, errors.New("the USB server did not answer over TCP")
	}
	be := binary.BigEndian
	req := make([]byte, 8+32)
	be.PutUint16(req[0:], version)
	be.PutUint16(req[2:], opReqImport)
	copy(req[8:], busid)
	rep := make([]byte, 8+deviceRecordBytes)
	if _, err = c.Write(req); err == nil {
		_, err = io.ReadFull(c, rep[:8])
	}
	if err == nil && be.Uint32(rep[4:]) != 0 {
		err = fmt.Errorf("the USB server has no device %s", busid)
	}
	if err == nil {
		_, err = io.ReadFull(c, rep[8:])
	}
	if err != nil {
		_ = c.Close()
		return nil, 0, 0, err
	}
	rec := rep[8:]
	return c, be.Uint32(rec[288:])<<16 | be.Uint32(rec[292:]), be.Uint32(rec[296:]), nil
}

// AttachScript is what an administrator's shell runs to hand Linux a device
// already imported, with that connection as its standard input. It is all the
// usbip command does after its own import, so that command need not be
// installed: the driver is part of the kernel. A password prompt's helper
// closes every other file it is given, which is why it is standard input.
func AttachScript(devid, speed uint32) string {
	return strings.Join([]string{
		"modprobe vhci-hcd || { echo '" + noDriver + "'; exit 1; }",
		"d=/sys/devices/platform/vhci_hcd.0",
		"free=",
		// Rows are: hub, port, state. State 4 is a port with nothing in it.
		`while read -r hub port state _; do if [ "$hub" = hs ] && [ "$state" = 004 ]; then free=$port; break; fi; done < $d/status`,
		`[ -n "$free" ] || { echo 'every virtual USB port is in use: unplug a node first'; exit 1; }`,
		fmt.Sprintf(`echo "$free 0 %d %d" > $d/attach`, devid, speed),
	}, "\n")
}

const noDriver = "this Linux kernel came without its USB/IP driver (vhci-hcd)"

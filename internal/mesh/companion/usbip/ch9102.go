package usbip

// CH9102 is the WCH USB-to-UART bridge a T-Beam carries. It is a CDC-ACM
// device, which every system has a driver for, and it answers its maker's own
// requests besides: Windows fetches the maker's driver by itself a few minutes
// after the first plug-in, and that one speaks nothing else.
const CH9102 = "ch9102"

// The CH9102 requests its maker's driver sends, from WCH's Linux driver.
const (
	chVersion  = 0x5F
	chSetLines = 0xA4
	chDTR      = 0x20
	chRTS      = 0x40
	// The version's two bytes: the silicon's revision, and its package. A
	// CH9102X says 9 for the package and a CH9102F anything else.
	chRevision = 0x40
	chPackageF = 0x08
)

// ch9102Control answers the bridge's vendor requests. Its lines arrive
// inverted, as they sit on the pins. Speed and framing are taken as set: the
// emulated chip reads its UART whatever the speed.
func (d *Device) ch9102Control(reqType, req byte, value uint16, length int) []byte {
	if reqType&0x80 != 0 {
		out := make([]byte, length)
		if req == chVersion {
			copy(out, []byte{chRevision, chPackageF})
		}
		return out
	}
	if req == chSetLines && d.Lines != nil {
		d.Lines(^value&chDTR != 0, ^value&chRTS != 0)
	}
	return nil
}

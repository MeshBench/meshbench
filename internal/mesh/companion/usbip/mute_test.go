package usbip

import "testing"

func TestAMutedDeviceCarriesNothing(t *testing.T) {
	d := &Device{}
	d.Mute(true)
	if n, err := d.Write([]byte("old")); n != 3 || err != nil {
		t.Fatalf("a muted write said %d, %v", n, err)
	}
	d.Mute(false)
	_, _ = d.Write([]byte("new"))
	if string(d.out) != "new" {
		t.Errorf("the host would read %q", d.out)
	}
}

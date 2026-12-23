package firmware

import (
	"testing"
	"time"
)

// A release build with its log off prints no panic. It started, stopped and
// started again every eight seconds, and its card said "running" throughout.
func TestABoardThatKeepsRestartingInSilenceIsReported(t *testing.T) {
	at := time.Unix(0, 0)
	w := CrashWatch{now: func() time.Time { return at }}
	boot := func(after time.Duration) {
		at = at.Add(after)
		_, _ = w.Write([]byte("ESP-ROM:esp32s3-20210327\r\nrst:0xc (RTC_SW_CPU_RST),boot:0x4 (SPI_FLASH_BOOT)\r\n"))
	}
	boot(0)
	boot(8 * time.Second)
	boot(8 * time.Second)
	if c := w.Crash(); c.Count != 0 {
		t.Errorf("two restarts are a reboot and a settings change, not a loop: %+v", c)
	}
	boot(8 * time.Second)
	boot(8 * time.Second)
	c := w.Crash()
	if !c.Quiet || c.Count != 4 || c.Last != "rst:0xc (RTC_SW_CPU_RST)" {
		t.Errorf("got %+v, want four silent restarts", c)
	}
	// Once it says why, that is what is reported.
	_, _ = w.Write([]byte("Guru Meditation Error: Core  0 panic'ed (LoadProhibited). \n"))
	if c := w.Crash(); c.Quiet || c.Count != 1 || c.Reason != "LoadProhibited" {
		t.Errorf("got %+v, want the one panic it explained", c)
	}
}

// A board restarted by hand now and again is not going round in circles.
func TestRestartsFarApartAreNotALoop(t *testing.T) {
	at := time.Unix(0, 0)
	w := CrashWatch{now: func() time.Time { return at }}
	for range 6 {
		at = at.Add(2 * time.Minute)
		_, _ = w.Write([]byte("rst:0xc (RTC_SW_CPU_RST),boot:0x4 (SPI_FLASH_BOOT)\n"))
	}
	if c := w.Crash(); c.Count != 0 {
		t.Errorf("restarts minutes apart were called a loop: %+v", c)
	}
}

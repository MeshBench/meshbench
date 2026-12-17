package emulated

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"

	"github.com/MeshBench/meshbench/internal/firmware/emulated/peripheral"
)

// Download is a board as it comes out of the box, held in its bootloader for
// a flasher: the chip booted with its download strap, on an empty flash, with
// the port a flasher talks to on a socket.
//
// What answers the flasher is the chip's own ROM, which Espressif's emulator
// runs: the same SYNC, the same stub upload, the same compressed writes and
// checksums a board on a cable answers. Nothing here pretends to be a
// bootloader. Only the ESP32-S3 is offered, because its ROM listens on its
// own USB Serial/JTAG, where a byte arrives as a byte; the original ESP32's
// listens on a UART that first measures the baud rate from the line, which
// the emulator does not model.
type Download struct {
	// Flash is the chip's flash, as a file: what the flasher wrote is here
	// once the emulator has stopped.
	Flash   string
	machine string
	dir     string
	out     io.Writer
	ctx     context.Context

	mu     sync.Mutex
	qemu   *exec.Cmd
	link   *peripheral.SerialLink
	done   chan struct{}
	booted int
}

// Booted counts the starts from flash rather than into the bootloader: a
// flasher's hard reset after writing is one.
func (d *Download) Booted() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.booted
}

// flashSize is the blank chip's flash: the largest any MeshCore S3 image
// declares in its header. The application stops when the chip is smaller
// than its header says - a Heltec V4 build asks for 16 MB, and an 8 MB chip
// asserted at boot - and accepts a larger one, so the largest is the size
// that starts every board's image.
const flashSize = 16 << 20

// CanDownload says whether a machine can be held in its bootloader here.
func CanDownload(machine string) error {
	if machine == "esp32s3" {
		return nil
	}
	return fmt.Errorf("only ESP32-S3 boards can be flashed from blank here: this one's ROM measures the line's baud rate before it listens, which the emulator does not model")
}

// StartDownload powers a blank chip up in download mode in dir, its flasher
// port pumped to out.
func StartDownload(ctx context.Context, machine, dir string, out io.Writer) (*Download, error) {
	if err := CanDownload(machine); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	flash := filepath.Join(dir, "flash.bin")
	if err := os.WriteFile(flash, bytes.Repeat([]byte{0xff}, flashSize), 0o644); err != nil {
		return nil, err
	}
	d := &Download{Flash: flash, machine: machine, dir: dir, out: out, ctx: ctx}
	return d, d.power(true)
}

// power starts the chip on its flash, into its bootloader or from flash.
func (d *Download) power(download bool) error {
	qemuBin, err := lookupTool("qemu-system-xtensa")
	if err != nil {
		return err
	}
	sock := filepath.Join(d.dir, "download.sock")
	_ = os.Remove(sock)
	log, err := os.OpenFile(filepath.Join(d.dir, "rom.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	// UART0 keeps the ROM's banner, which is what says how the chip came
	// up; the second UART is unused; the third port is the USB Serial/JTAG
	// the flasher talks to and the application's Serial lands on.
	args := []string{"-machine", d.machine, "-nographic", "-monitor", "none",
		"-drive", "file=" + d.Flash + ",if=mtd,format=raw"}
	if download {
		args = append(args, "-global", "driver="+d.machine+".gpio,property=strap_mode,value=0x0")
	}
	args = append(args,
		"-serial", "file:"+filepath.Join(d.dir, "uart0.log"), "-serial", "null",
		"-chardev", "socket,id=dl,path="+sock+",server=on,wait=off", "-serial", "chardev:dl")
	cmd := exec.CommandContext(d.ctx, qemuBin, args...)
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Start(); err != nil {
		_ = log.Close()
		return fmt.Errorf("firmware: starting the blank board: %w", err)
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); _ = log.Close(); close(done) }()
	d.mu.Lock()
	d.qemu, d.done = cmd, done
	d.link = peripheral.DialSerial(d.ctx, sock, d.out)
	if !download {
		d.booted++
	}
	d.mu.Unlock()
	return nil
}

// Reset is the chip's reset line released: it starts again on what its
// flash holds now, into the bootloader when download is set.
func (d *Download) Reset(download bool) error {
	d.off()
	return d.power(download)
}

// Write is what the flasher sends.
func (d *Download) Write(p []byte) error {
	d.mu.Lock()
	l := d.link
	d.mu.Unlock()
	_, err := l.Write(p)
	return err
}

// Stop powers the chip off; Flash then holds what was written.
func (d *Download) Stop() { d.off() }

func (d *Download) off() {
	d.mu.Lock()
	cmd, link, done := d.qemu, d.link, d.done
	d.qemu = nil
	d.mu.Unlock()
	if cmd == nil {
		return
	}
	_ = link.Close()
	if cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
	<-done
}

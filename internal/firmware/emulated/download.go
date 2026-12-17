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
	Flash string
	qemu  *exec.Cmd
	link  *peripheral.SerialLink
	once  sync.Once
	done  chan struct{}
}

// flashSize is the flash an out-of-the-box board in this family carries;
// every board MeshCore publishes an S3 image for has at least this.
const flashSize = 8 << 20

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
	qemuBin, err := lookupTool("qemu-system-xtensa")
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	flash := filepath.Join(dir, "flash.bin")
	if err := os.WriteFile(flash, bytes.Repeat([]byte{0xff}, flashSize), 0o644); err != nil {
		return nil, err
	}
	sock := filepath.Join(dir, "download.sock")
	_ = os.Remove(sock)
	log, err := os.Create(filepath.Join(dir, "rom.log"))
	if err != nil {
		return nil, err
	}
	// UART0 keeps the ROM's banner, which is what says the chip came up in
	// download mode; the second UART is unused; the third port is the USB
	// Serial/JTAG the flasher talks to.
	cmd := exec.CommandContext(ctx, qemuBin,
		"-machine", machine, "-nographic", "-monitor", "none",
		"-drive", "file="+flash+",if=mtd,format=raw",
		"-global", "driver="+machine+".gpio,property=strap_mode,value=0x0",
		"-serial", "file:"+filepath.Join(dir, "uart0.log"), "-serial", "null",
		"-chardev", "socket,id=dl,path="+sock+",server=on,wait=off", "-serial", "chardev:dl")
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Start(); err != nil {
		_ = log.Close()
		return nil, fmt.Errorf("firmware: starting the blank board: %w", err)
	}
	d := &Download{Flash: flash, qemu: cmd, done: make(chan struct{})}
	go func() { _ = cmd.Wait(); _ = log.Close(); close(d.done) }()
	d.link = peripheral.DialSerial(ctx, sock, out)
	return d, nil
}

// Write is what the flasher sends.
func (d *Download) Write(p []byte) error {
	_, err := d.link.Write(p)
	return err
}

// Stop powers the chip off; Flash then holds what was written.
func (d *Download) Stop() {
	d.once.Do(func() {
		_ = d.link.Close()
		if d.qemu.Process != nil {
			_ = d.qemu.Process.Kill()
		}
		<-d.done
	})
}

// Written reports whether the flash holds an application image now: an ESP32
// image starts with the byte 0xE9.
func (d *Download) Written() bool {
	f, err := os.Open(d.Flash)
	if err != nil {
		return false
	}
	defer f.Close()
	var b [1]byte
	_, _ = f.Read(b[:])
	return b[0] == 0xE9
}

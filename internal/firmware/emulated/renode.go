package emulated

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"github.com/MeshBench/meshbench/internal/firmware"
	"github.com/MeshBench/meshbench/internal/firmware/emulated/peripheral"
	"github.com/MeshBench/meshbench/internal/firmware/emulated/renode"
)

// renodeScript writes the machine description this node needs and the monitor
// script that boots it, and returns the script's path.
//
// Generated rather than kept as a file, because four of the values are
// per-node: the radio model's port, the console's port, the node's own working
// directory, and the image. A shared script would need all four passed in
// anyway.
func (e *EmulatedNode) renodeScript(conPort int, bridge string) (string, error) {
	// The radio's wiring goes in a platform description of its own rather than
	// into the script: these are declarations, and Renode's monitor does not
	// take declarations. Inlining them in the .resc left the machine without a
	// radio and the firmware waiting on a chip that was never there.
	// Renode's platform description wants the two halves of the address
	// separately. An empty bridge leaves the peripheral with no engine, which
	// is a node that answers its own firmware and hears nobody.
	engineHost, enginePort := "", 0
	if host, port, err := net.SplitHostPort(bridge); err == nil {
		engineHost = host
		enginePort, _ = strconv.Atoi(port)
	}

	repl := filepath.Join(e.Dir, "node.repl")
	// The radio, then whatever else the board has on its second controller.
	// A display is not on the radio's: both boards that carry one put it on the
	// Arduino core's SPI1, which is the controller EasyDMASPI declares.
	wiring := fmt.Sprintf(`%s
%s%slora: Radio.VirtualSX1262 @ spiwires %d
    engineHost: "%s"
    enginePort: %d
    IRQ -> %s@%d

%s:
    %d -> lora@0
`, renode.EasyDMASPI(e.SPIBase), renode.RadioSPI(e.SPIBase), renode.Wires(e.SPIBase, e.RadioSCK, e.PanelSCK,
		e.PanelCS != 0 && renode.HasPanel(e.SPIBase, e.PanelPort, e.PanelWidth, e.PanelHgt)),
		renode.RadioAt(e.RadioSCK), engineHost, enginePort, e.IrqPort,
		e.IrqPin, e.NssPort, e.NssPin)
	// A colour panel has a select line of its own; an I2C display has an
	// address instead.
	if e.PanelCS != 0 {
		wiring += renode.Panel(e.SPIBase, e.PanelSCK, e.PanelPort, e.PanelWidth, e.PanelHgt,
			e.PanelCS, e.PanelDC, e.NssPort)
	} else {
		wiring += renode.Oled(e.PanelPort, e.PanelAddr, e.PanelWidth, e.PanelHgt, e.PanelOffset)
	}
	wiring += renode.Inputs(e.ButtonPort, e.HasMeter, e.ConsoleOnUSB, e.LampPins)
	wiring += renode.Air(e.AirPort)
	wiring += qspiWiring(e.QSPI)
	if err := os.WriteFile(repl, []byte(wiring), 0o644); err != nil {
		return "", err
	}

	// Inputs the board holds high in copper. Driven from the monitor rather
	// than the platform description because a .repl says how things are wired,
	// not what level a pin sits at.
	idle := ""
	for _, p := range e.IdleHighPins {
		idle += fmt.Sprintf("%s OnGPIO %d true\n", p.Port, p.Pin)
	}

	flash, err := e.renodeFlash()
	if err != nil {
		return "", err
	}
	flash += e.resetMacro(idle)

	script := filepath.Join(e.Dir, "node.resc")
	// The host has to be included before the controller: Renode compiles each
	// of these on its own, so a file can only see what came before it.
	body := fmt.Sprintf(`i @%[1]s/peripherals/VirtualSX1262Lib.cs
i @%[1]s/peripherals/VirtualSX1262Engine.cs
i @%[1]s/peripherals/BoardRam.cs
i @%[1]s/peripherals/VirtualSX1262.cs
i @%[1]s/peripherals/MeshBenchTerminal.cs
i @%[1]s/peripherals/MeshBenchInputs.cs
i @%[1]s/peripherals/MeshBenchPanel.cs
i @%[1]s/peripherals/MeshBenchOled.cs
i @%[1]s/peripherals/NRF52840_Temp.cs
i @%[1]s/peripherals/NRF52840_PWM.cs
i @%[1]s/peripherals/NRF52840_MWU.cs
i @%[1]s/peripherals/NRF52840_Clock.cs
i @%[1]s/peripherals/NRF52840_RealTimeCounter.cs
i @%[1]s/peripherals/NRF52840_TimerCounter.cs
i @%[1]s/peripherals/NRF52840_Interconnect.cs
i @%[1]s/peripherals/NRF52840_RadioPacket.cs
i @%[1]s/peripherals/NRF52840_BluetoothRadio.cs
i @%[1]s/peripherals/NRF52840_CCM.cs
i @%[1]s/peripherals/MeshBenchBleAir.cs
i @%[1]s/peripherals/NRF52840_SAADC.cs
i @%[1]s/peripherals/NRF52840_LPCOMP.cs
i @%[1]s/peripherals/MeshBenchSpiWires.cs
i @%[1]s/peripherals/NRF52840_SerialBytes.cs
i @%[1]s/peripherals/NRF52840_TWIM.cs
i @%[1]s/peripherals/FlashWear.cs
i @%[1]s/peripherals/PowerCut.cs
i @%[1]s/peripherals/NRF52840_NVMC.cs
i @%[1]s/peripherals/NRF52840_NoMemory.cs
i @%[1]s/peripherals/NRF52840_QSPI.cs
i @%[1]s/peripherals/CryptoCellSymmetric.cs
i @%[1]s/peripherals/NRF52840_CryptoCell.cs
i @%[1]s/peripherals/UsbdRegisters.cs
i @%[1]s/peripherals/UsbCdcHost.cs
i @%[1]s/peripherals/NRF52840_USBD.cs
i @%[1]s/peripherals/NRF52840_GpioLatch.cs

mach create "%[2]s"
machine LoadPlatformDescription @%[3]s
machine LoadPlatformDescription @%[1]s/ficr.repl
machine LoadPlatformDescription @%[1]s/uicr.repl
machine LoadPlatformDescription @%[1]s/temp.repl
machine LoadPlatformDescription @%[1]s/pwm.repl
machine LoadPlatformDescription @%[1]s/mwu.repl
sysbus Unregister sysbus.clock
machine LoadPlatformDescription @%[1]s/clock.repl
sysbus Unregister sysbus.radio
machine LoadPlatformDescription @%[1]s/bluetooth.repl
sysbus Unregister sysbus.rtc0
sysbus Unregister sysbus.rtc1
sysbus Unregister sysbus.rtc2
sysbus Unregister sysbus.timer0
sysbus Unregister sysbus.timer1
sysbus Unregister sysbus.timer2
sysbus Unregister sysbus.timer3
sysbus Unregister sysbus.timer4
sysbus Unregister sysbus.ppi
machine LoadPlatformDescription @%[1]s/timekeeping.repl
machine LoadPlatformDescription @%[1]s/saadc.repl
machine LoadPlatformDescription @%[1]s/lpcomp.repl
sysbus Unregister sysbus.twi0
sysbus Unregister sysbus.twi1
machine LoadPlatformDescription @%[1]s/twim.repl
machine LoadPlatformDescription @%[1]s/nvmc.repl
machine LoadPlatformDescription @%[1]s/nomemory.repl
machine LoadPlatformDescription @%[1]s/cryptocell.repl
machine LoadPlatformDescription @%[1]s/usbd.repl
machine LoadPlatformDescription @%[1]s/gpiolatch.repl
%[6]smachine LoadPlatformDescription @%[4]s

%[5]s
%[9]s%[11]s Connect
%[8]s%[7]s%[10]s`, renode.Path(SupportDir()), firmware.SafeNodeName(e.NodeName), renode.Path(e.Platform), renode.Path(repl), flash,
		renode.UnregisterStockSPI(), renode.RenodeTrace(),
		renode.ConsoleTerminal(conPort, e.ConsoleOnUSB), idle, e.renodeStart(), renode.RadioPath)
	if err := os.WriteFile(script, []byte(body), 0o644); err != nil {
		return "", err
	}
	return script, nil
}

// EnvRenodeLockstep runs an emulated board from the engine's ticks, a
// millisecond of virtual time per millisecond asked for, rather than letting
// it run free on the host clock. Named for Renode, where it came first; an
// ESP32 under QEMU is held by the same switch (see qemuLockstep).
const EnvRenodeLockstep = "MESHBENCH_RENODE_LOCKSTEP"

// EnvRenodeQuantum overrides how much virtual time a board in lockstep runs
// between synchronisations, as Renode spells a time ("0.001" is a millisecond).
const EnvRenodeQuantum = "MESHBENCH_RENODE_QUANTUM"

// startRenode boots this node's script, and holds its console open.
func (e *EmulatedNode) startRenode(ctx context.Context, bridge string) error {
	renodeBin, err := lookupTool("renode")
	if err != nil {
		return err
	}
	if why := SupportMissing(); why != "" {
		return fmt.Errorf("%s cannot start under Renode: %s", e.NodeName, why)
	}
	conPort, err := e.consolePort(ctx)
	if err != nil {
		return err
	}
	script, err := e.renodeScript(conPort, bridge)
	if err != nil {
		return err
	}
	log, err := e.openRenodeLogs(conPort)
	if err != nil {
		return err
	}
	// Renode has its own hold on it from the moment it starts.
	defer func() { _ = log.Close() }()
	// Renode's monitor reads commands from standard input, and a monitor at
	// end of file quits. With nothing on stdin it ran the script, reached the
	// end and shut the machine down about four hundred milliseconds later -
	// long enough to look like a node that booted and then died on its own.
	// The pipe is never written to; it exists to stay open.
	stdin, hold, err := os.Pipe()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, renodeBin,
		"--disable-xwt", "--console", "-e", "include @"+renode.Path(script))
	cmd.Stdin = stdin
	cmd.Env = e.radioEnv
	cmd.Stdout, cmd.Stderr = log, log
	if e.qemu, err = startProcess(cmd); err != nil {
		_, _ = hold.Close(), stdin.Close()
		return err
	}
	_ = stdin.Close()
	e.renodeStdin = hold
	if conPort != 0 {
		e.serial = peripheral.DialSerial(ctx, fmt.Sprintf("127.0.0.1:%d", conPort), e.console)
	}
	return nil
}

// openRenodeLogs makes the two files a running node writes, and points the
// console at the one the board's own words go in.
//
// Renode's own output is the peripherals it could not load, the properties it
// refused and the reason it exited; the board's is what the firmware printed.
// console.log is created whether or not anything will reach it, because a board
// that said nothing and a node that never started are different answers and a
// missing file gives the same one for both.
func (e *EmulatedNode) openRenodeLogs(conPort int) (*os.File, error) {
	log, err := os.Create(filepath.Join(e.Dir, emulatorLogName))
	if err != nil {
		return nil, err
	}
	conLog, err := os.Create(filepath.Join(e.Dir, consoleLogName))
	if err != nil {
		_ = log.Close()
		return nil, err
	}
	if conPort != 0 {
		e.console = firmware.NewConsoleSink(conLog)
	} else {
		_ = conLog.Close()
	}
	return log, nil
}

// consolePort is where this node publishes its serial port.
//
// A board printing over USB used to get zero here, because nothing modelled the
// part's USB device controller and a terminal on the UART instead would publish
// a port that answers nothing - on some of these boards that UART is the
// receiver's, so it would not even be quiet. NRF52840_USBD is that model, and
// the terminal now goes wherever the board's firmware put Serial.
//
// The port is asked of the kernel and given up again rather than picked from a
// range: a range collides with whatever else the machine is doing, and Renode's
// terminal takes the port it is given and has no way to report one it chose
// itself. The gap between closing this listener and Renode opening the port is a
// race in principle; losing it costs a node that fails to start rather than one
// that starts wrong.
func (e *EmulatedNode) consolePort(ctx context.Context) (int, error) {
	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return 0, fmt.Errorf("firmware: finding a port for the node's console: %w", err)
	}
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		_ = ln.Close()
		return 0, fmt.Errorf("firmware: a TCP listener answered with a %T", ln.Addr())
	}
	return addr.Port, ln.Close()
}

// Renode's nRF52840 declares exactly one SPI controller, and models only its
// legacy register interface.
//
// Firmware on these boards drives the EasyDMA half instead, so transfers go to
// registers that are not there, reads come back zero and EVENTS_END never
// arrives. The two addresses that look like the other controllers - 0x40003000
// and 0x40004000 - are the TWI blocks, which this script already replaces.

// resetMacro is what Renode runs after a reset the firmware asks for -
// SYSRESETREQ, or the watchdog. Renode resets every peripheral and then runs
// the macro; with none registered the core was left where it stopped and the
// board sat dead. An OTA apply is exactly that reset: the application reboots
// so Stage0 can copy the staged image in.
//
// The core's own reset fetches SP and PC from the vector table, so the macro
// only points that table at zero and puts back what the reset cleared: the
// factory registers, and the inputs held high in copper (a button read low at
// boot is a button held down). It must not set PC itself: a vector carries the
// Thumb bit, and written as PC it faults the first instruction with INVSTATE.
// Flash is not reloaded, so what the firmware wrote survives the reboot.
func (e *EmulatedNode) resetMacro(idle string) string {
	return "macro reset\n\"\"\"\ncpu VectorTableOffset 0x0\n" + e.ficrWrites() + idle + "\"\"\"\n"
}

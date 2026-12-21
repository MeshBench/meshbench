//
// CLOCK — the nRF52840 clock controller, including the calibration timer.
//
// Renode ships an NRF_CLOCK and it is partial. It starts the oscillators, which
// is enough for most firmware, and it has no calibration timer. The SoftDevice
// uses that timer: it calibrates the internal low-frequency RC oscillator on a
// schedule, and on the way through initialisation it stops the timer and waits
// for the stop to be acknowledged:
//
//     bc58: str.w r7, [r4, #0x018]   ; TASKS_CTSTOP
//     bc5c: ldr.w r0, [r4, #0x12c]   ; EVENTS_CTSTOPPED
//     bc60: cmp   r0, #0
//     bc62: beq.n 0xbc5c             ; forever
//
// An event that never arrives, from a task that went nowhere. This replaces
// Renode's model rather than extending it, because a peripheral can only be
// registered once at an address.
//
// Every task completes immediately. Real oscillators take time to settle -
// about 400 us for the crystal - and modelling that would mean a timing model
// that has to agree with the one in internal/rf. It does not: the firmware
// polls these, so completing at once is early rather than wrong, and the RF
// engine owns everything about timing that a result depends on.
//
using Antmicro.Renode.Core;
using Antmicro.Renode.Logging;
using Antmicro.Renode.Core.Structure.Registers;
using Antmicro.Renode.Peripherals.Bus;
using Antmicro.Renode.Time;
using Antmicro.Renode.Peripherals.Timers;
using Antmicro.Renode.Time;

namespace Antmicro.Renode.Peripherals.Miscellaneous
{
    public class NRF52840_Clock : BasicDoubleWordPeripheral, IKnownSize
    {
        public NRF52840_Clock(IMachine machine) : base(machine)
        {
            // The calibration timer really does time out, periodically, and
            // that matters more than it looks. POWER_CLOCK is often the only
            // interrupt a SoftDevice leaves enabled while it idles, so CTTO is
            // what brings the CPU back out of WFE. Stubbing the timer to
            // complete instantly and never fire again leaves an idle machine
            // with nothing at all to wake it.
            //
            // CTIV counts quarter-seconds, so the timer runs at 4 Hz and the
            // limit is the interval itself.
            calTimer = new LimitTimer(machine.ClockSource, 4, this, "ctto",
                                      limit: 1, eventEnabled: true,
                                      direction: Direction.Ascending,
                                      enabled: false, workMode: WorkMode.Periodic);
            calTimer.LimitReached += () =>
            {
                calTimerTimeout.Value = true;
                UpdateInterrupt();
            };

            DefineRegisters();
            Reset();
            booted = true;
        }

        public long Size => 0x1000;
        public GPIO IRQ { get; } = new GPIO();

        private void DefineRegisters()
        {
            Registers.HfClkStart.Define(this)
                .WithValueField(0, 32, FieldMode.Write, writeCallback: (_, __) =>
                {
                    hfclkRunning = true;
                    hfclkStarted.Value = true;
                    UpdateInterrupt();
                }, name: "TASKS_HFCLKSTART");

            Registers.HfClkStop.Define(this)
                .WithValueField(0, 32, FieldMode.Write,
                                writeCallback: (_, __) => hfclkRunning = false,
                                name: "TASKS_HFCLKSTOP");

            Registers.LfClkStart.Define(this)
                .WithValueField(0, 32, FieldMode.Write, writeCallback: (_, __) =>
                {
                    lfclkRunning = true;
                    lfclkStarted.Value = true;
                    UpdateInterrupt();
                }, name: "TASKS_LFCLKSTART");

            Registers.LfClkStop.Define(this)
                .WithValueField(0, 32, FieldMode.Write,
                                writeCallback: (_, __) => lfclkRunning = false,
                                name: "TASKS_LFCLKSTOP");

            // Calibration of the internal RC oscillator against the crystal.
            Registers.Calibrate.Define(this)
                .WithValueField(0, 32, FieldMode.Write, writeCallback: (_, __) =>
                {
                    calibrationDone.Value = true;
                    UpdateInterrupt();
                }, name: "TASKS_CAL");

            // The calibration timer: the piece Renode's model does not have.
            Registers.CalTimerStart.Define(this)
                .WithValueField(0, 32, FieldMode.Write, writeCallback: (_, __) =>
                {
                    calTimerStarted.Value = true;
                    calTimer.Limit = calTimerInterval == 0 ? 1 : calTimerInterval;
                    calTimer.Enabled = true;
                    UpdateInterrupt();
                }, name: "TASKS_CTSTART");

            Registers.CalTimerStop.Define(this)
                .WithValueField(0, 32, FieldMode.Write, writeCallback: (_, __) =>
                {
                    calTimer.Enabled = false;
                    calTimerStopped.Value = true;
                    UpdateInterrupt();
                }, name: "TASKS_CTSTOP");

            Registers.HfClkStarted.Define(this)
                .WithFlag(0, out hfclkStarted, name: "EVENTS_HFCLKSTARTED")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.LfClkStarted.Define(this)
                .WithFlag(0, out lfclkStarted, name: "EVENTS_LFCLKSTARTED")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            // POWER's brown-out warning. A bench supply does not sag, so it
            // never fires; Nordic's SoftDevice reads it on every pass of its
            // idle loop, and with no register here each read was a warning.
            Registers.PowerFailWarning.Define(this)
                .WithFlag(0, name: "EVENTS_POFWARN");
            Registers.CalibrationDone.Define(this)
                .WithFlag(0, out calibrationDone, name: "EVENTS_DONE")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.CalTimerTimeout.Define(this)
                .WithFlag(0, out calTimerTimeout, name: "EVENTS_CTTO")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.CalTimerStarted.Define(this)
                .WithFlag(0, out calTimerStarted, name: "EVENTS_CTSTARTED")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.CalTimerStopped.Define(this)
                .WithFlag(0, out calTimerStopped, name: "EVENTS_CTSTOPPED")
                .WithWriteCallback((_, __) => UpdateInterrupt());

            // POWER shares this address block and this interrupt line with
            // CLOCK, and its three USB events are what start a CDC console: the
            // TinyUSB port reads USBREGSTATUS on the way up and enables the
            // controller only if VBUS is there, then waits for power-ready
            // before it pulls D+ up.
            //
            // Both are true from reset, because an emulated board is a board on
            // a bench with a cable in it. Presenting a cable that is not there
            // would be the wrong lie; presenting none at all is what left these
            // boards with no console.
            Registers.UsbDetected.Define(this, 1)
                .WithFlag(0, out usbDetected, name: "EVENTS_USBDETECTED")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.UsbRemoved.Define(this)
                .WithFlag(0, out usbRemoved, name: "EVENTS_USBREMOVED")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.UsbPowerReady.Define(this, 1)
                .WithFlag(0, out usbPowerReady, name: "EVENTS_USBPWRRDY")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.UsbRegStatus.Define(this)
                .WithValueField(0, 32, FieldMode.Read,
                                valueProviderCallback: _ => VBusDetected | OutputReady,
                                name: "USBREGSTATUS");

            Registers.InterruptEnableSet.Define(this)
                .WithValueField(0, 32, FieldMode.Read | FieldMode.Set,
                                writeCallback: (_, value) => interruptEnabled |= (uint)value,
                                valueProviderCallback: _ => interruptEnabled,
                                name: "INTENSET")
                .WithWriteCallback((_, __) => UpdateInterrupt());

            Registers.InterruptEnableClear.Define(this)
                .WithValueField(0, 32, FieldMode.Read | FieldMode.WriteOneToClear,
                                writeCallback: (_, value) => interruptEnabled &= ~(uint)value,
                                valueProviderCallback: _ => interruptEnabled,
                                name: "INTENCLR")
                .WithWriteCallback((_, __) => UpdateInterrupt());

            Registers.HfClkRun.Define(this)
                .WithValueField(0, 32, FieldMode.Read,
                                valueProviderCallback: _ => hfclkRunning ? 1u : 0u,
                                name: "HFCLKRUN");
            // Bit 16 is "running", bit 0 is "the crystal rather than the RC".
            Registers.HfClkStat.Define(this)
                .WithValueField(0, 32, FieldMode.Read,
                                valueProviderCallback: _ => hfclkRunning ? 0x10001u : 0u,
                                name: "HFCLKSTAT");
            Registers.LfClkRun.Define(this)
                .WithValueField(0, 32, FieldMode.Read,
                                valueProviderCallback: _ => lfclkRunning ? 1u : 0u,
                                name: "LFCLKRUN");
            Registers.LfClkStat.Define(this)
                .WithValueField(0, 32, FieldMode.Read,
                                valueProviderCallback: _ => lfclkRunning ? (0x10000u | lfclkSource) : 0u,
                                name: "LFCLKSTAT");
            Registers.LfClkSrcCopy.Define(this)
                .WithValueField(0, 32, FieldMode.Read,
                                valueProviderCallback: _ => lfclkSource,
                                name: "LFCLKSRCCOPY");
            Registers.LfClkSrc.Define(this)
                .WithValueField(0, 32,
                                writeCallback: (_, value) => lfclkSource = (uint)value & 0x3,
                                valueProviderCallback: _ => lfclkSource,
                                name: "LFCLKSRC");
            Registers.CalTimerInterval.Define(this)
                .WithValueField(0, 32,
                                writeCallback: (_, value) => calTimerInterval = (uint)value,
                                valueProviderCallback: _ => calTimerInterval,
                                name: "CTIV");

            // POWER shares this block with CLOCK. Its general-purpose
            // retention registers are how an application tells the
            // bootloader what to do after the reset it asks for - 0xA8 is
            // "start Bluetooth DFU" - so, as on silicon, a soft reset keeps
            // them; they are plain fields rather than registers for that
            // reason. RESETREAS says the last reset was the one the firmware
            // asked for, which the bootloader reads before trusting them.
            Registers.ResetReason.Define(this)
                .WithValueField(0, 32,
                                writeCallback: (_, value) => resetReason &= ~(uint)value,
                                valueProviderCallback: _ => resetReason,
                                name: "RESETREAS");
            Registers.GpRegRet.Define(this)
                .WithValueField(0, 8,
                                writeCallback: (_, value) =>
                                {
                                    gpregret[0] = (byte)value;
                                    this.Log(LogLevel.Info, "GPREGRET = 0x{0:X2}", gpregret[0]);
                                },
                                valueProviderCallback: _ => gpregret[0],
                                name: "GPREGRET");
            Registers.GpRegRet2.Define(this)
                .WithValueField(0, 8,
                                writeCallback: (_, value) => gpregret[1] = (byte)value,
                                valueProviderCallback: _ => gpregret[1],
                                name: "GPREGRET2");
        }

        // A reset the firmware asks for resets every peripheral, and the
        // registers are only half of this one: the plain fields and the IRQ
        // line are not in the collection. Left set, they carried an enabled
        // interrupt through the reboot, which fired into a handler the driver
        // had not installed yet and hard-faulted the board before it booted.
        public override void Reset()
        {
            base.Reset();
            if(booted)
            {
                resetReason |= SoftResetBit;
            }
            calTimer.Reset();
            hfclkRunning = lfclkRunning = false;
            interruptEnabled = lfclkSource = calTimerInterval = 0;
            IRQ.Unset();
        }

        // The USB regulator starts whenever the USB controller is switched on
        // with VBUS present, and says so again with USBPWRRDY. An application
        // a bootloader jumps into finds the event the bootloader's own start
        // raised long since cleared, and pulls D+ up only on a fresh one: on
        // the real chip it gets one from its own enable, so it gets one here.
        public void UsbRegulatorStarted()
        {
            usbPowerReady.Value = true;
            UpdateInterrupt();
        }

        private void UpdateInterrupt()
        {
            var pending =
                (hfclkStarted.Value ? HfClkStartedBit : 0u) |
                (lfclkStarted.Value ? LfClkStartedBit : 0u) |
                (calibrationDone.Value ? DoneBit : 0u) |
                (calTimerTimeout.Value ? CtToBit : 0u) |
                (calTimerStarted.Value ? CtStartedBit : 0u) |
                (calTimerStopped.Value ? CtStoppedBit : 0u) |
                (usbDetected.Value ? UsbDetectedBit : 0u) |
                (usbRemoved.Value ? UsbRemovedBit : 0u) |
                (usbPowerReady.Value ? UsbPowerReadyBit : 0u);
            IRQ.Set((pending & interruptEnabled) != 0);
        }

        private const uint HfClkStartedBit = 1u << 0;
        private const uint LfClkStartedBit = 1u << 1;
        private const uint DoneBit = 1u << 3;
        private const uint CtToBit = 1u << 4;
        private const uint CtStartedBit = 1u << 10;
        private const uint CtStoppedBit = 1u << 11;
        private const uint UsbDetectedBit = 1u << 7;
        private const uint UsbRemovedBit = 1u << 8;
        private const uint UsbPowerReadyBit = 1u << 9;
        private const uint VBusDetected = 1u << 0;
        private const uint OutputReady = 1u << 1;

        private IFlagRegisterField hfclkStarted, lfclkStarted, calibrationDone;
        private IFlagRegisterField calTimerTimeout, calTimerStarted, calTimerStopped;
        private IFlagRegisterField usbDetected, usbRemoved, usbPowerReady;
        private bool hfclkRunning, lfclkRunning;
        private readonly LimitTimer calTimer;
        private uint interruptEnabled, lfclkSource, calTimerInterval;

        // SREQ: the reset was the firmware's own, by SYSRESETREQ.
        private const uint SoftResetBit = 1u << 2;
        private readonly byte[] gpregret = new byte[2];
        private uint resetReason;
        private bool booted;

        private enum Registers : long
        {
            HfClkStart = 0x000,
            HfClkStop = 0x004,
            LfClkStart = 0x008,
            LfClkStop = 0x00C,
            Calibrate = 0x010,
            CalTimerStart = 0x014,
            CalTimerStop = 0x018,
            HfClkStarted = 0x100,
            LfClkStarted = 0x104,
            PowerFailWarning = 0x108,
            CalibrationDone = 0x10C,
            CalTimerTimeout = 0x110,
            UsbDetected = 0x11C,
            UsbRemoved = 0x120,
            UsbPowerReady = 0x124,
            CalTimerStarted = 0x128,
            CalTimerStopped = 0x12C,
            InterruptEnableSet = 0x304,
            InterruptEnableClear = 0x308,
            HfClkRun = 0x408,
            HfClkStat = 0x40C,
            LfClkRun = 0x414,
            LfClkStat = 0x418,
            LfClkSrcCopy = 0x41C,
            UsbRegStatus = 0x438,
            LfClkSrc = 0x518,
            ResetReason = 0x400,
            GpRegRet = 0x51C,
            GpRegRet2 = 0x520,
            CalTimerInterval = 0x538,
        }
    }
}

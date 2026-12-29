//
// SAADC — the nRF52840's analogue-to-digital converter.
//
// Renode's nRF52840 platform does not model it, and MeshCore's published nRF52
// builds read the battery through it during start-up. Without it the firmware
// starts a conversion and spins on EVENTS_STARTED for ever:
//
//     72548: str   r6, [r1, #0]         ; TASKS_START
//     7254a: ldr.w r3, [r0, #0x100]     ; EVENTS_STARTED
//     7254e: cmp   r3, #0
//     72550: beq.n 0x7254a
//
// The conversion result goes to RAM by EasyDMA rather than through a register,
// so a model that only sets the events leaves the firmware reading whatever was
// in the buffer. It writes the samples too.
//
// Each analogue input reads its own value. The workbench sets the one the
// board's cell is on; every other input reads as a pin held at the supply by
// its pull-up, which is what an idle input on these boards is. One value for
// every input was wrong in a way that mattered: the RAK companion reads a
// second button on AIN7 as pressed below 20 counts, saw the cell's reading
// there, took it for a long press at boot and dropped into its rescue console.
//
using Antmicro.Renode.Core;
using Antmicro.Renode.Core.Structure.Registers;
using Antmicro.Renode.Logging;
using Antmicro.Renode.Peripherals.Bus;
using Antmicro.Renode.Peripherals.Miscellaneous;

namespace Antmicro.Renode.Peripherals.Analog
{
    // IMeshBenchMeter is how the input channel reaches Sample without knowing
    // which converter a board has. Declared in MeshBenchInputs.cs, which the
    // node's script includes first, because Renode compiles each of these on
    // its own and a file can only see what came before it.
    public class NRF52840_SAADC : BasicDoubleWordPeripheral, IKnownSize, IMeshBenchMeter
    {
        public NRF52840_SAADC(IMachine machine) : base(machine)
        {
            this.machine = machine;
            DefineRegisters();
            Reset();
        }

        public long Size => 0x1000;
        public GPIO IRQ { get; } = new GPIO();

        // InputVolts is an input's level at the pin: full scale is the 3.0 V
        // range every board here reads its cell in.
        public double InputVolts(int input) => inputs[input] * 3.0 / 4096;
        public event System.Action<int> InputChanged;

        // SetInput is what an analogue input reads, in 12-bit counts. The input
        // is AIN0 to AIN7, the number the channel's PSELP names less one.
        public void SetInput(int input, uint raw)
        {
            if(input >= 0 && input < inputs.Length)
            {
                inputs[input] = raw;
                InputChanged?.Invoke(input);
            }
        }

        private void DefineRegisters()
        {
            for(var n = 0; n < channelSelect.Length; n++)
            {
                var ch = n;
                RegistersCollection.DefineRegister(ChannelBase + ch * ChannelStride)
                    .WithValueField(0, 5, writeCallback: (_, v) => channelSelect[ch] = (uint)v,
                                    valueProviderCallback: _ => channelSelect[ch], name: "CH.PSELP")
                    .WithReservedBits(5, 27);
                RegistersCollection.DefineRegister(ChannelBase + ch * ChannelStride + 4)
                    .WithValueField(0, 32, name: "CH.PSELN");
                RegistersCollection.DefineRegister(ChannelBase + ch * ChannelStride + 8)
                    .WithValueField(0, 32, writeCallback: (_, v) => channelConfig[ch] = (uint)v,
                                    valueProviderCallback: _ => channelConfig[ch], name: "CH.CONFIG");
            }
            RegistersCollection.DefineRegister(ResolutionRegister)
                .WithValueField(0, 3, writeCallback: (_, v) => resolution = (uint)v,
                                valueProviderCallback: _ => resolution, name: "RESOLUTION")
                .WithReservedBits(3, 29);

            Registers.Start.Define(this)
                .WithValueField(0, 32, FieldMode.Write, writeCallback: (_, __) =>
                {
                    started.Value = true;
                    UpdateInterrupt();
                }, name: "TASKS_START");

            Registers.Sample.Define(this)
                .WithValueField(0, 32, FieldMode.Write, writeCallback: (_, __) =>
                {
                    WriteSamples();
                    end.Value = true;
                    UpdateInterrupt();
                }, name: "TASKS_SAMPLE");

            Registers.Stop.Define(this)
                .WithValueField(0, 32, FieldMode.Write, writeCallback: (_, __) =>
                {
                    stopped.Value = true;
                    UpdateInterrupt();
                }, name: "TASKS_STOP");

            Registers.Calibrate.Define(this)
                .WithValueField(0, 32, FieldMode.Write, writeCallback: (_, __) =>
                {
                    calibrateDone.Value = true;
                    UpdateInterrupt();
                }, name: "TASKS_CALIBRATEOFFSET");

            Registers.Started.Define(this).WithFlag(0, out started, name: "EVENTS_STARTED")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.End.Define(this).WithFlag(0, out end, name: "EVENTS_END")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.Done.Define(this).WithFlag(0, out done, name: "EVENTS_DONE")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.ResultDone.Define(this).WithFlag(0, out resultDone, name: "EVENTS_RESULTDONE")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.CalibrateDone.Define(this).WithFlag(0, out calibrateDone, name: "EVENTS_CALIBRATEDONE")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.Stopped.Define(this).WithFlag(0, out stopped, name: "EVENTS_STOPPED")
                .WithWriteCallback((_, __) => UpdateInterrupt());

            // INTEN is the whole mask in one write, where the other two set and
            // clear bits of it. Zephyr's driver uses it, and sleeps on the
            // interrupt it asked for.
            Registers.InterruptEnable.Define(this)
                .WithValueField(0, 32, writeCallback: (_, v) => interruptEnabled = (uint)v,
                                valueProviderCallback: _ => interruptEnabled, name: "INTEN")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.InterruptEnableSet.Define(this)
                .WithValueField(0, 32, FieldMode.Read | FieldMode.Set,
                                writeCallback: (_, value) => interruptEnabled |= (uint)value,
                                valueProviderCallback: _ => interruptEnabled, name: "INTENSET")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.InterruptEnableClear.Define(this)
                .WithValueField(0, 32, FieldMode.Read | FieldMode.WriteOneToClear,
                                writeCallback: (_, value) => interruptEnabled &= ~(uint)value,
                                valueProviderCallback: _ => interruptEnabled, name: "INTENCLR")
                .WithWriteCallback((_, __) => UpdateInterrupt());

            Registers.Status.Define(this)
                .WithValueField(0, 32, FieldMode.Read, valueProviderCallback: _ => 0, name: "STATUS");
            Registers.Enable.Define(this)
                .WithValueField(0, 32, writeCallback: (_, v) => enabled = v != 0,
                                valueProviderCallback: _ => enabled ? 1u : 0u, name: "ENABLE");

            Registers.ResultPointer.Define(this)
                .WithValueField(0, 32, writeCallback: (_, v) => resultPointer = (uint)v,
                                valueProviderCallback: _ => resultPointer, name: "RESULT.PTR");
            Registers.ResultMaxCount.Define(this)
                .WithValueField(0, 32, writeCallback: (_, v) => resultMaxCount = (uint)v,
                                valueProviderCallback: _ => resultMaxCount, name: "RESULT.MAXCNT");
            Registers.ResultAmount.Define(this)
                .WithValueField(0, 32, FieldMode.Read,
                                valueProviderCallback: _ => resultAmount, name: "RESULT.AMOUNT");
        }

        // EasyDMA: the samples land in RAM, and the firmware reads them there.
        private void WriteSamples()
        {
            if(resultPointer == 0 || resultMaxCount == 0)
            {
                return;
            }
            // The channels a scan converts, in order: those with an input
            // selected, PSELP 1 to 8 being AIN0 to AIN7, 9 the chip's own
            // supply and 13 a fifth of its high-voltage one.
            var scan = new System.Collections.Generic.List<int>();
            for(var ch = 0; ch < channelSelect.Length; ch++)
            {
                var sel = channelSelect[ch];
                if((sel >= 1 && sel <= 8) || sel == SupplySelect || sel == HighSupplySelect)
                {
                    scan.Add(ch);
                }
            }
            for(var i = 0; i < resultMaxCount; i++)
            {
                var raw = scan.Count == 0 ? 0u : Reading(scan[i % scan.Count]);
                machine.SystemBus.WriteWord(resultPointer + (ulong)i * 2, (ushort)AtResolution(raw));
            }
            resultAmount = resultMaxCount;
            resultDone.Value = true;
            done.Value = true;
        }

        // Reading is one channel in 12-bit counts. An input is held in counts
        // already. The supply is a voltage, so how it reads depends on the gain
        // and reference the firmware chose: Meshtastic measures it before
        // anything else and waits, blinking a lamp, until it is a safe one.
        // Reading nothing there kept it waiting for good, silent on every
        // nRF52 board.
        private uint Reading(int ch)
        {
            var sel = channelSelect[ch];
            if(sel <= 8)
            {
                return inputs[sel - 1];
            }
            var volts = sel == SupplySelect ? SupplyVolts : SupplyVolts / 5;
            var config = channelConfig[ch];
            var gain = Gains[(config >> 8) & 7];
            var reference = ((config >> 12) & 1) == 0 ? 0.6 : SupplyVolts / 4;
            return (uint)System.Math.Min(4095, volts * gain / reference * 4096);
        }

        // A reset the firmware asks for resets every peripheral, and the
        // registers are only half of this one: the plain fields and the IRQ
        // line are not in the collection. Left set, they carried an enabled
        // interrupt through the reboot, which fired into a handler the driver
        // had not installed yet and hard-faulted the board before it booted.
        public override void Reset()
        {
            base.Reset();
            interruptEnabled = resultPointer = resultMaxCount = resultAmount = 0;
            System.Array.Clear(channelSelect, 0, channelSelect.Length);
            System.Array.Clear(channelConfig, 0, channelConfig.Length);
            resolution = 1;
            enabled = false;
            IRQ.Unset();
        }

        // RESOLUTION 0 to 3 is 8, 10, 12 and 14 bits; the inputs hold 12.
        private uint AtResolution(uint raw12)
        {
            switch(resolution)
            {
            case 0: return raw12 >> 4;
            case 1: return raw12 >> 2;
            case 3: return raw12 << 2;
            default: return raw12;
            }
        }

        private void UpdateInterrupt()
        {
            var pending =
                (started.Value ? 1u << 0 : 0) |
                (end.Value ? 1u << 1 : 0) |
                (done.Value ? 1u << 2 : 0) |
                (resultDone.Value ? 1u << 3 : 0) |
                (calibrateDone.Value ? 1u << 4 : 0) |
                (stopped.Value ? 1u << 5 : 0);
            IRQ.Set((pending & interruptEnabled) != 0);
        }

        private IFlagRegisterField started, end, done, resultDone, calibrateDone, stopped;
        private uint interruptEnabled, resultPointer, resultMaxCount, resultAmount;
        private bool enabled;
        private uint resolution = 1;
        private readonly uint[] channelSelect = new uint[8];
        private readonly uint[] channelConfig = new uint[8];
        private readonly uint[] inputs = { PulledUp, PulledUp, PulledUp, PulledUp, PulledUp, PulledUp, PulledUp, PulledUp };
        private readonly IMachine machine;

        // A pin at 3.3 V through gain 1/6 against the 0.6 V reference: 3.3 / 3.6
        // of full scale, which is what an idle input with a pull-up reads.
        private const uint PulledUp = 3754;
        private const uint SupplySelect = 9, HighSupplySelect = 13;
        private const double SupplyVolts = 3.3;
        private static readonly double[] Gains = { 1.0 / 6, 1.0 / 5, 1.0 / 4, 1.0 / 3, 1.0 / 2, 1, 2, 4 };
        private const long ChannelBase = 0x510, ChannelStride = 0x10, ResolutionRegister = 0x5F0;

        private enum Registers : long
        {
            Start = 0x000,
            Sample = 0x004,
            Stop = 0x008,
            Calibrate = 0x00C,
            Started = 0x100,
            End = 0x104,
            Done = 0x108,
            ResultDone = 0x10C,
            CalibrateDone = 0x110,
            Stopped = 0x114,
            InterruptEnable = 0x300,
            InterruptEnableSet = 0x304,
            InterruptEnableClear = 0x308,
            Status = 0x400,
            Enable = 0x500,
            ResultPointer = 0x62C,
            ResultMaxCount = 0x630,
            ResultAmount = 0x634,
        }
    }
}

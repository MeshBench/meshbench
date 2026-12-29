//
// LPCOMP, the nRF52840's low-power comparator, which Renode does not model.
//
// Firmware arms it before switching the chip off, so that a cell charging past
// a fraction of the supply turns the board back on. It compares the voltage
// the converter's input holds; hysteresis and settling time are not modelled.
//
using Antmicro.Renode.Core;
using Antmicro.Renode.Core.Structure.Registers;
using Antmicro.Renode.Peripherals.Bus;
using Antmicro.Renode.Peripherals.Miscellaneous;

namespace Antmicro.Renode.Peripherals.Analog
{
    public class NRF52840_LPCOMP : BasicDoubleWordPeripheral, IKnownSize
    {
        public NRF52840_LPCOMP(IMachine machine, NRF52840_SAADC converter, NRF52840_Clock power) : base(machine)
        {
            this.converter = converter;
            this.power = power;
            DefineRegisters();
            converter.InputChanged += Compare;
        }

        public long Size => 0x1000;
        public GPIO IRQ { get; } = new GPIO();

        public override void Reset()
        {
            base.Reset();
            running = false;
            interrupts = 0;
            IRQ.Unset();
        }

        private void DefineRegisters()
        {
            Registers.Start.Define(this).WithValueField(0, 1, FieldMode.Write, writeCallback: (_, value) =>
            {
                if(value == 1 && enable.Value == 1)
                {
                    running = true;
                    above = Above();
                    ready.Value = true;
                    UpdateInterrupt();
                }
            }, name: "TASKS_START");
            Registers.Stop.Define(this).WithValueField(0, 1, FieldMode.Write,
                writeCallback: (_, value) => running &= value != 1, name: "TASKS_STOP");
            Registers.Sample.Define(this).WithValueField(0, 1, FieldMode.Write,
                writeCallback: (_, __) => sampled = Above(), name: "TASKS_SAMPLE");
            Registers.Ready.Define(this).WithFlag(0, out ready, name: "EVENTS_READY")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.Down.Define(this).WithFlag(0, out down, name: "EVENTS_DOWN")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.Up.Define(this).WithFlag(0, out up, name: "EVENTS_UP")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.Cross.Define(this).WithFlag(0, out cross, name: "EVENTS_CROSS")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.InterruptSet.Define(this).WithValueField(0, 4, FieldMode.Read | FieldMode.Set,
                writeCallback: (_, value) => interrupts |= (uint)value,
                valueProviderCallback: _ => interrupts, name: "INTENSET")
                .WithReservedBits(4, 28).WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.InterruptClear.Define(this).WithValueField(0, 32, FieldMode.Read | FieldMode.WriteOneToClear,
                writeCallback: (_, value) => interrupts &= ~(uint)value,
                valueProviderCallback: _ => interrupts, name: "INTENCLR")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.Result.Define(this).WithFlag(0, FieldMode.Read,
                valueProviderCallback: _ => sampled, name: "RESULT");
            Registers.Enable.Define(this).WithValueField(0, 2, out enable, name: "ENABLE");
            Registers.InputSelect.Define(this).WithValueField(0, 3, out input, name: "PSEL");
            Registers.ReferenceSelect.Define(this).WithValueField(0, 4, out reference, name: "REFSEL");
            Registers.ExternalReference.Define(this).WithValueField(0, 1, out external, name: "EXTREFSEL");
            Registers.Detect.Define(this).WithValueField(0, 2, out detect, name: "ANADETECT");
            Registers.Hysteresis.Define(this).WithValueField(0, 1, name: "HYST");
        }

        // Compare notes a crossing when the voltage on the watched pin moves,
        // and wakes a chip that is off if it was the crossing asked for.
        private void Compare(int changed)
        {
            if(!running || changed != (int)input.Value)
            {
                return;
            }
            var now = Above();
            if(now == above)
            {
                return;
            }
            above = now;
            (now ? up : down).Value = true;
            cross.Value = true;
            if(power.Off)
            {
                if(detect.Value == 0 || detect.Value == (now ? 1u : 2u))
                {
                    power.Wake(WokenByComparator);
                }
                return;
            }
            UpdateInterrupt();
        }

        private bool Above()
        {
            return converter.InputVolts((int)input.Value) > ReferenceVolts();
        }

        // REFSEL 0 to 6 is eighths of the supply from one up, 8 to 15 the odd
        // sixteenths, and 7 another analogue input.
        private double ReferenceVolts()
        {
            var select = (int)reference.Value;
            if(select == 7)
            {
                return converter.InputVolts((int)external.Value);
            }
            return SupplyVolts * (select < 7 ? (select + 1) / 8.0 : (2 * (select - 8) + 1) / 16.0);
        }

        private void UpdateInterrupt()
        {
            var pending = (ready.Value ? 1u : 0) | (down.Value ? 2u : 0) | (up.Value ? 4u : 0) | (cross.Value ? 8u : 0);
            IRQ.Set((pending & interrupts) != 0);
        }

        private readonly NRF52840_SAADC converter;
        private readonly NRF52840_Clock power;
        private IFlagRegisterField ready, down, up, cross;
        private IValueRegisterField enable, input, reference, external, detect;
        private bool running, above, sampled;
        private uint interrupts;

        private const double SupplyVolts = 3.3;
        private const uint WokenByComparator = 1u << 17;

        private enum Registers
        {
            Start = 0x000,
            Stop = 0x004,
            Sample = 0x008,
            Ready = 0x100,
            Down = 0x104,
            Up = 0x108,
            Cross = 0x10C,
            InterruptSet = 0x304,
            InterruptClear = 0x308,
            Result = 0x400,
            Enable = 0x500,
            InputSelect = 0x504,
            ReferenceSelect = 0x508,
            ExternalReference = 0x50C,
            Detect = 0x520,
            Hysteresis = 0x538,
        }
    }
}

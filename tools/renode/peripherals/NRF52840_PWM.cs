//
// PWM - the nRF52840's four pulse-width modulators.
//
// Renode's nRF52840 platform does not model them, and the Adafruit bootloader
// a board's DFU runs through drives its status LED with one. It starts a
// sequence and waits for it to end:
//
//     f4e88: str  r?, [EVENTS_SEQEND[0]]   ; clear
//     f4e96: str  r?, [TASKS_SEQSTART[0]]
//            ldr  r?, [EVENTS_SEQEND[0]]   ; until set
//
// so with nothing there the bootloader stops before it has started. Nothing
// is driven on a pin: a sequence ends the moment it starts, the same lie TEMP
// tells about its reading, because what the firmware waits for is the event.
// The shortcuts that stop the generator are honoured; the ones that would
// start a sequence again are not, since a sequence that ends at once and
// restarts itself would never let the CPU run again.
//
using Antmicro.Renode.Core;
using Antmicro.Renode.Core.Structure.Registers;
using Antmicro.Renode.Peripherals.Bus;

namespace Antmicro.Renode.Peripherals.Miscellaneous
{
    public class NRF52840_PWM : BasicDoubleWordPeripheral, IKnownSize
    {
        public NRF52840_PWM(IMachine machine) : base(machine)
        {
            DefineRegisters();
            Reset();
        }

        public long Size => 0x1000;

        public GPIO IRQ { get; } = new GPIO();

        public override void Reset()
        {
            base.Reset();
            IRQ.Unset();
        }

        private void DefineRegisters()
        {
            Registers.Stop.Define(this)
                .WithFlag(0, FieldMode.Write, writeCallback: (_, v) => { if(v) Stopped(); }, name: "TASKS_STOP");
            for(var n = 0; n < 2; n++)
            {
                var seq = n;
                (Registers.SeqStart0 + 4 * seq).Define(this)
                    .WithFlag(0, FieldMode.Write, writeCallback: (_, v) => { if(v) Run(seq); }, name: "TASKS_SEQSTART");
            }
            Registers.NextStep.Define(this)
                .WithFlag(0, FieldMode.Write, name: "TASKS_NEXTSTEP");

            events = new IFlagRegisterField[EventCount];
            for(var i = 0; i < EventCount; i++)
            {
                (Registers.EventStopped + 4 * i).Define(this)
                    .WithFlag(0, out events[i], name: "EVENTS")
                    .WithWriteCallback((_, __) => Update());
            }
            Registers.Shorts.Define(this)
                .WithValueField(0, 5, out shorts, name: "SHORTS");
            Registers.InterruptEnable.Define(this)
                .WithValueField(0, 8, out inten, name: "INTEN")
                .WithWriteCallback((_, __) => Update());
            Registers.InterruptEnableSet.Define(this)
                .WithValueField(0, 8, valueProviderCallback: _ => inten.Value,
                                writeCallback: (_, v) => inten.Value |= v, name: "INTENSET")
                .WithWriteCallback((_, __) => Update());
            Registers.InterruptEnableClear.Define(this)
                .WithValueField(0, 8, valueProviderCallback: _ => inten.Value,
                                writeCallback: (_, v) => inten.Value &= ~v, name: "INTENCLR")
                .WithWriteCallback((_, __) => Update());
            Registers.Enable.Define(this).WithFlag(0, name: "ENABLE");
            Registers.Mode.Define(this).WithFlag(0, name: "MODE");
            Registers.CounterTop.Define(this).WithValueField(0, 15, name: "COUNTERTOP");
            Registers.Prescaler.Define(this).WithValueField(0, 3, name: "PRESCALER");
            Registers.Decoder.Define(this).WithValueField(0, 9, name: "DECODER");
            Registers.Loop.Define(this).WithValueField(0, 16, out loop, name: "LOOP");
            for(var n = 0; n < 2; n++)
            {
                var b = Registers.Seq0Ptr + 0x20 * n;
                b.Define(this).WithValueField(0, 32, name: "SEQ.PTR");
                (b + 0x4).Define(this).WithValueField(0, 15, name: "SEQ.CNT");
                (b + 0x8).Define(this).WithValueField(0, 24, name: "SEQ.REFRESH");
                (b + 0xC).Define(this).WithValueField(0, 24, name: "SEQ.ENDDELAY");
            }
            for(var n = 0; n < 4; n++)
            {
                (Registers.PselOut0 + 4 * n).Define(this, 0xFFFFFFFF).WithValueField(0, 32, name: "PSEL.OUT");
            }
        }

        // Run starts sequence n and ends it at once.
        private void Run(int n)
        {
            events[(int)Event.SeqStarted0 + n].Value = true;
            events[(int)Event.SeqEnd0 + n].Value = true;
            var stop = (shorts.Value & (1u << n)) != 0;
            if(loop.Value > 0)
            {
                events[(int)Event.LoopsDone].Value = true;
                stop |= (shorts.Value & 0x10) != 0;
            }
            if(stop)
            {
                Stopped();
                return;
            }
            Update();
        }

        private void Stopped()
        {
            events[(int)Event.Stopped].Value = true;
            Update();
        }

        // The interrupt bits are the events', one for one from STOPPED.
        private void Update()
        {
            var on = false;
            for(var i = 0; i < EventCount; i++)
            {
                on |= events[i].Value && (inten.Value & (1u << (i + 1))) != 0;
            }
            IRQ.Set(on);
        }

        private const int EventCount = 7;
        private IFlagRegisterField[] events;
        private IValueRegisterField shorts;
        private IValueRegisterField inten;
        private IValueRegisterField loop;

        private enum Event
        {
            Stopped, SeqStarted0, SeqStarted1, SeqEnd0, SeqEnd1, PwmPeriodEnd, LoopsDone,
        }

        private enum Registers : long
        {
            Stop = 0x004,
            SeqStart0 = 0x008,
            NextStep = 0x010,
            EventStopped = 0x104,
            Shorts = 0x200,
            InterruptEnable = 0x300,
            InterruptEnableSet = 0x304,
            InterruptEnableClear = 0x308,
            Enable = 0x500,
            Mode = 0x504,
            CounterTop = 0x508,
            Prescaler = 0x50C,
            Decoder = 0x510,
            Loop = 0x514,
            Seq0Ptr = 0x520,
            PselOut0 = 0x560,
        }
    }
}

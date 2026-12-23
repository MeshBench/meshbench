//
// LATCH for the nRF52840's two GPIO ports.
//
// Renode's NRF52840_GPIO raises DETECT when a pin meets its SENSE condition,
// which is what fires GPIOTE's PORT event, but its LATCH register is only a
// tag: it reads zero and ignores writes. Firmware that waits on a pin through
// PORT finds the pin that woke it by reading LATCH, and embassy-nrf does
// exactly that for every Input::wait_for_*:
//
//     PORT fires -> handler reads LATCH -> 0 -> no pin is woken
//
// so the wait never ends. mesh-rs waits on the SX1262's BUSY pin that way, and
// its radio sent one command and then nothing, for ever. MeshCore's Arduino
// builds take the radio IRQ through a GPIOTE IN channel instead, which is why
// nothing had needed this before.
//
// Rather than replace the ports (GPIOTE and every pin connection already hold
// them), this hooks their LATCH and DETECTMODE registers in place. A pin is
// latched when its SENSE condition is met and stays latched until a one is
// written to its bit, as on the part. Clearing a bit whose pin still meets its
// condition leaves it set, which is what the part does too.
//
using Antmicro.Renode.Core;
using Antmicro.Renode.Logging;
using Antmicro.Renode.Peripherals.Bus;

namespace Antmicro.Renode.Peripherals.GPIOPort
{
    public class NRF52840_GpioLatch : IDoubleWordPeripheral, IKnownSize
    {
        public NRF52840_GpioLatch(IMachine machine, NRF52840_GPIO port0, NRF52840_GPIO port1 = null)
        {
            latched = new Latched[] { Hook(port0), Hook(port1) };
        }

        public void Reset()
        {
            foreach(var l in latched)
            {
                if(l != null)
                {
                    l.Bits = 0;
                }
            }
        }

        // The block itself has nothing to say; it only exists so the platform
        // description has somewhere to build it.
        public uint ReadDoubleWord(long offset) => 0;

        public void WriteDoubleWord(long offset, uint value)
        {
        }

        public long Size => 0x4;

        private Latched Hook(NRF52840_GPIO port)
        {
            if(port == null)
            {
                return null;
            }
            var l = new Latched(port);
            port.Detect += l.Catch;
            port.RegistersCollection.AddBeforeReadHook(LatchOffset, _ => (uint?)l.Read());
            // The stock register is a tag that warns on every set bit, so the
            // value written through to it is zero once the hook has used it.
            port.RegistersCollection.AddBeforeWriteHook(LatchOffset, (_, value) =>
            {
                l.Clear(value);
                return 0u;
            });
            // Latched detection is the only mode the hook gives, and the only
            // one a reader of LATCH can want; the write is accepted quietly.
            port.RegistersCollection.AddBeforeWriteHook(DetectModeOffset, (_, value) => 0u);
            port.RegistersCollection.AddBeforeReadHook(DetectModeOffset, _ => (uint?)1u);
            return l;
        }

        private sealed class Latched
        {
            public Latched(NRF52840_GPIO port)
            {
                this.port = port;
            }

            public uint Bits;

            public void Catch() => Bits |= Sensing();

            public uint Read() => Bits |= Sensing();

            public void Clear(uint ones)
            {
                Bits &= ~ones;
                Bits |= Sensing();
            }

            private uint Sensing()
            {
                var mask = 0u;
                var pins = port.Pins;
                for(var i = 0; i < pins.Length && i < 32; i++)
                {
                    if(pins[i].IsSensing)
                    {
                        mask |= 1u << i;
                    }
                }
                return mask;
            }

            private readonly NRF52840_GPIO port;
        }

        private const long LatchOffset = 0x20;
        private const long DetectModeOffset = 0x24;

        private readonly Latched[] latched;
    }
}

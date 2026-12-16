//
// The board's data RAM, marked before the CPU starts so the firmware's use of
// it can be counted. See BoardRam.Mark.
//
using Antmicro.Renode.Peripherals.Bus;

namespace Antmicro.Renode.Peripherals.Radio
{
    public class BoardRam
    {
        // 0xA5 because FreeRTOS fills a new task's stack with it to find that
        // stack's high-water mark, so a stack's unused depth reads as untouched
        // here too rather than as written by the fill.
        public const byte Fill = 0xA5;

        // Fills the RAM with one byte. What no longer holds it afterwards is
        // RAM the firmware has written: statics, the most heap it held, the
        // deepest its stacks went. A high-water mark, so freed heap stays
        // counted. Run last before the CPU starts: a machine reset zeroes RAM.
        public BoardRam(IBusController bus, ulong address, int size)
        {
            this.bus = bus;
            this.address = address;
            Size = (uint)size;
            var fill = new byte[size];
            for(var i = 0; i < size; i++)
            {
                fill[i] = Fill;
            }
            bus.WriteBytes(fill, address);
        }

        public uint Size { get; }

        // Counted at most once a second of the machine's time, nowAtMs: the
        // scan is the whole RAM, and stats go out every acknowledged tick.
        public uint Used(ulong nowMs)
        {
            if(countedAt != 0 && nowMs - countedAt < 1000)
            {
                return used;
            }
            var b = bus.ReadBytes(address, (int)Size);
            uint n = 0;
            foreach(var v in b)
            {
                if(v != Fill)
                {
                    n++;
                }
            }
            used = n;
            countedAt = nowMs == 0 ? 1 : nowMs;
            return n;
        }

        private readonly IBusController bus;
        private readonly ulong address;
        private uint used;
        private ulong countedAt;
    }
}

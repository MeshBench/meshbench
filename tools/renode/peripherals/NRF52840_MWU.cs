//
// MWU - the nRF52840's memory watch unit.
//
// Renode's nRF52840 platform does not model it. The SoftDevice switches its
// regions off and on around every sd_app_evt_wait(), so a firmware that
// sleeps through it - MeshCore with `powersaving on` - touches REGIONEN,
// REGIONENSET and REGIONENCLR on every pass of its main loop. Unmodelled,
// each access logged a warning: 22 MB of log in seconds, and a board slowed
// to a crawl.
//
// Registers are from the nRF52840 Product Specification v1.7, section MWU.
// REGIONEN, INTEN and NMIEN read back what their SET and CLR companions made
// of them; every other register keeps what was written. Accesses are not
// watched and no event is raised: nothing MeshBench runs enables a watch
// region for its own sake, and the SoftDevice only needs its enables to
// read back as it set them.
//
using System.Collections.Generic;
using Antmicro.Renode.Core;
using Antmicro.Renode.Peripherals.Bus;

namespace Antmicro.Renode.Peripherals.Miscellaneous
{
    public class NRF52840_MWU : IDoubleWordPeripheral, IKnownSize
    {
        public NRF52840_MWU(IMachine machine)
        {
            Reset();
        }

        public long Size => 0x1000;

        public uint ReadDoubleWord(long offset)
        {
            // A SET or CLR register reads as the register it sets or clears.
            if(IsSetOrClear(offset, out var target))
            {
                offset = target;
            }
            return stored.TryGetValue(offset, out var v) ? v : 0;
        }

        public void WriteDoubleWord(long offset, uint value)
        {
            if(IsSetOrClear(offset, out var target))
            {
                stored.TryGetValue(target, out var v);
                stored[target] = offset == target + 4 ? v | value : v & ~value;
                return;
            }
            stored[offset] = value;
        }

        public void Reset()
        {
            stored.Clear();
        }

        // REGIONEN 0x510, INTEN 0x300 and NMIEN 0x320 are each followed by a
        // SET (+4) and a CLR (+8).
        private static bool IsSetOrClear(long offset, out long target)
        {
            foreach(var r in Enabled)
            {
                if(offset == r + 4 || offset == r + 8)
                {
                    target = r;
                    return true;
                }
            }
            target = offset;
            return false;
        }

        private static readonly long[] Enabled = { 0x300, 0x320, 0x510 };

        private readonly Dictionary<long, uint> stored = new Dictionary<long, uint>();
    }
}

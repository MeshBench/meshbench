//
// The addresses an nRF52840 has nothing at.
//
// Renode answers a read of one with zero and drops a write, so firmware that
// follows a bad pointer carried on here. The part raises a bus fault, which
// MeshCore's builds do not handle, and the board stops. Only the gaps between
// memories are covered: an address among the peripherals is one Renode may
// simply not model.
//
using Antmicro.Renode.Core;
using Antmicro.Renode.Logging;
using Antmicro.Renode.Peripherals.Bus;

namespace Antmicro.Renode.Peripherals.Memory
{
    public class NRF52840_NoMemory : IBytePeripheral, IWordPeripheral, IDoubleWordPeripheral, IQuadWordPeripheral, IKnownSize
    {
        public NRF52840_NoMemory(IMachine machine, long size, ulong start)
        {
            this.start = start;
            Size = size;
        }

        public long Size { get; }

        public void Reset() { }

        public byte ReadByte(long offset) { throw Fault(offset, "read"); }
        public ushort ReadWord(long offset) { throw Fault(offset, "read"); }
        public uint ReadDoubleWord(long offset) { throw Fault(offset, "read"); }
        public ulong ReadQuadWord(long offset) { throw Fault(offset, "read"); }
        public void WriteByte(long offset, byte value) { throw Fault(offset, "write"); }
        public void WriteWord(long offset, ushort value) { throw Fault(offset, "write"); }
        public void WriteDoubleWord(long offset, uint value) { throw Fault(offset, "write"); }
        public void WriteQuadWord(long offset, ulong value) { throw Fault(offset, "write"); }

        private BusAccessException Fault(long offset, string what)
        {
            this.Log(LogLevel.Error, "bus fault: {0} of 0x{1:X8}, where the chip has nothing", what, start + (ulong)offset);
            return new BusAccessException(BusAccessError.AddressError);
        }

        private readonly ulong start;
    }
}

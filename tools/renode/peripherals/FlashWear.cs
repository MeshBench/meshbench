//
// How often each 4 KB sector of a flash chip has been erased, kept beside the
// board's storage so it carries on across restarts. Little-endian counts, one a
// sector, which internal/firmware/emulated/wear.go reads.
//
using System;
using System.IO;

namespace Antmicro.Renode.Peripherals.MTD
{
    public class FlashWear
    {
        public FlashWear(string path, int bytes)
        {
            this.path = path;
            counts = new byte[bytes / SectorSize * 4];
            if(!string.IsNullOrEmpty(path) && File.Exists(path))
            {
                var kept = File.ReadAllBytes(path);
                Array.Copy(kept, counts, Math.Min(kept.Length, counts.Length));
            }
        }

        public void Erased(long at, long bytes)
        {
            for(var i = at / SectorSize * 4; i < (at + bytes) / SectorSize * 4 && i < counts.Length; i += 4)
            {
                BitConverter.GetBytes(BitConverter.ToUInt32(counts, (int)i) + 1).CopyTo(counts, i);
            }
            if(!string.IsNullOrEmpty(path))
            {
                try
                {
                    File.WriteAllBytes(path, counts);
                }
                catch(IOException)
                {
                    // Somebody is reading it. The next erase writes it whole.
                }
            }
        }

        private readonly string path;
        private readonly byte[] counts;
        private const int SectorSize = 0x1000;
    }
}

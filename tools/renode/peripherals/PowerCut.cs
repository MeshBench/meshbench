//
// A power cut part way through a flash operation. MeshBench asks for one by
// writing "now", "erase" or "write" to the file MESHBENCH_POWER_CUT names, and
// the flash models leave the page half done, say so beside that file, and end
// the emulator. See internal/firmware/emulated/powercut.go.
//
using System;
using System.IO;

namespace Antmicro.Renode.Peripherals.MTD
{
    public static class PowerCut
    {
        public static bool At(string when)
        {
            try
            {
                return !string.IsNullOrEmpty(path) && File.Exists(path) && File.ReadAllText(path).Trim() == when;
            }
            catch(IOException)
            {
                return false;
            }
        }

        // Whether a cut is wanted now. Firmware asks a busy chip hundreds of
        // thousands of times an erase, so the file is looked at once a
        // millisecond of the board's time.
        public static bool Now(double micros, ref double next)
        {
            if(micros < next)
            {
                return false;
            }
            next = micros + 1000;
            return At("now");
        }

        // What an erase stopped part way leaves. Nordic calls it undefined: each
        // bit has either risen to one or not, and here a share of them have.
        public static byte[] HalfErased(byte[] was, double share, ulong seed)
        {
            var left = new byte[was.Length];
            var random = new Random((int)(seed / 4096) + 1);
            for(var i = 0; i < was.Length; i++)
            {
                var risen = 0;
                for(var bit = 0; bit < 8; bit++)
                {
                    risen |= random.NextDouble() < share ? 1 << bit : 0;
                }
                left[i] = (byte)(was[i] | risen);
            }
            return left;
        }

        // A write stopped half way: the first half is in, the rest was not begun.
        public static void HalfWritten(byte[] was, byte[] now)
        {
            var first = 0;
            var last = now.Length - 1;
            while(first < now.Length && was[first] == now[first])
            {
                first++;
            }
            while(last > first && was[last] == now[last])
            {
                last--;
            }
            for(var i = first + (last - first + 1) / 2; i <= last && i < now.Length; i++)
            {
                now[i] = was[i];
            }
        }

        public static void Off(string during)
        {
            File.WriteAllText(path + ".done", during);
            System.Diagnostics.Process.GetCurrentProcess().Kill();
        }

        private static readonly string path = Environment.GetEnvironmentVariable("MESHBENCH_POWER_CUT");
    }
}

//
// The nRF52840 radio's packet, as it sits in RAM and as it goes on air.
//
// In RAM: S0, LENGTH, S1, then the payload. On air the same fields, except
// that S1 is only there when S1LEN is not zero - S1INCL puts a byte in RAM
// that the air never carries, and the radio writes it as zero on receive.
// Bluetooth's layout is the case that matters: S0 one byte, LENGTH eight bits,
// S1 none but included, so a two-byte header on air and three in RAM.
// Fields are taken as whole bytes, which every Bluetooth and 802.15.4
// configuration is.
//
// Its own file because Renode compiles each included file separately, and the
// radio has to be able to name it.
//
using System;

using Antmicro.Renode.Peripherals.Bus;

namespace Antmicro.Renode.Peripherals.Wireless
{
    public class NRF52840_RadioPacket
    {
        public byte[] OnAir { get; private set; }

        public static NRF52840_RadioPacket Read(IBusController bus, uint pointer, uint pcnf0, uint pcnf1)
        {
            var shape = new Shape(pcnf0, pcnf1);
            var header = bus.ReadBytes(pointer, shape.RamHeader);
            var length = shape.LengthOf(header);
            var payload = bus.ReadBytes(pointer + (ulong)shape.RamHeader, length);
            var onAir = new byte[shape.AirHeader + length];
            Array.Copy(header, 0, onAir, 0, shape.S0 + shape.Length);
            if(shape.S1 > 0)
            {
                Array.Copy(header, shape.S0 + shape.Length, onAir, shape.S0 + shape.Length, shape.S1);
            }
            Array.Copy(payload, 0, onAir, shape.AirHeader, length);
            return new NRF52840_RadioPacket { OnAir = onAir };
        }

        public static void Write(IBusController bus, uint pointer, uint pcnf0, uint pcnf1, byte[] onAir)
        {
            var shape = new Shape(pcnf0, pcnf1);
            if(onAir.Length < shape.AirHeader)
            {
                return;
            }
            var ram = new byte[shape.RamHeader];
            Array.Copy(onAir, 0, ram, 0, shape.S0 + shape.Length);
            if(shape.S1 > 0)
            {
                Array.Copy(onAir, shape.S0 + shape.Length, ram, shape.S0 + shape.Length, shape.S1);
            }
            var length = Math.Min(shape.LengthOf(ram), onAir.Length - shape.AirHeader);
            bus.WriteBytes(ram, pointer);
            var payload = new byte[length];
            Array.Copy(onAir, shape.AirHeader, payload, 0, length);
            bus.WriteBytes(payload, pointer + (ulong)shape.RamHeader);
        }

        private struct Shape
        {
            public Shape(uint pcnf0, uint pcnf1)
            {
                S0 = (int)((pcnf0 >> 8) & 1);
                lengthBits = (int)(pcnf0 & 0xF);
                Length = (lengthBits + 7) / 8;
                S1 = (int)(((pcnf0 >> 16) & 0xF) + 7) / 8;
                var s1Included = ((pcnf0 >> 20) & 1) != 0;
                RamHeader = S0 + Length + (S1 > 0 ? S1 : s1Included ? 1 : 0);
                AirHeader = S0 + Length + S1;
                maxLength = (int)(pcnf1 & 0xFF);
                staticLength = (int)((pcnf1 >> 8) & 0xFF);
            }

            public int LengthOf(byte[] header)
            {
                var length = 0;
                if(Length > 0)
                {
                    length = header[S0] & ((1 << Math.Min(lengthBits, 8)) - 1);
                }
                return Math.Min(length + staticLength, maxLength);
            }

            public readonly int S0;
            public readonly int Length;
            public readonly int S1;
            public readonly int RamHeader;
            public readonly int AirHeader;
            private readonly int lengthBits;
            private readonly int maxLength;
            private readonly int staticLength;
        }
    }
}

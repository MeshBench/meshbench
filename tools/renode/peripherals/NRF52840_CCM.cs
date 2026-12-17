//
// Copyright (c) 2026 MeshBench contributors
//
// This file is licensed under the GPL-3.0-or-later. Full license text is
// available in docs/licence.md.
//
// AES-CCM and the address resolver, which share the nRF52840's block at
// 0x4000F000 and take turns by ENABLE: 2 is CCM, 3 is AAR. Renode has
// neither, and the SoftDevice encrypts every packet of a paired link
// through CCM: it starts KSGEN from RADIO READY and CRYPT from RADIO ADDRESS
// over PPI, and reads MICSTATUS after END.
//
// What is modelled: CCM encryption and decryption of a Bluetooth LE data
// packet with a 4-byte MIC (Core Vol 6, Part E), done whole at CRYPT, which
// the radio model allows because it has written a received packet to RAM by
// ADDRESS and reads one to send at START, after READY. AAR answers every
// address as unresolved: the workbench's central uses a static address,
// so there is nothing for the board to resolve.
//
// The data structure at CNFPTR is the datasheet's 33 bytes: KEY, most
// significant byte first as AES takes it, the packet counter (39 bits,
// little-endian, in 8 bytes), the direction bit, and the 8-byte IV.

using System;
using System.Security.Cryptography;

using Antmicro.Renode.Core;
using Antmicro.Renode.Logging;
using Antmicro.Renode.Peripherals.Bus;

namespace Antmicro.Renode.Peripherals.Miscellaneous
{
    public class NRF52840_CCM : IDoubleWordPeripheral, IKnownSize, INRFEventProvider
    {
        public NRF52840_CCM(IMachine machine)
        {
            this.machine = machine;
            IRQ = new GPIO();
            Reset();
        }

        public void Reset()
        {
            Array.Clear(regs, 0, regs.Length);
            IRQ.Unset();
        }

        public long Size => 0x1000;
        public GPIO IRQ { get; }
        public event Action<uint> EventTriggered;

        public uint ReadDoubleWord(long offset)
        {
            return offset >= 0 && offset < Size ? regs[offset / 4] : 0;
        }

        public void WriteDoubleWord(long offset, uint value)
        {
            switch(offset)
            {
            case TaskKsgen:
                if(value != 0)
                {
                    Start();
                }
                return;
            case TaskCrypt:
                if(value != 0 && Enabled == EnableCcm)
                {
                    Crypt();
                }
                return;
            case TaskStop:
            case TaskRateOverride:
                return;
            case IntenSet:
                regs[Inten / 4] |= value;
                break;
            case IntenClr:
                regs[Inten / 4] &= ~value;
                break;
            default:
                if(offset >= 0 && offset < Size)
                {
                    regs[offset / 4] = value;
                }
                break;
            }
            UpdateInterrupt();
        }

        // Task 0 is CCM's KSGEN and AAR's START.
        private void Start()
        {
            if(Enabled == EnableAar)
            {
                regs[AarStatus / 4] = 0;
                Raise(EventNotResolved);
                Raise(EventAarEnd);
                return;
            }
            if(Enabled != EnableCcm)
            {
                return;
            }
            Raise(EventEndKsgen);
            if((regs[Shorts / 4] & 1) != 0)
            {
                Crypt();
            }
        }

        private void Crypt()
        {
            var cnf = Read(regs[CnfPtr / 4], 33);
            var key = new byte[16];
            Array.Copy(cnf, 0, key, 0, 16);
            var nonce = new byte[13];
            Array.Copy(cnf, 16, nonce, 0, 5);
            nonce[4] = (byte)((nonce[4] & 0x7F) | ((cnf[24] & 1) << 7));
            Array.Copy(cnf, 25, nonce, 5, 8);

            var inPtr = regs[InPtr / 4];
            var head = Read(inPtr, 3);
            var length = (int)head[1];
            var body = Read(inPtr + 3, length);
            var decrypt = (regs[ModeReg / 4] & 1) != 0;
            byte[] result;
            var micOk = true;
            if(length == 0)
            {
                result = body;
            }
            else if(decrypt)
            {
                result = length < 4 ? null : Open(key, nonce, (byte)(head[0] & 0xE3), body);
                micOk = result != null;
                result = result ?? new byte[Math.Max(0, length - 4)];
            }
            else
            {
                result = Seal(key, nonce, (byte)(head[0] & 0xE3), body);
            }
            var outPtr = regs[OutPtr / 4];
            Bus.WriteBytes(new byte[] { head[0], (byte)result.Length, head[2] }, outPtr);
            Bus.WriteBytes(result, outPtr + 3);
            regs[MicStatus / 4] = micOk ? 1u : 0u;
            if(!micOk)
            {
                this.Log(LogLevel.Warning, "a received packet failed its MIC");
            }
            Raise(EventEndCrypt);
        }

        private static byte[] Seal(byte[] key, byte[] nonce, byte aad, byte[] plain)
        {
            var cipher = Ctr(key, nonce, plain);
            var tag = Mac(key, nonce, aad, plain);
            var output = new byte[plain.Length + 4];
            Array.Copy(cipher, output, plain.Length);
            Array.Copy(tag, 0, output, plain.Length, 4);
            return output;
        }

        private static byte[] Open(byte[] key, byte[] nonce, byte aad, byte[] sealedBody)
        {
            var n = sealedBody.Length - 4;
            var cipher = new byte[n];
            Array.Copy(sealedBody, cipher, n);
            var plain = Ctr(key, nonce, cipher);
            var tag = Mac(key, nonce, aad, plain);
            for(var i = 0; i < 4; i++)
            {
                if(tag[i] != sealedBody[n + i])
                {
                    return null;
                }
            }
            return plain;
        }

        // RFC 3610 counter blocks A_i, i from 1, over the message; A_0
        // encrypts the tag, which Mac does.
        private static byte[] Ctr(byte[] key, byte[] nonce, byte[] input)
        {
            var output = new byte[input.Length];
            for(var i = 0; i < input.Length; i += 16)
            {
                var s = Encrypt(key, CounterBlock(nonce, i / 16 + 1));
                for(var j = i; j < input.Length && j < i + 16; j++)
                {
                    output[j] = (byte)(input[j] ^ s[j - i]);
                }
            }
            return output;
        }

        // The CBC-MAC with M = 4, L = 2, and one byte of additional data: the
        // header with NESN, SN and MD masked out.
        private static byte[] Mac(byte[] key, byte[] nonce, byte aad, byte[] plain)
        {
            var x = new byte[16];
            x[0] = 0x49;
            Array.Copy(nonce, 0, x, 1, 13);
            x[14] = (byte)(plain.Length >> 8);
            x[15] = (byte)plain.Length;
            x = Encrypt(key, x);
            x[1] ^= 0x01;
            x[2] ^= aad;
            x = Encrypt(key, x);
            for(var i = 0; i < plain.Length; i += 16)
            {
                for(var j = i; j < plain.Length && j < i + 16; j++)
                {
                    x[j - i] ^= plain[j];
                }
                x = Encrypt(key, x);
            }
            var s0 = Encrypt(key, CounterBlock(nonce, 0));
            for(var i = 0; i < 4; i++)
            {
                x[i] ^= s0[i];
            }
            return x;
        }

        private static byte[] CounterBlock(byte[] nonce, int i)
        {
            var a = new byte[16];
            a[0] = 0x01;
            Array.Copy(nonce, 0, a, 1, 13);
            a[14] = (byte)(i >> 8);
            a[15] = (byte)i;
            return a;
        }

        private static byte[] Encrypt(byte[] key, byte[] block)
        {
            using(var aes = Aes.Create())
            {
                aes.Mode = CipherMode.ECB;
                aes.Padding = PaddingMode.None;
                aes.Key = key;
                return aes.CreateEncryptor().TransformFinalBlock(block, 0, 16);
            }
        }

        private byte[] Read(uint address, int count)
        {
            var bytes = new byte[count];
            for(var i = 0; i < count; i++)
            {
                bytes[i] = Bus.ReadByte(address + (ulong)i);
            }
            return bytes;
        }

        private void Raise(long offset)
        {
            regs[offset / 4] = 1;
            EventTriggered?.Invoke((uint)offset);
            UpdateInterrupt();
        }

        private void UpdateInterrupt()
        {
            var pending = false;
            for(var i = 0; i < 3 && !pending; i++)
            {
                pending = (regs[Inten / 4] & (1u << i)) != 0 && regs[0x100 / 4 + i] != 0;
            }
            IRQ.Set(pending);
        }

        private uint Enabled => regs[Enable / 4] & 3;
        private IBusController Bus => machine.GetSystemBus(this);

        private readonly IMachine machine;
        private readonly uint[] regs = new uint[0x400];

        private const long TaskKsgen = 0x000;
        private const long TaskCrypt = 0x004;
        private const long TaskStop = 0x008;
        private const long TaskRateOverride = 0x00C;
        // CCM's events, and AAR's on the same offsets.
        private const long EventEndKsgen = 0x100;
        private const long EventEndCrypt = 0x104;
        private const long EventAarEnd = 0x100;
        private const long EventNotResolved = 0x108;
        private const long Shorts = 0x200;
        private const long Inten = 0x300;
        private const long IntenSet = 0x304;
        private const long IntenClr = 0x308;
        private const long MicStatus = 0x400;
        private const long AarStatus = 0x400;
        private const long Enable = 0x500;
        private const long ModeReg = 0x504;
        private const long CnfPtr = 0x508;
        private const long InPtr = 0x50C;
        private const long OutPtr = 0x510;
        private const uint EnableCcm = 2;
        private const uint EnableAar = 3;
    }
}

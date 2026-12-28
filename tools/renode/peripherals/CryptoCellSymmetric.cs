//
// CryptoCellSymmetric - the CC310's hash and AES engines and the DMA that feeds
// them, for NRF52840_CryptoCell to hand the registers it does not own.
//
// MeshCore v1.17.0 moved SHA-256, HMAC and AES-128 onto the CryptoCell
// (Utils.cpp, USE_CC310_HW_CRYPTO). The model had only the public-key
// accelerator, so the first time an image hashed or encrypted it pointed the
// DMA at a buffer and polled HOST_IRR for "DMA completed" for ever. A published
// repeater boots, adverts and relays floods without doing either, which is how
// it went unnoticed; it hangs on the first login, which decrypts and checks a
// MAC. A build that hashes at boot - an OTA build checking its staged slot -
// never prints its banner at all.
//
// The register map and the order the runtime drives it in are Arm's: the
// CryptoCell-312 runtime is published (ARM-software/cryptocell-312-runtime,
// shared/hw/include/dx_crys_kernel.h and dx_host.h, and the hash and AES
// drivers in codesafe/src/crypto_api/cc3x_sym/driver). The CC310 in an
// nRF52840 is the same register file for everything used here, and the
// offsets a running board touched - 0x640 for HASH_H0, 0x7C0 HASH_CONTROL,
// 0xC28/0xC2C the source DMA, 0xA00 HOST_IRR - are exactly those.
//
// What a run looks like, for hashing:
//
//   CRYPTO_CTL = 7 (DIN to hash), HASH_CONTROL = mode, CUR_LEN and H0..H7 =
//   the state so far; SRC_LLI_WORD0 = address, SRC_LLI_WORD1 = length starts
//   the DMA; the runtime waits for SYM_DMA_COMPLETED in HOST_IRR and reads the
//   state and CUR_LEN back. AUTO_HW_PADDING set before the last DMA, or
//   HASH_PAD_CFG = 4 with nothing to send, has the engine pad and finish.
//
// and for AES:
//
//   CRYPTO_CTL = 1 (DIN to AES to DOUT), AES_CONTROL = direction, mode and key
//   size, the key into AES_KEY_0_x, the IV or counter if the mode has one,
//   DST_LLI_* the output, then SRC_LLI_* starts it.
//
// What is modelled: SHA-1, SHA-224 and SHA-256 with resumable state; AES ECB,
// CBC and CTR, encrypt and decrypt, and CBC-MAC, at 128, 192 and 256 bits; the
// bypass path (a DMA copy); and those paths fed from the engine's own SRAM, as
// Nordic's runtime collects its random samples. What is not: timing, as with
// the rest of this model - every DMA has finished before the firmware can look
// - and CMAC, OFB, XTS, the AES-to-hash tunnel and DMA into the SRAM.
// Those are said in the log rather than answered with zeros.
//
// Key and IV words are the bytes in memory order read as little-endian
// words, because the runtime copies a byte key into a word array and writes
// the words: that is what lands in the register on this part.
//
using System;
using System.Collections.Generic;
using System.Security.Cryptography;

namespace Antmicro.Renode.Peripherals.Miscellaneous
{
    public class CryptoCellSymmetric
    {
        public CryptoCellSymmetric(Func<ulong, int, byte[]> read, Action<ulong, byte[]> write,
            Action<string> note)
        {
            this.read = read;
            this.write = write;
            this.note = note;
            Reset();
        }

        // The symmetric half of the register file: the AES block at 0x400, the
        // hash block at 0x640, clocks, CRYPTO_CTL, the host interrupt registers
        // and the two DMA channels, and the window onto the engine's SRAM. The
        // PKA below 0x100 stays with its owner.
        public static bool Owns(long offset)
        {
            return (offset >= 0x400 && offset < 0xE00) || (offset >= SramData && offset <= SramDataReady);
        }

        // Where the RNG's DMA leaves its samples.
        public void PutSram(uint addr, uint value)
        {
            sram[(addr / 4) % sram.Length] = value;
        }

        public void Reset()
        {
            regs.Clear();
            Array.Clear(key, 0, key.Length);
            Array.Clear(iv, 0, iv.Length);
            Array.Clear(ctr, 0, ctr.Length);
            Array.Clear(h, 0, h.Length);
            pending.Clear();
            curLen = 0;
            irr = 0;
            imr = 0;
            dstAddr = 0;
            dstLen = 0;
            Array.Clear(sram, 0, sram.Length);
            sramAddr = sramLatch = 0;
        }

        public uint Read(long offset)
        {
            if(offset >= AesKey0 && offset < AesKey0 + 0x20)
            {
                return key[(offset - AesKey0) / 4];
            }
            if(offset >= AesIv0 && offset < AesIv0 + 0x10)
            {
                return iv[(offset - AesIv0) / 4];
            }
            if(offset >= AesCtr0 && offset < AesCtr0 + 0x10)
            {
                return ctr[(offset - AesCtr0) / 4];
            }
            if(offset >= HashH0 && offset <= HashH8)
            {
                return h[(offset - HashH0) / 4];
            }
            switch(offset)
            {
                case ClkStatus:
                    return ClockStatus();
                case HostIrr:
                    return irr;
                case HostImr:
                    return imr;
                case HashCurLen0:
                    return (uint)curLen;
                case HashCurLen1:
                    return (uint)(curLen >> 32);
                // Nothing here takes time: every busy flag is clear and every
                // FIFO is empty by the time the firmware can read it.
                case AesBusy:
                case CryptoBusy:
                case HashBusy:
                case GhashBusy:
                case DinMemDmaBusy:
                case DinSramDmaBusy:
                case DoutMemDmaBusy:
                case DoutSramDmaBusy:
                    return 0;
                case FifoInEmpty:
                case DoutFifoEmpty:
                case CcIsIdle:
                    return 1;
                // What the part says it is. Nordic's bootloader CC310 library
                // reads both before anything else and refuses to start on
                // any other: the top byte of VERSION is the product, 0xF0 a
                // CC310, and the signature is the nRF52840's instance of one.
                // Refused there, every signature it is asked to check fails.
                case Version:
                    return 0xF0000000;
                case HostSignature:
                    return 0x20E00000;
                // The engine's own SRAM, reached a word at a time through
                // this window. A read hands back what the one before it
                // fetched and starts the next fetch, which is why the firmware
                // reads once to start and again to get its word. A board that
                // passed the identity check above writes a pattern here and
                // reads it back before anything else.
                case SramData:
                    var fetched = sramLatch;
                    sramLatch = sram[(sramAddr / 4) % sram.Length];
                    sramAddr += 4;
                    return fetched;
                case SramDataReady:
                    return 1;
            }
            uint value;
            if(regs.TryGetValue(offset, out value))
            {
                return value;
            }
            if(!Named(offset))
            {
                note(string.Format("read  0x{0:X3}", offset));
            }
            return 0;
        }

        public void Write(long offset, uint value)
        {
            if(offset >= AesKey0 && offset < AesKey0 + 0x20)
            {
                key[(offset - AesKey0) / 4] = value;
                return;
            }
            if(offset >= AesIv0 && offset < AesIv0 + 0x10)
            {
                iv[(offset - AesIv0) / 4] = value;
                return;
            }
            if(offset >= AesCtr0 && offset < AesCtr0 + 0x10)
            {
                ctr[(offset - AesCtr0) / 4] = value;
                return;
            }
            if(offset >= HashH0 && offset <= HashH8)
            {
                h[(offset - HashH0) / 4] = value;
                return;
            }
            switch(offset)
            {
                case HostIcr:
                    irr &= ~value;
                    return;
                case HostImr:
                    imr = value;
                    return;
                case HashControl:
                    // A new hash, or the next part of one: either way whatever
                    // was left over belonged to the last.
                    pending.Clear();
                    regs[offset] = value;
                    return;
                case HashCurLen0:
                    curLen = (curLen & 0xFFFFFFFF00000000UL) | value;
                    return;
                case HashCurLen1:
                    curLen = (curLen & 0xFFFFFFFFUL) | ((ulong)value << 32);
                    return;
                case HashPadCfg:
                    regs[offset] = value;
                    if((value & DoPad) != 0)
                    {
                        FinishHash();
                    }
                    return;
                case SramAddr:
                    sramAddr = value;
                    return;
                case SramData:
                    sram[(sramAddr / 4) % sram.Length] = value;
                    sramAddr += 4;
                    return;
                case DstLliWord0:
                    dstAddr = value;
                    return;
                case DstLliWord1:
                    dstLen = value;
                    return;
                case SrcLliWord0:
                    regs[offset] = value;
                    return;
                case SrcLliWord1:
                    Run(value == 0 ? new byte[0] : read(Get(SrcLliWord0), (int)value), MemToDin);
                    return;
                case SrcSramAddr:
                    regs[offset] = value;
                    return;
                case SrcSramLen:
                    Run(FromSram(Get(SrcSramAddr), (int)value), SramToDin);
                    return;
            }
            regs[offset] = value;
            if(!Named(offset))
            {
                note(string.Format("write 0x{0:X3} = 0x{1:X8}", offset, value));
            }
        }

        // --- the DMA ---------------------------------------------------------

        private byte[] FromSram(uint addr, int len)
        {
            var bytes = new byte[len];
            for(var i = 0; i < len; i++)
            {
                var at = addr + (uint)i;
                bytes[i] = (byte)(sram[(at / 4) % sram.Length] >> (int)(8 * (at % 4)));
            }
            return bytes;
        }

        private void Run(byte[] data, uint taken)
        {
            var path = Get(CryptoCtl) & 0x1F;
            byte[] result = null;
            switch(path)
            {
                case PathBypass:
                    result = data;
                    Out(data);
                    break;
                case PathAes:
                    result = Aes(data);
                    Out(result);
                    break;
                case PathHash:
                    Hash(data);
                    break;
                default:
                    note(string.Format("CRYPTO_CTL {0} is not modelled; {1} bytes went nowhere", path, data.Length));
                    break;
            }
            Trace(path, data, result);
            irr |= taken | SymDmaCompleted;
            if(path != PathHash)
            {
                irr |= DoutToMem;
            }
        }

        private void Out(byte[] data)
        {
            if(dstAddr == 0 || dstLen == 0)
            {
                return;
            }
            var n = Math.Min(data.Length, (int)dstLen);
            var bytes = new byte[n];
            Array.Copy(data, bytes, n);
            write(dstAddr, bytes);
        }

        // --- hash ------------------------------------------------------------

        private void Hash(byte[] data)
        {
            pending.AddRange(data);
            curLen += (ulong)data.Length;
            while(pending.Count >= 64)
            {
                Compress(pending.GetRange(0, 64).ToArray());
                pending.RemoveRange(0, 64);
            }
            if(Get(AutoHwPadding) != 0)
            {
                FinishHash();
            }
        }

        private void FinishHash()
        {
            var bits = curLen * 8;
            pending.Add(0x80);
            while(pending.Count % 64 != 56)
            {
                pending.Add(0);
            }
            for(var i = 7; i >= 0; i--)
            {
                pending.Add((byte)(bits >> (8 * i)));
            }
            for(var at = 0; at < pending.Count; at += 64)
            {
                Compress(pending.GetRange(at, 64).ToArray());
            }
            pending.Clear();
        }

        private void Compress(byte[] block)
        {
            if((Get(HashControl) & 0x3) == ModeSha1)
            {
                Sha1(block);
            }
            else
            {
                Sha256(block);
            }
        }

        private void Sha256(byte[] block)
        {
            var w = new uint[64];
            for(var i = 0; i < 16; i++)
            {
                w[i] = Big(block, i * 4);
            }
            for(var i = 16; i < 64; i++)
            {
                var s0 = Ror(w[i - 15], 7) ^ Ror(w[i - 15], 18) ^ (w[i - 15] >> 3);
                var s1 = Ror(w[i - 2], 17) ^ Ror(w[i - 2], 19) ^ (w[i - 2] >> 10);
                w[i] = w[i - 16] + s0 + w[i - 7] + s1;
            }
            uint a = h[0], b = h[1], c = h[2], d = h[3], e = h[4], f = h[5], g = h[6], hh = h[7];
            for(var i = 0; i < 64; i++)
            {
                var t1 = hh + (Ror(e, 6) ^ Ror(e, 11) ^ Ror(e, 25)) + ((e & f) ^ (~e & g)) + K256[i] + w[i];
                var t2 = (Ror(a, 2) ^ Ror(a, 13) ^ Ror(a, 22)) + ((a & b) ^ (a & c) ^ (b & c));
                hh = g; g = f; f = e; e = d + t1; d = c; c = b; b = a; a = t1 + t2;
            }
            h[0] += a; h[1] += b; h[2] += c; h[3] += d;
            h[4] += e; h[5] += f; h[6] += g; h[7] += hh;
        }

        private void Sha1(byte[] block)
        {
            var w = new uint[80];
            for(var i = 0; i < 16; i++)
            {
                w[i] = Big(block, i * 4);
            }
            for(var i = 16; i < 80; i++)
            {
                w[i] = Rol(w[i - 3] ^ w[i - 8] ^ w[i - 14] ^ w[i - 16], 1);
            }
            uint a = h[0], b = h[1], c = h[2], d = h[3], e = h[4];
            for(var i = 0; i < 80; i++)
            {
                uint f, k;
                if(i < 20) { f = (b & c) | (~b & d); k = 0x5A827999; }
                else if(i < 40) { f = b ^ c ^ d; k = 0x6ED9EBA1; }
                else if(i < 60) { f = (b & c) | (b & d) | (c & d); k = 0x8F1BBCDC; }
                else { f = b ^ c ^ d; k = 0xCA62C1D6; }
                var t = Rol(a, 5) + f + e + k + w[i];
                e = d; d = c; c = Rol(b, 30); b = a; a = t;
            }
            h[0] += a; h[1] += b; h[2] += c; h[3] += d; h[4] += e;
        }

        // --- AES -------------------------------------------------------------

        private byte[] Aes(byte[] data)
        {
            var control = Get(AesControl);
            var decrypt = (control & 1) != 0;
            var mode = (control >> 2) & 0x7;
            var keyBytes = 16 + 8 * (int)((control >> 12) & 0x3);
            if(keyBytes > 32)
            {
                keyBytes = 32;
            }
            var k = Bytes(key, keyBytes / 4);
            var output = new byte[data.Length];
            using(var aes = System.Security.Cryptography.Aes.Create())
            {
                aes.Mode = CipherMode.ECB;
                aes.Padding = PaddingMode.None;
                aes.Key = k;
                var enc = aes.CreateEncryptor();
                var dec = aes.CreateDecryptor();
                switch(mode)
                {
                    case AesEcb:
                        for(var at = 0; at + 16 <= data.Length; at += 16)
                        {
                            (decrypt ? dec : enc).TransformBlock(data, at, 16, output, at);
                        }
                        break;
                    case AesCbc:
                        {
                            var chain = Bytes(iv, 4);
                            for(var at = 0; at + 16 <= data.Length; at += 16)
                            {
                                var block = new byte[16];
                                if(decrypt)
                                {
                                    dec.TransformBlock(data, at, 16, block, 0);
                                    for(var i = 0; i < 16; i++)
                                    {
                                        output[at + i] = (byte)(block[i] ^ chain[i]);
                                    }
                                    Array.Copy(data, at, chain, 0, 16);
                                }
                                else
                                {
                                    for(var i = 0; i < 16; i++)
                                    {
                                        block[i] = (byte)(data[at + i] ^ chain[i]);
                                    }
                                    enc.TransformBlock(block, 0, 16, output, at);
                                    Array.Copy(output, at, chain, 0, 16);
                                }
                            }
                            Words(chain, iv);
                        }
                        break;
                    case AesCtr:
                        {
                            var counter = Bytes(ctr, 4);
                            var stream = new byte[16];
                            for(var at = 0; at < data.Length; at += 16)
                            {
                                enc.TransformBlock(counter, 0, 16, stream, 0);
                                for(var i = 0; i < 16 && at + i < data.Length; i++)
                                {
                                    output[at + i] = (byte)(data[at + i] ^ stream[i]);
                                }
                                for(var i = 15; i >= 0; i--)
                                {
                                    if(++counter[i] != 0)
                                    {
                                        break;
                                    }
                                }
                            }
                            Words(counter, ctr);
                        }
                        break;
                    case AesCbcMac:
                        CbcMac(enc, data);
                        return new byte[0];
                    default:
                        note(string.Format("AES mode {0} is not modelled; output left unwritten", mode));
                        return new byte[0];
                }
            }
            return output;
        }

        // The MAC is the last block of the chain. It is left in the IV registers
        // and nothing goes to memory.
        private void CbcMac(ICryptoTransform enc, byte[] data)
        {
            var chain = Bytes(iv, 4);
            for(var at = 0; at + 16 <= data.Length; at += 16)
            {
                for(var i = 0; i < 16; i++)
                {
                    chain[i] ^= data[at + i];
                }
                enc.TransformBlock(chain, 0, 16, chain, 0);
            }
            Words(chain, iv);
        }

        // --- tracing ---------------------------------------------------------

        // MESHBENCH_CC_TRACE names a file that gets one line per DMA: the path,
        // the AES control word and key, the bytes in and out, and the hash
        // state after. For checking this model against a known answer, not for
        // a normal run - it writes key material.
        private static readonly string tracePath =
            Environment.GetEnvironmentVariable("MESHBENCH_CC_TRACE");

        private void Trace(uint path, byte[] data, byte[] result)
        {
            if(string.IsNullOrEmpty(tracePath))
            {
                return;
            }
            var line = string.Format("path={0} ctl={1:X8} hashctl={2:X} auto={3} curlen={4} key={5} iv={6} in={7} out={8} h={9}\n",
                path, Get(AesControl), Get(HashControl), Get(AutoHwPadding), curLen,
                Hex(Bytes(key, 8)), Hex(Bytes(iv, 4)), Hex(data), result == null ? "-" : Hex(result),
                string.Join(",", Array.ConvertAll(h, x => x.ToString("X8"))));
            System.IO.File.AppendAllText(tracePath, line);
        }

        private static string Hex(byte[] b)
        {
            return BitConverter.ToString(b).Replace("-", "").ToLowerInvariant();
        }

        // --- helpers ---------------------------------------------------------

        private uint Get(long offset)
        {
            uint value;
            regs.TryGetValue(offset, out value);
            return value;
        }

        private static byte[] Bytes(uint[] words, int count)
        {
            var b = new byte[count * 4];
            for(var i = 0; i < count; i++)
            {
                b[i * 4] = (byte)words[i];
                b[i * 4 + 1] = (byte)(words[i] >> 8);
                b[i * 4 + 2] = (byte)(words[i] >> 16);
                b[i * 4 + 3] = (byte)(words[i] >> 24);
            }
            return b;
        }

        private static void Words(byte[] b, uint[] words)
        {
            for(var i = 0; i < words.Length && i * 4 + 3 < b.Length; i++)
            {
                words[i] = (uint)(b[i * 4] | b[i * 4 + 1] << 8 | b[i * 4 + 2] << 16 | b[i * 4 + 3] << 24);
            }
        }

        private static uint Big(byte[] b, int at)
        {
            return (uint)(b[at] << 24 | b[at + 1] << 16 | b[at + 2] << 8 | b[at + 3]);
        }

        private static uint Ror(uint x, int n)
        {
            return (x >> n) | (x << (32 - n));
        }

        private static uint Rol(uint x, int n)
        {
            return (x << n) | (x >> (32 - n));
        }

        // Registers the runtime writes that change nothing this model computes:
        // clocks, padding enables, endianness, AHB attributes, the key-select
        // kick. Held so they read back, and not worth a log line.
        private static bool Named(long offset)
        {
            switch(offset)
            {
                case AesSk:
                case AesRemainingBytes:
                case AesControl:
                case AesCmacInit:
                case HashPadEn:
                case AutoHwPadding:
                case HashSelAesMac:
                case HashEndianess:
                case AesClkEnable:
                case HashClkEnable:
                case DmaClkEnable:
                case PkaClkEnable:
                case ChachaClkEnable:
                case CryptoCtl:
                case HostEndian:
                case AhbmSingles:
                case AhbmHprot:
                case AhbmHmastlock:
                case AhbmHnonsec:
                    return true;
            }
            return false;
        }

        private const long AesKey0 = 0x400;
        private const long AesIv0 = 0x440;
        private const long AesCtr0 = 0x460;
        private const long AesBusy = 0x470;
        private const long AesSk = 0x478;
        private const long AesCmacInit = 0x47C;
        private const long AesRemainingBytes = 0x4BC;
        private const long AesControl = 0x4C0;
        private const long HashH0 = 0x640;
        private const long HashH8 = 0x660;
        private const long AutoHwPadding = 0x684;
        private const long HashSelAesMac = 0x6A4;
        private const long HashControl = 0x7C0;
        private const long HashPadEn = 0x7C4;
        private const long HashPadCfg = 0x7C8;
        private const long HashCurLen0 = 0x7CC;
        private const long HashCurLen1 = 0x7D0;
        private const long HashEndianess = 0x7E8;
        private const long AesClkEnable = 0x810;
        private const long HashClkEnable = 0x818;
        private const long DmaClkEnable = 0x820;
        private const long PkaClkEnable = 0x81C;
        private const long ClkStatus = 0x824;
        private const long ChachaClkEnable = 0x858;

        // CLK_STATUS: a clock reads as running once its enable is set, which
        // on the part takes a few cycles and here takes none. mesh-rs's CC310
        // driver enables the PKA clock and waits on this before any
        // public-key work; read as zero, it waited until its watchdog reset.
        private uint ClockStatus()
        {
            uint On(long enable, int bit)
            {
                uint v;
                return regs.TryGetValue(enable, out v) && (v & 1) != 0 ? 1u << bit : 0u;
            }
            return On(AesClkEnable, 0) | On(HashClkEnable, 2) | On(PkaClkEnable, 3)
                | On(ChachaClkEnable, 7) | On(DmaClkEnable, 8);
        }
        private const long CryptoCtl = 0x900;
        private const long CryptoBusy = 0x910;
        private const long HashBusy = 0x91C;
        private const long Version = 0x928;
        private const long GhashBusy = 0x980;
        private const long HostIrr = 0xA00;
        private const long HostImr = 0xA04;
        private const long HostIcr = 0xA08;
        private const long HostEndian = 0xA0C;
        private const long HostSignature = 0xA24;
        private const long SramData = 0xF00;
        private const long SramAddr = 0xF04;
        private const long SramDataReady = 0xF08;
        private const long CcIsIdle = 0xA7C;
        private const long AhbmSingles = 0xB00;
        private const long AhbmHprot = 0xB04;
        private const long AhbmHmastlock = 0xB08;
        private const long AhbmHnonsec = 0xB0C;
        private const long DinMemDmaBusy = 0xC20;
        private const long SrcLliWord0 = 0xC28;
        private const long SrcLliWord1 = 0xC2C;
        private const long SrcSramAddr = 0xC30;
        private const long SrcSramLen = 0xC34;
        private const long DinSramDmaBusy = 0xC38;
        private const long FifoInEmpty = 0xC50;
        private const long DoutMemDmaBusy = 0xD20;
        private const long DstLliWord0 = 0xD28;
        private const long DstLliWord1 = 0xD2C;
        private const long DoutSramDmaBusy = 0xD38;
        private const long DoutFifoEmpty = 0xD50;

        private const uint PathBypass = 0;
        private const uint PathAes = 1;
        private const uint PathHash = 7;
        private const uint ModeSha1 = 1;
        private const uint DoPad = 1u << 2;
        private const uint AesEcb = 0;
        private const uint AesCbc = 1;
        private const uint AesCtr = 2;
        private const uint AesCbcMac = 3;

        private const uint SramToDin = 1u << 4;
        private const uint MemToDin = 1u << 6;
        private const uint DoutToMem = 1u << 7;
        private const uint SymDmaCompleted = 1u << 11;

        private static readonly uint[] K256 =
        {
            0x428a2f98, 0x71374491, 0xb5c0fbcf, 0xe9b5dba5, 0x3956c25b, 0x59f111f1, 0x923f82a4, 0xab1c5ed5,
            0xd807aa98, 0x12835b01, 0x243185be, 0x550c7dc3, 0x72be5d74, 0x80deb1fe, 0x9bdc06a7, 0xc19bf174,
            0xe49b69c1, 0xefbe4786, 0x0fc19dc6, 0x240ca1cc, 0x2de92c6f, 0x4a7484aa, 0x5cb0a9dc, 0x76f988da,
            0x983e5152, 0xa831c66d, 0xb00327c8, 0xbf597fc7, 0xc6e00bf3, 0xd5a79147, 0x06ca6351, 0x14292967,
            0x27b70a85, 0x2e1b2138, 0x4d2c6dfc, 0x53380d13, 0x650a7354, 0x766a0abb, 0x81c2c92e, 0x92722c85,
            0xa2bfe8a1, 0xa81a664b, 0xc24b8b70, 0xc76c51a3, 0xd192e819, 0xd6990624, 0xf40e3585, 0x106aa070,
            0x19a4c116, 0x1e376c08, 0x2748774c, 0x34b0bcb5, 0x391c0cb3, 0x4ed8aa4a, 0x5b9cca4f, 0x682e6ff3,
            0x748f82ee, 0x78a5636f, 0x84c87814, 0x8cc70208, 0x90befffa, 0xa4506ceb, 0xbef9a3f7, 0xc67178f2,
        };

        private readonly Func<ulong, int, byte[]> read;
        private readonly Action<ulong, byte[]> write;
        private readonly Action<string> note;
        private readonly Dictionary<long, uint> regs = new Dictionary<long, uint>();
        private readonly uint[] key = new uint[8];
        private readonly uint[] iv = new uint[4];
        private readonly uint[] ctr = new uint[4];
        private readonly uint[] h = new uint[9];
        private readonly List<byte> pending = new List<byte>();
        private ulong curLen;
        private uint irr;
        private uint imr;
        private uint dstAddr;
        // How far the window reaches before it wraps; nothing here needs to
        // know the part's real size, only that a word written is read back.
        private readonly uint[] sram = new uint[1024];
        private uint sramAddr, sramLatch;
        private uint dstLen;
    }
}

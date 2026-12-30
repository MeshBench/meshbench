//
// NVMC - the nRF52840's non-volatile memory controller, which Renode has not
// got at all.
//
// Renode's nrf52840 platform maps flash as plain writable memory and stops
// there, so the controller that erases and programs it answers only from the
// SVD: every register reads back a default and every task goes nowhere. The
// firmware notices. Adafruit's InternalFS is LittleFS on internal flash, and
// LittleFS cannot format a volume it cannot erase, so MeshCore comes up saying
//
//     DEBUG: Generating new keypair
//     DEBUG: IdentityStore::save() failed
//
// on every boot. A repeater with no filesystem has no preferences and no stored
// identity, which is not a small thing: simple_repeater's allowPacketForward
// reads its region transport codes, loop-detect table and hop caps out of them,
// and a board that hears every advert and forwards none looks for all the world
// like a broken radio. It is a missing peripheral three layers down.
//
// It also explains why the boards regenerate the same identity: with nothing
// saved they make a fresh keypair each boot, and the Arduino core seeds its PRNG
// from the radio, which answers the same number to every node.
//
// What is modelled: READY, the erase tasks, CONFIG, and how long each takes, at
// the product specification's 85 ms a page and 41 us a word. Firmware polls
// READY, so it waits here as long as it does on a board, and a companion saving
// its contacts stops for seconds. What is not: interrupts still run while the
// real CPU is halted, and a partial erase
// finishes at once.
//
// Write protection is deliberately not enforced. On the part, programming needs
// CONFIG.WEN and a write without it is dropped. Here the bus writes straight
// into mapped memory whatever CONFIG says, because Renode gives the peripheral
// no way to intercept them - so a firmware bug that programs without enabling
// writes would pass here and fail on copper. That is a gap worth knowing about
// rather than one worth pretending away.
//
using System;
using System.Linq;
using System.IO;
using Antmicro.Renode.Core;
using Antmicro.Renode.Core.Structure.Registers;
using Antmicro.Renode.Logging;
using Antmicro.Renode.Peripherals.Bus;
using Antmicro.Renode.Peripherals.MTD;

namespace Antmicro.Renode.Peripherals.MTD
{
    public class NRF52840_NVMC : BasicDoubleWordPeripheral, IKnownSize
    {
        public NRF52840_NVMC(IMachine machine) : base(machine)
        {
            keepPath = Environment.GetEnvironmentVariable("MESHBENCH_FLASH_KEEP");
            wholeKeepPath = Environment.GetEnvironmentVariable("MESHBENCH_FLASH_KEEP_ALL");
            boardKeepPath = Environment.GetEnvironmentVariable("MESHBENCH_FLASH_KEEP_BOARD");
            ulong start;
            if(ulong.TryParse(Environment.GetEnvironmentVariable("MESHBENCH_FLASH_KEEP_START"), out start)
               && start < KeepEnd)
            {
                keepStart = start;
            }
            wear = new FlashWear(Environment.GetEnvironmentVariable("MESHBENCH_FLASH_WEAR"), (int)FlashSize);
            DefineRegisters();
        }

        public long Size => 0x1000;

        private void DefineRegisters()
        {
            // The erase happens inside the write that asks for it, and the part
            // stays busy for as long as a real one takes.
            Registers.Ready.Define(this)
                .WithFlag(0, FieldMode.Read, valueProviderCallback: _ => IsReady(), name: "READY")
                .WithReservedBits(1, 31)
            ;
            Registers.ReadyNext.Define(this)
                .WithFlag(0, FieldMode.Read, valueProviderCallback: _ => true, name: "READYNEXT")
                .WithReservedBits(1, 31)
            ;

            // Flash going back to read-only is where a write or an erase has
            // finished, so that is where the filesystem is kept: see Keep.
            Registers.Config.Define(this)
                .WithEnumField<DoubleWordRegister, ConfigMode>(0, 2, out config, name: "WEN",
                    changeCallback: (was, now) =>
                    {
                        if(now == ConfigMode.WriteEnable && was != ConfigMode.WriteEnable)
                        {
                            BeginProgramming();
                        }
                        else if(was == ConfigMode.WriteEnable && now != ConfigMode.WriteEnable)
                        {
                            EndProgramming();
                        }
                        if(was != ConfigMode.ReadOnly && now == ConfigMode.ReadOnly)
                        {
                            Keep();
                        }
                    })
                .WithReservedBits(2, 30)
            ;

            // The address of any word in the page decides the page: the part
            // ignores the low bits, and firmware relies on that rather than
            // aligning first.
            Registers.ErasePage.Define(this)
                .WithValueField(0, 32, FieldMode.Write, name: "ERASEPAGE",
                    writeCallback: (_, val) => ErasePage((ulong)val))
            ;
            Registers.ErasePcr0.Define(this)
                .WithValueField(0, 32, FieldMode.Write, name: "ERASEPCR0",
                    writeCallback: (_, val) => ErasePage((ulong)val))
            ;

            // A partial erase is a whole erase here. It exists so a long erase
            // can be broken up without starving an interrupt, and no firmware here
            // uses it.
            Registers.ErasePagePartial.Define(this)
                .WithValueField(0, 32, FieldMode.Write, name: "ERASEPAGEPARTIAL",
                    writeCallback: (_, val) => ErasePage((ulong)val))
            ;
            Registers.ErasePagePartialCfg.Define(this)
                .WithValueField(0, 7, name: "DURATION")
                .WithReservedBits(7, 25)
            ;

            Registers.EraseAll.Define(this)
                .WithFlag(0, FieldMode.Write, name: "ERASEALL", writeCallback: (_, val) =>
                {
                    if(val)
                    {
                        Erase(FlashStart, FlashSize);
                        this.Log(LogLevel.Info, "ERASEALL: the whole of flash is now blank");
                    }
                })
                .WithReservedBits(1, 31)
            ;

            Registers.EraseUicr.Define(this)
                .WithFlag(0, FieldMode.Write, name: "ERASEUICR", writeCallback: (_, val) =>
                {
                    if(val)
                    {
                        Erase(UicrStart, UicrSize);
                    }
                })
                .WithReservedBits(1, 31)
            ;

            // The instruction cache. Nothing here caches anything, so these are
            // accepted and counted at zero rather than left to the SVD, which
            // logs a warning on every access and buries the interesting ones.
            Registers.ICacheConfig.Define(this)
                .WithFlag(0, name: "CACHEEN")
                .WithReservedBits(1, 7)
                .WithFlag(8, name: "CACHEPROFEN")
                .WithReservedBits(9, 23)
            ;
            Registers.ICacheHit.Define(this)
                .WithValueField(0, 32, FieldMode.Read, valueProviderCallback: _ => 0, name: "HITS")
            ;
            Registers.ICacheMiss.Define(this)
                .WithValueField(0, 32, FieldMode.Read, valueProviderCallback: _ => 0, name: "MISSES")
            ;
        }

        // Firmware asks READY before each word it writes, which is the only
        // sign of a write there is, so each asking in write mode is charged as
        // one word. Time moves in steps longer than a word, so a little is
        // allowed to be owed.
        private bool IsReady()
        {
            var now = Micros();
            if(PowerCut.Now(now, ref nextLook))
            {
                CutNow(now);
            }
            if(busyUntil > now + Owed)
            {
                return false;
            }
            if(open)
            {
                busyUntil = Math.Max(now, busyUntil) + WordMicros;
            }
            return true;
        }

        // Only a wait on flash gets here, so this is a cut that lands in one.
        private void CutNow(double now)
        {
            if(open)
            {
                EndProgramming();
                SaveAndCut("a write");
            }
            if(erasing != null && busyUntil > now)
            {
                CutErase(1 - Math.Min(1, (busyUntil - now) / EraseMicros));
            }
        }

        private void CutErase(double share)
        {
            sysbus.WriteBytes(PowerCut.HalfErased(erasing, share, erasingAt), erasingAt);
            Changed(erasingAt, PageSize);
            SaveAndCut(string.Format("the erase of the page at 0x{0:X}", erasingAt));
        }

        private void SaveAndCut(string during)
        {
            Keep();
            FlushWhole();
            PowerCut.Off(during);
        }

        private double Micros()
        {
            return sysbus.Machine.ElapsedVirtualTime.TimeElapsed.TotalMicroseconds;
        }

        private void ErasePage(ulong address)
        {
            busyUntil = Math.Max(Micros(), busyUntil) + EraseMicros;
            var page = address & ~(PageSize - 1);
            if(page >= FlashStart + FlashSize)
            {
                // Out of range rather than fatal: the UICR has its own task, and
                // a stray address is the firmware's mistake to see, not a reason
                // to take the machine down.
                this.Log(LogLevel.Warning, "ERASEPAGE for 0x{0:X}, which is not in flash", address);
                return;
            }
            erasing = sysbus.ReadBytes(page, (int)PageSize);
            erasingAt = page;
            Erase(page, PageSize);
            if(PowerCut.At("erase"))
            {
                CutErase(0.5);
            }
        }

        private void Erase(ulong start, ulong size)
        {
            // Blank is 0xFF: the part erases to ones and programming only clears
            // bits. LittleFS checks for that pattern to decide a block is free,
            // so zeroing here would leave it reading a volume full of data it
            // could not parse.
            var blank = new byte[PageSize];
            for(var i = 0; i < blank.Length; i++)
            {
                blank[i] = 0xFF;
            }
            for(ulong at = start; at < start + size; at += PageSize)
            {
                var run = Math.Min(PageSize, start + size - at);
                sysbus.WriteBytes(blank, at, (int)run);
            }
            if(start < FlashStart + FlashSize)
            {
                wear.Erased((long)start, (long)size);
                Changed(start, size);
            }
        }

        // Programming only clears bits: a one written over a zero leaves the
        // zero. Firmware relies on that to pack records - Stage0's journal
        // writes a whole word with 0xFF in the lanes another record owns - but
        // the bus writes straight into mapped memory and replaces the word, so
        // that record's last bytes became FF, its CRC failed, and the journal
        // looked empty. Renode gives no per-write hook on memory, so the rule
        // is applied over the write window instead: what flash held when
        // CONFIG enabled writing, ANDed with what it holds when writing ends.
        // A byte written twice within one window keeps only the last write's
        // zeros; no firmware here does that.
        public override void Reset()
        {
            // A reset is how an MBR copy of a new bootloader ends, so what it
            // copied is kept here rather than one word at a time as it went.
            FlushWhole();
            base.Reset();
            open = false;
        }

        // Every window is paid for by the firmware's own speed: the MBR, and a
        // bootloader writing without its SoftDevice, open one for each word,
        // and a bootloader copy is tens of thousands of them. So the snapshot
        // goes into buffers kept between windows, the comparison runs a page
        // at a time and looks at bytes only where a page differs, and what it
        // finds is a range, which decides what is kept.
        private void BeginProgramming()
        {
            before = before ?? new byte[FlashSize];
            now = now ?? new byte[FlashSize];
            sysbus.ReadBytes(FlashStart, (int)FlashSize, before, 0);
            open = true;
        }

        private void EndProgramming()
        {
            if(!open)
            {
                return;
            }
            open = false;
            sysbus.ReadBytes(FlashStart, (int)FlashSize, now, 0);
            for(var page = 0; page < now.Length; page += (int)PageSize)
            {
                var was = new ReadOnlySpan<byte>(before, page, (int)PageSize);
                if(was.SequenceEqual(new ReadOnlySpan<byte>(now, page, (int)PageSize)))
                {
                    continue;
                }
                Changed((ulong)page, PageSize);
                var cut = PowerCut.At("write");
                if(cut)
                {
                    var half = new ReadOnlySpan<byte>(now, page, (int)PageSize).ToArray();
                    PowerCut.HalfWritten(was.ToArray(), half);
                    half.CopyTo(now, page);
                }
                var fixedAny = cut;
                for(var i = page; i < page + (int)PageSize; i++)
                {
                    var kept = (byte)(now[i] & before[i]);
                    fixedAny |= kept != now[i];
                    now[i] = kept;
                }
                if(fixedAny)
                {
                    sysbus.WriteBytes(now, FlashStart + (ulong)page, page, (int)PageSize);
                }
                if(cut)
                {
                    SaveAndCut(string.Format("a write to the page at 0x{0:X}", page));
                }
            }
        }

        private void Changed(ulong start, ulong size)
        {
            var end = start + size;
            fsChanged |= start < KeepEnd && end > keepStart;
            if(end <= BootloaderStart())
            {
                return;
            }
            // The settings page and the MBR's parameter page are where a
            // transfer is committed or a copy is recorded, and a node stopped
            // just after either has to come back to it, so those are kept at
            // once. They are written a handful of times an update.
            if(end > MbrParamsPage)
            {
                wholeNow = true;
            }
            wholeChanged = true;
        }

        // Keep writes the filesystem's pages to the node's own directory, so
        // what the firmware stored is there when the node next starts (#565).
        // Renode builds flash from the image at every start, so without this
        // a board kept its preferences and identity only until it was stopped.
        // The region is every page from the end of the application to the
        // bootloader, which MeshBench works out from the image: MeshCore keeps
        // its files in the Adafruit core's InternalFS at the top of it, and
        // mesh-rs its store lower down, and a board keeps whatever is there.
        private void Keep()
        {
            if(wholeNow)
            {
                FlushWhole();
            }
            if(!fsChanged || string.IsNullOrEmpty(keepPath))
            {
                return;
            }
            fsChanged = false;
            WriteKept(keepPath, sysbus.ReadBytes(keepStart, (int)(KeepEnd - keepStart)));
        }

        // The whole flash, with its UICR after it, kept per node rather than
        // per build once the bootloader's part of it - the bootloader, its
        // settings page and the MBR's parameter page - has changed: a
        // bootloader and SoftDevice an update installed stay on the board
        // whatever it runs next, as on copper, and an update stopped part way
        // is there when the node next starts. Not on every filesystem write,
        // because a whole megabyte each time would be most of what the node did.
        private void FlushWhole()
        {
            var due = wholeChanged;
            wholeChanged = false;
            wholeNow = false;
            if(!due || (string.IsNullOrEmpty(wholeKeepPath) && string.IsNullOrEmpty(boardKeepPath)))
            {
                return;
            }
            var flash = sysbus.ReadBytes(FlashStart, (int)FlashSize);
            if(!string.IsNullOrEmpty(wholeKeepPath))
            {
                WriteKept(wholeKeepPath, flash);
            }
            if(!string.IsNullOrEmpty(boardKeepPath))
            {
                WriteKept(boardKeepPath, flash.Concat(sysbus.ReadBytes(UicrStart, (int)UicrSize)).ToArray());
            }
        }

        // Where UICR says the bootloader starts. A board with no bootloader
        // address set has only its settings page.
        private ulong BootloaderStart()
        {
            var start = (ulong)sysbus.ReadDoubleWord(UicrStart + BootloaderAddr);
            return start >= SettingsPage || start < FlashStart ? SettingsPage : start;
        }

        private void WriteKept(string path, byte[] bytes)
        {
            try
            {
                var tmp = path + ".tmp";
                File.WriteAllBytes(tmp, bytes);
                File.Copy(tmp, path, true);
                File.Delete(tmp);
            }
            catch(Exception e)
            {
                this.Log(LogLevel.Warning, "could not keep flash at {0}: {1}", path, e.Message);
            }
        }

        private readonly FlashWear wear;
        private readonly string keepPath;
        private readonly string wholeKeepPath;
        private readonly string boardKeepPath;
        private double busyUntil;
        private double nextLook;
        private byte[] erasing;
        private ulong erasingAt;
        private const double EraseMicros = 85000;
        private const double WordMicros = 41;
        private const double Owed = 1000;
        private byte[] before;
        private byte[] now;
        private bool open;
        private bool fsChanged;
        private bool wholeChanged;
        private bool wholeNow;
        private IEnumRegisterField<ConfigMode> config;

        private ulong keepStart = 0xED000;
        private const ulong KeepEnd = 0xF4000;
        private const ulong SettingsPage = 0xFF000;
        private const ulong MbrParamsPage = 0xFE000;
        private const ulong BootloaderAddr = 0x14;

        private const ulong PageSize = 0x1000;
        private const ulong FlashStart = 0x0;
        private const ulong FlashSize = 0x100000;
        private const ulong UicrStart = 0x10001000;
        private const ulong UicrSize = 0x1000;

        private enum ConfigMode
        {
            ReadOnly = 0,
            WriteEnable = 1,
            EraseEnable = 2,
        }

        private enum Registers : long
        {
            Ready = 0x400,
            ReadyNext = 0x408,
            Config = 0x504,
            ErasePage = 0x508,
            EraseAll = 0x50C,
            ErasePcr0 = 0x510,
            EraseUicr = 0x514,
            ErasePagePartial = 0x518,
            ErasePagePartialCfg = 0x51C,
            ICacheConfig = 0x540,
            ICacheHit = 0x548,
            ICacheMiss = 0x54C,
        }
    }
}

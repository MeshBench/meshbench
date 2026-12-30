//
// NRF52840_QSPI - the nRF52840's QSPI controller and the NOR flash chip on the
// other end of it, which Renode's nrf52840 platform has neither of.
//
// Boards that carry external flash - the SenseCAP Solar P1's 2 MB P25Q16H, the
// ThinkNode M1's - stage an over-the-air update there: the running image stays
// in internal flash, the new one is written to QSPI as it arrives, and Stage0
// copies it inward at the next boot. With nothing at 0x40029000 the firmware's
// QSPI driver waits for a READY event that never comes, `ota stage` answers
// nothing, and the update looks like a lossy link rather than a missing chip.
//
// One flash array, reached two ways, because that is how the board reaches it:
//
//   - The controller, as the application drives it through nrfx_qspi: READ,
//     WRITE and ERASE tasks moving data by EasyDMA, custom instructions through
//     CINSTRCONF/CINSTRDAT for the chip's own commands, STATUS carrying the
//     chip's status register, and the READY event and its interrupt.
//
//   - Plain GPIO, as Stage0 drives it: Stage0 is 4 KB and has no room for the
//     driver, so it bit-bangs SPI mode 0 on the same pins - clock, chip select,
//     IO0 out and IO1 in. The pins are wired to this peripheral in the board's
//     platform description and it answers on IO1 through the GPIO port.
//
// The chip is a generic SPI NOR flash: 4 KB sectors, 256-byte pages, erase to
// ones and program by clearing bits. JEDEC ID and size are parameters, so a
// board declares the part it carries. Write-enable is enforced on the bit-banged
// path, where the firmware has to send it, and not on the controller's WRITE
// and ERASE tasks, which send it themselves on the real part.
//
// The write-in-progress bit stays set for the part's own erase and page program
// times. READY says a command has been sent, not that the chip has finished.
//
// What is not modelled: quad I/O as anything other than the
// same bytes, execute-in-place at 0x12000000, and deep power-down beyond
// accepting its commands.
//
// The flash survives a reset, as the chip does; Keep writes it to the node's
// directory after each change, so it also survives the node being stopped.
//
using System;
using System.IO;
using Antmicro.Renode.Core;
using Antmicro.Renode.Core.Structure.Registers;
using Antmicro.Renode.Logging;
using Antmicro.Renode.Peripherals.Bus;

namespace Antmicro.Renode.Peripherals.MTD
{
    public class NRF52840_QSPI : BasicDoubleWordPeripheral, IKnownSize, IGPIOReceiver
    {
        public NRF52840_QSPI(IMachine machine, IGPIOReceiver gpio = null, int sckPin = -1,
            int csPin = -1, int io0Pin = -1, int io1Pin = -1, int sizeBytes = 0x200000,
            int jedecId = 0x856015,
            int eraseMicros = 45000, int programMicros = 400) : base(machine)
        {
            this.gpio = gpio;
            this.sckPin = sckPin;
            this.csPin = csPin;
            this.io0Pin = io0Pin;
            this.io1Pin = io1Pin;
            this.jedecId = jedecId;
            this.eraseMicros = eraseMicros;
            this.programMicros = programMicros;
            flash = new byte[sizeBytes];
            for(var i = 0; i < flash.Length; i++)
            {
                flash[i] = 0xFF;
            }
            keepPath = Environment.GetEnvironmentVariable("MESHBENCH_QSPI_KEEP");
            wear = new FlashWear(Environment.GetEnvironmentVariable("MESHBENCH_QSPI_WEAR"), sizeBytes);
            Load();
            IRQ = new GPIO();
            DefineRegisters();
            Reset();
        }

        public long Size => 0x1000;

        public GPIO IRQ { get; }

        public override void Reset()
        {
            // The flash is a separate chip: a reset of the MCU leaves it alone.
            base.Reset();
            csLow = false;
            sck = false;
            io0 = false;
            wel = false;
            UpdateIrq();
        }

        // --- the controller --------------------------------------------------

        private void DefineRegisters()
        {
            Registers.TasksActivate.Define(this)
                .WithFlag(0, FieldMode.Write, name: "TASKS_ACTIVATE", writeCallback: (_, v) => { if(v) Ready(); });
            Registers.TasksReadStart.Define(this)
                .WithFlag(0, FieldMode.Write, name: "TASKS_READSTART", writeCallback: (_, v) => { if(v) Read(); });
            Registers.TasksWriteStart.Define(this)
                .WithFlag(0, FieldMode.Write, name: "TASKS_WRITESTART", writeCallback: (_, v) => { if(v) Write(); });
            Registers.TasksEraseStart.Define(this)
                .WithFlag(0, FieldMode.Write, name: "TASKS_ERASESTART", writeCallback: (_, v) => { if(v) EraseTask(); });
            Registers.TasksDeactivate.Define(this)
                .WithFlag(0, FieldMode.Write, name: "TASKS_DEACTIVATE", writeCallback: (_, v) => { if(v) Ready(); });

            Registers.EventsReady.Define(this)
                .WithFlag(0, out ready, name: "EVENTS_READY", writeCallback: (_, __) => UpdateIrq());

            Registers.Inten.Define(this)
                .WithFlag(0, out inten, name: "READY", writeCallback: (_, __) => UpdateIrq());
            Registers.Intenset.Define(this)
                .WithFlag(0, name: "READY", valueProviderCallback: _ => inten.Value,
                    writeCallback: (_, v) => { if(v) inten.Value = true; UpdateIrq(); });
            Registers.Intenclr.Define(this)
                .WithFlag(0, name: "READY", valueProviderCallback: _ => inten.Value,
                    writeCallback: (_, v) => { if(v) inten.Value = false; UpdateIrq(); });

            Registers.Enable.Define(this).WithFlag(0, name: "ENABLE");
            Registers.ReadSrc.Define(this).WithValueField(0, 32, out readSrc, name: "READ.SRC");
            Registers.ReadDst.Define(this).WithValueField(0, 32, out readDst, name: "READ.DST");
            Registers.ReadCnt.Define(this).WithValueField(0, 32, out readCnt, name: "READ.CNT");
            Registers.WriteDst.Define(this).WithValueField(0, 32, out writeDst, name: "WRITE.DST");
            Registers.WriteSrc.Define(this).WithValueField(0, 32, out writeSrc, name: "WRITE.SRC");
            Registers.WriteCnt.Define(this).WithValueField(0, 32, out writeCnt, name: "WRITE.CNT");
            Registers.ErasePtr.Define(this).WithValueField(0, 32, out erasePtr, name: "ERASE.PTR");
            Registers.EraseLen.Define(this).WithValueField(0, 2, out eraseLen, name: "ERASE.LEN");

            // Pin selections, interface and timing configuration: held so they
            // read back, and nothing here depends on them.
            Registers.PselSck.Define(this).WithValueField(0, 32, name: "PSEL.SCK");
            Registers.PselCsn.Define(this).WithValueField(0, 32, name: "PSEL.CSN");
            Registers.PselIo0.Define(this).WithValueField(0, 32, name: "PSEL.IO0");
            Registers.PselIo1.Define(this).WithValueField(0, 32, name: "PSEL.IO1");
            Registers.PselIo2.Define(this).WithValueField(0, 32, name: "PSEL.IO2");
            Registers.PselIo3.Define(this).WithValueField(0, 32, name: "PSEL.IO3");
            Registers.XipOffset.Define(this).WithValueField(0, 32, name: "XIPOFFSET");
            Registers.IfConfig0.Define(this).WithValueField(0, 32, name: "IFCONFIG0");
            Registers.IfConfig1.Define(this).WithValueField(0, 32, name: "IFCONFIG1");
            Registers.DpmDur.Define(this).WithValueField(0, 32, name: "DPMDUR");
            Registers.AddrConf.Define(this).WithValueField(0, 32, name: "ADDRCONF");
            Registers.IfTiming.Define(this).WithValueField(0, 32, name: "IFTIMING");

            // READY is bit 3; the chip's own status register is the top byte,
            // where bit 0 says an erase or a write is still under way.
            Registers.Status.Define(this)
                .WithValueField(0, 32, FieldMode.Read, name: "STATUS",
                    valueProviderCallback: _ => (1u << 3) | ((uint)StatusRegister << 24));

            Registers.CinstrDat0.Define(this).WithValueField(0, 32, out dat0, name: "CINSTRDAT0");
            Registers.CinstrDat1.Define(this).WithValueField(0, 32, out dat1, name: "CINSTRDAT1");
            Registers.CinstrConf.Define(this)
                .WithValueField(0, 32, name: "CINSTRCONF", writeCallback: (_, v) => Cinstr((uint)v));
        }

        private void Ready()
        {
            ready.Value = true;
            UpdateIrq();
        }

        private void UpdateIrq()
        {
            IRQ.Set(ready.Value && inten.Value);
        }

        private void Read()
        {
            var at = (int)readSrc.Value;
            var n = (int)readCnt.Value;
            if(InRange(at, n))
            {
                var bytes = new byte[n];
                Array.Copy(flash, at, bytes, 0, n);
                sysbus.WriteBytes(bytes, readDst.Value);
            }
            Ready();
        }

        private void Write()
        {
            var at = (int)writeDst.Value;
            var n = (int)writeCnt.Value;
            if(InRange(at, n))
            {
                Program(at, sysbus.ReadBytes(writeSrc.Value, n));
                Busy(programMicros * Math.Ceiling(n / (double)PageSize));
            }
            Ready();
        }

        private void EraseTask()
        {
            var at = (int)erasePtr.Value;
            switch((int)eraseLen.Value)
            {
                case 0: Erase(at & ~(SectorSize - 1), SectorSize); break;
                case 1: Erase(at & ~(BlockSize - 1), BlockSize); break;
                default: Erase(0, flash.Length); break;
            }
            Ready();
        }

        // A custom instruction: an opcode and up to eight bytes either way
        // through CINSTRDAT0/1. LENGTH counts the opcode.
        private void Cinstr(uint conf)
        {
            var opcode = (byte)conf;
            var length = (int)((conf >> 8) & 0xF);
            var reply = Answer(opcode);
            if(reply != null)
            {
                ulong both = 0;
                for(var i = 0; i < reply.Length && i < Math.Max(0, length - 1); i++)
                {
                    both |= (ulong)reply[i] << (8 * i);
                }
                dat0.Value = (uint)both;
                dat1.Value = (uint)(both >> 32);
            }
            else
            {
                Command(opcode);
            }
            Ready();
        }

        // --- the bit-banged path, for Stage0 ---------------------------------

        public void OnGPIO(int number, bool value)
        {
            if(number == csPin)
            {
                if(!value && !csLow)
                {
                    csLow = true;
                    BeginTransaction();
                }
                else if(value && csLow)
                {
                    csLow = false;
                    EndTransaction();
                }
                return;
            }
            if(number == io0Pin)
            {
                io0 = value;
                return;
            }
            if(number != sckPin)
            {
                return;
            }
            var edge = csLow && value != sck;
            sck = value;
            if(!edge)
            {
                return;
            }
            if(value)
            {
                inByte = (byte)((inByte << 1) | (io0 ? 1 : 0));
                if(++bitCount == 8)
                {
                    bitCount = 0;
                    outByte = Byte(inByte);
                }
            }
            else
            {
                Drive((outByte >> (7 - bitCount)) & 1);
            }
        }

        private void BeginTransaction()
        {
            bitCount = 0;
            index = 0;
            opcode = 0;
            address = 0;
            outByte = 0xFF;
            Drive(1);
        }

        private void EndTransaction()
        {
            switch(opcode)
            {
                case 0x20:
                    if(Enabled()) Erase((int)address & ~(SectorSize - 1), SectorSize);
                    break;
                case 0x52:
                    if(Enabled()) Erase((int)address & ~(0x8000 - 1), 0x8000);
                    break;
                case 0xD8:
                    if(Enabled()) Erase((int)address & ~(BlockSize - 1), BlockSize);
                    break;
                case 0x60:
                case 0xC7:
                    if(Enabled()) Erase(0, flash.Length);
                    break;
                case 0x02:
                    if(wel) Busy(programMicros);
                    wel = false;
                    break;
            }
        }

        // One byte in from the host, and the byte to shift out next.
        private byte Byte(byte b)
        {
            var at = index++;
            if(at == 0)
            {
                opcode = b;
                var reply = Answer(b);
                if(reply != null)
                {
                    answer = reply;
                    return reply[0];
                }
                Command(b);
                if(b == 0x02 && !wel)
                {
                    this.Log(LogLevel.Warning, "page program without write enable; ignored");
                }
                return 0xFF;
            }
            switch(opcode)
            {
                case 0x05:
                case 0x35:
                case 0x9F:
                    return answer[Math.Min(at, answer.Length - 1)];
                case 0x03:
                    if(at <= 3)
                    {
                        address = (address << 8) | b;
                        return at == 3 ? Peek() : (byte)0xFF;
                    }
                    return Peek();
                case 0x0B:
                    if(at <= 3)
                    {
                        address = (address << 8) | b;
                        return 0xFF;
                    }
                    return Peek();
                case 0x02:
                    if(at <= 3)
                    {
                        address = (address << 8) | b;
                        return 0xFF;
                    }
                    if(wel)
                    {
                        var page = (int)address & ~(PageSize - 1);
                        var off = ((int)address + at - 4) % PageSize;
                        Program(page + off, new[] { b });
                    }
                    return 0xFF;
                case 0x20:
                case 0x52:
                case 0xD8:
                    if(at <= 3)
                    {
                        address = (address << 8) | b;
                    }
                    return 0xFF;
            }
            return 0xFF;
        }

        // The next byte of a read, advancing through the array and wrapping at
        // its end as the part does.
        private byte Peek()
        {
            var b = flash[address % (uint)flash.Length];
            address++;
            return b;
        }

        private void Drive(int level)
        {
            if(gpio != null && io1Pin >= 0)
            {
                gpio.OnGPIO(io1Pin, level != 0);
            }
        }

        private bool Enabled()
        {
            if(!wel)
            {
                this.Log(LogLevel.Warning, "erase 0x{0:X2} without write enable; ignored", opcode);
                return false;
            }
            wel = false;
            return true;
        }

        // --- the chip --------------------------------------------------------

        // Opcodes that answer bytes: status registers and the JEDEC ID. Null
        // for anything else.
        private byte[] Answer(byte op)
        {
            switch(op)
            {
                case 0x05: return new[] { StatusRegister, StatusRegister, StatusRegister, StatusRegister };
                case 0x35: return new byte[] { 0x02, 0x02, 0x02, 0x02 }; // QE set, as nrfx leaves it
                case 0x9F: return new[] { (byte)(jedecId >> 16), (byte)(jedecId >> 8), (byte)jedecId };
            }
            return null;
        }

        private void Command(byte op)
        {
            switch(op)
            {
                case 0x06: wel = true; break;
                case 0x04: wel = false; break;
                // Status writes, reset, power-down and release: accepted, and
                // nothing here changes because of them.
            }
        }

        private byte StatusRegister
        {
            get
            {
                var busy = Micros() < busyUntil;
                if(busy && erasing != null && PowerCut.Now(Micros(), ref nextLook))
                {
                    CutErase(1 - Math.Min(1, (busyUntil - Micros()) / erasingMicros));
                }
                return (byte)((wel ? 0x02 : 0x00) | (busy ? 0x01 : 0x00));
            }
        }

        private void CutErase(double share)
        {
            PowerCut.HalfErased(erasing, share, (ulong)erasingAt).CopyTo(flash, erasingAt);
            Keep(erasingAt, erasing.Length);
            PowerCut.Off(string.Format("the erase of the external flash at 0x{0:X}", erasingAt));
        }

        private double Micros()
        {
            return sysbus.Machine.ElapsedVirtualTime.TimeElapsed.TotalMicroseconds;
        }

        private void Busy(double micros)
        {
            busyUntil = Math.Max(Micros(), busyUntil) + micros;
        }

        private void Program(int at, byte[] data)
        {
            erasing = null;
            var cut = PowerCut.At("write");
            for(var i = 0; i < (cut ? data.Length / 2 : data.Length) && at + i < flash.Length; i++)
            {
                flash[at + i] &= data[i];
            }
            Keep(at, data.Length);
            if(cut)
            {
                PowerCut.Off(string.Format("a write to the external flash at 0x{0:X}", at));
            }
        }

        private void Erase(int at, int n)
        {
            erasingAt = at;
            erasing = new byte[Math.Min(n, flash.Length - at)];
            Array.Copy(flash, at, erasing, 0, erasing.Length);
            for(var i = at; i < at + n && i < flash.Length; i++)
            {
                flash[i] = 0xFF;
            }
            wear.Erased(at, n);
            erasingMicros = (double)eraseMicros * (n <= SectorSize ? 1 : n <= BlockSize ? 4 : n / BlockSize * 4);
            Busy(erasingMicros);
            Keep(at, n);
            if(PowerCut.At("erase"))
            {
                CutErase(0.5);
            }
        }

        private bool InRange(int at, int n)
        {
            if(at >= 0 && n >= 0 && at + n <= flash.Length)
            {
                return true;
            }
            this.Log(LogLevel.Warning, "0x{0:X} bytes at 0x{1:X} is past the end of a 0x{2:X}-byte flash", n, at, flash.Length);
            return false;
        }

        // --- keeping it ------------------------------------------------------

        private void Load()
        {
            if(string.IsNullOrEmpty(keepPath) || !File.Exists(keepPath))
            {
                return;
            }
            try
            {
                var bytes = File.ReadAllBytes(keepPath);
                Array.Copy(bytes, flash, Math.Min(bytes.Length, flash.Length));
            }
            catch(Exception e)
            {
                this.Log(LogLevel.Warning, "could not read the kept flash: {0}", e.Message);
            }
        }

        // Only the bytes that changed: an update writes half a megabyte a page
        // at a time, and rewriting the whole chip for each page would be most
        // of the run.
        private void Keep(int at, int n)
        {
            if(string.IsNullOrEmpty(keepPath))
            {
                return;
            }
            try
            {
                using(var f = new FileStream(keepPath, FileMode.OpenOrCreate, FileAccess.Write))
                {
                    if(f.Length < flash.Length)
                    {
                        f.Seek(f.Length, SeekOrigin.Begin);
                        var pad = new byte[flash.Length - f.Length];
                        for(var i = 0; i < pad.Length; i++)
                        {
                            pad[i] = 0xFF;
                        }
                        f.Write(pad, 0, pad.Length);
                    }
                    n = Math.Min(n, flash.Length - at);
                    f.Seek(at, SeekOrigin.Begin);
                    f.Write(flash, at, n);
                }
            }
            catch(Exception e)
            {
                this.Log(LogLevel.Warning, "could not keep the flash: {0}", e.Message);
            }
        }

        private const int PageSize = 256;
        private const int SectorSize = 4096;
        private const int BlockSize = 65536;

        private readonly IGPIOReceiver gpio;
        private readonly int sckPin;
        private readonly int csPin;
        private readonly int io0Pin;
        private readonly int io1Pin;
        private readonly int jedecId;
        private readonly byte[] flash;
        private readonly FlashWear wear;
        private double nextLook;
        private byte[] erasing;
        private int erasingAt;
        private double erasingMicros;
        private readonly string keepPath;

        private readonly int eraseMicros, programMicros;
        private double busyUntil;
        private IFlagRegisterField ready;
        private IFlagRegisterField inten;
        private IValueRegisterField readSrc, readDst, readCnt;
        private IValueRegisterField writeDst, writeSrc, writeCnt;
        private IValueRegisterField erasePtr, eraseLen;
        private IValueRegisterField dat0, dat1;

        private bool csLow, sck, io0, wel;
        private int bitCount, index;
        private byte inByte, outByte, opcode;
        private byte[] answer = new byte[] { 0xFF };
        private uint address;

        private enum Registers
        {
            TasksActivate = 0x000,
            TasksReadStart = 0x004,
            TasksWriteStart = 0x008,
            TasksEraseStart = 0x00C,
            TasksDeactivate = 0x010,
            EventsReady = 0x100,
            Inten = 0x300,
            Intenset = 0x304,
            Intenclr = 0x308,
            Enable = 0x500,
            ReadSrc = 0x504,
            ReadDst = 0x508,
            ReadCnt = 0x50C,
            WriteDst = 0x510,
            WriteSrc = 0x514,
            WriteCnt = 0x518,
            ErasePtr = 0x51C,
            EraseLen = 0x520,
            PselSck = 0x524,
            PselCsn = 0x528,
            PselIo0 = 0x530,
            PselIo1 = 0x534,
            PselIo2 = 0x538,
            PselIo3 = 0x53C,
            XipOffset = 0x540,
            IfConfig0 = 0x544,
            IfConfig1 = 0x600,
            Status = 0x604,
            DpmDur = 0x614,
            AddrConf = 0x624,
            CinstrConf = 0x634,
            CinstrDat0 = 0x638,
            CinstrDat1 = 0x63C,
            IfTiming = 0x640,
        }
    }
}

//
// RADIO - the nRF52840's 2.4 GHz radio in its Bluetooth modes, on the
// timeline the product specification gives it.
//
// Renode's NRF52840_Radio ramps up at once, raises ADDRESS at START, and
// schedules END and DISABLED for the next synchronisation point - up to a
// millisecond late at MeshBench's quantum. A SoftDevice runs Bluetooth from
// those instants: it captures ADDRESS and END into TIMER0 through PPI, times
// the reply 150 us after the last bit, and closes a receive window 99 us after
// RXEN. With Renode's timing it accepts a connection and drops it two events
// later. Renode's also writes the first payload byte where the in-RAM S1 byte
// belongs and has no device-address match.
//
// Every step here runs off one clock-source timer, which fires at its exact
// instant inside a quantum: TXEN or RXEN, the ramp-up (40 us fast, 140 us
// otherwise), START, ADDRESS after the preamble and access address, END after
// the header, payload and CRC, then DISABLED. A frame from the other device
// waits until a receive START whose logical addresses include its access
// address, and arrives as it would on air. Only the Bluetooth 1 and 2 Mbit/s
// modes are modelled; IEEE 802.15.4 and Long Range are not used by anything
// MeshBench runs. Every CRC is good: corruption is the RF engine's business,
// and nothing reaches this model that the engine has not already delivered.
//
using System;
using System.Collections.Concurrent;

using Antmicro.Renode.Core;
using Antmicro.Renode.Logging;
using Antmicro.Renode.Peripherals.Bus;
using Antmicro.Renode.Peripherals.Miscellaneous;
using Antmicro.Renode.Peripherals.Timers;
using Antmicro.Renode.Time;

namespace Antmicro.Renode.Peripherals.Wireless
{
    public class NRF52840_BluetoothRadio : IDoubleWordPeripheral, IKnownSize, IRadio, INRFEventProvider
    {
        public NRF52840_BluetoothRadio(IMachine machine)
        {
            this.machine = machine;
            IRQ = new GPIO();
            step = new LimitTimer(machine.ClockSource, 1000000, this, "radio", limit: 1,
                                  direction: Direction.Ascending, eventEnabled: true,
                                  workMode: WorkMode.OneShot);
            step.LimitReached += () =>
            {
                var next = due;
                due = null;
                next?.Invoke();
            };
            Reset();
        }

        public void Reset()
        {
            PowerCycle();
            while(arriving.TryDequeue(out _)) { }
        }

        // POWER off and on is a SoftDevice's habit at the start of every radio
        // event. It resets the radio's registers and leaves the other device's
        // frames where they are: they are on their way, not in the radio.
        private void PowerCycle()
        {
            Array.Clear(regs, 0, regs.Length);
            regs[Power / 4] = 1;
            state = State.Disabled;
            Cancel();
            IRQ.Unset();
        }

        public long Size => 0x1000;
        public GPIO IRQ { get; }
        public event Action<uint> EventTriggered;
        public event Action<IRadio, byte[]> FrameSent;

        public int Channel
        {
            get
            {
                var mhz = 2400 + (int)(regs[Frequency / 4] & 0x7F);
                if(mhz == 2402) { return 37; }
                if(mhz == 2426) { return 38; }
                if(mhz == 2480) { return 39; }
                var index = (mhz - 2404) / 2;
                return index > 10 ? index - 1 : index;
            }
            set { }
        }

        // Held until a receive START whose addresses include its own.
        public void ReceiveFrame(byte[] frame, IRadio sender)
        {
            arriving.Enqueue(frame);
        }

        public uint ReadDoubleWord(long offset)
        {
            if(offset == StateRegister)
            {
                return (uint)state;
            }
            return offset < Size ? regs[offset / 4] : 0;
        }

        public void WriteDoubleWord(long offset, uint value)
        {
            if(offset < 0x100)
            {
                if(value != 0)
                {
                    Task(offset);
                }
                return;
            }
            if(offset < 0x200)
            {
                regs[offset / 4] = value;
                UpdateInterrupt();
                return;
            }
            switch(offset)
            {
            case IntenSet:
                regs[Inten / 4] |= value;
                UpdateInterrupt();
                return;
            case IntenClr:
                regs[Inten / 4] &= ~value;
                UpdateInterrupt();
                return;
            case Power:
                regs[Power / 4] = value & 1;
                if((value & 1) == 0)
                {
                    PowerCycle();
                }
                return;
            }
            if(offset < Size)
            {
                regs[offset / 4] = value;
            }
        }

        private void Task(long offset)
        {
            switch(offset)
            {
            case TaskTxEn:
                Ramp(State.TxRampUp, State.TxIdle, EventTxReady, ShortTxReadyStart);
                break;
            case TaskRxEn:
                Ramp(State.RxRampUp, State.RxIdle, EventRxReady, ShortRxReadyStart);
                break;
            case TaskStart:
                Start();
                break;
            case TaskStop:
                Cancel();
                state = state == State.Tx ? State.TxIdle : state == State.Rx ? State.RxIdle : state;
                break;
            case TaskDisable:
                Disable();
                break;
            case TaskRssiStart:
                regs[RssiSample / 4] = RssiDbm;
                Raise(EventRssiEnd);
                break;
            }
        }

        private void Ramp(State during, State after, long readyEvent, int startShort)
        {
            state = during;
            var us = (regs[ModeCnf0 / 4] & 1) != 0 ? FastRampUs : DefaultRampUs;
            After(us, () =>
            {
                state = after;
                Raise(EventReady);
                Raise(readyEvent);
                if(Short(ShortReadyStart) || Short(startShort))
                {
                    Start();
                }
            });
        }

        private void Start()
        {
            if(state == State.TxIdle)
            {
                Transmit();
            }
            else if(state == State.RxIdle)
            {
                Listen();
            }
        }

        private void Transmit()
        {
            state = State.Tx;
            var packet = NRF52840_RadioPacket.Read(Bus, regs[PacketPtr / 4], regs[Pcnf0 / 4], regs[Pcnf1 / 4]);
            var air = Address(regs[TxAddress / 4] & 7);
            FrameSent?.Invoke(this, Concat(air, packet.OnAir));
            AfterAddress(air.Length, packet.OnAir.Length, State.TxIdle, null);
        }

        // Nothing is said about a window that closes on nothing: the firmware
        // set the timer that will disable it.
        private void Listen()
        {
            state = State.Rx;
            byte[] frame;
            var match = -1;
            while(arriving.TryPeek(out frame) && (match = Match(frame)) < 0 && Stale(frame))
            {
                arriving.TryDequeue(out _);
            }
            if(frame == null)
            {
                return;
            }
            this.Log(LogLevel.Noisy, "listening on channel {0}: a {1}-byte frame waiting, address match {2}", Channel, frame.Length, match);
            if(match < 0)
            {
                return;
            }
            arriving.TryDequeue(out _);
            var length = Math.Max(0, frame.Length - AddressLength());
            var onAir = new byte[length];
            Array.Copy(frame, AddressLength(), onAir, 0, length);
            AfterAddress(AddressLength(), length, State.RxIdle, () =>
            {
                regs[RxMatch / 4] = (uint)match;
                NRF52840_RadioPacket.Write(Bus, regs[PacketPtr / 4], regs[Pcnf0 / 4], regs[Pcnf1 / 4], onAir);
                DeviceMatch(onAir);
            });
        }

        // ADDRESS after the preamble and access address, then END after the
        // header, payload and CRC. What was heard is in RAM at ADDRESS, which
        // is where AES-CCM, started from ADDRESS through PPI, reads it.
        private void AfterAddress(int addressBytes, int bodyBytes, State idle, Action heard)
        {
            var bitUs = Mode() == ModeBle2Mbit ? 0.5 : 1.0;
            var preamble = Mode() == ModeBle2Mbit ? 2 : 1;
            var crc = (int)(regs[CrcCnf / 4] & 3);
            After(Us((preamble + addressBytes) * 8 * bitUs), () =>
            {
                this.Log(LogLevel.Noisy, "address in {0}", state);
                heard?.Invoke();
                Raise(EventAddress);
                if(Short(ShortAddressRssiStart))
                {
                    regs[RssiSample / 4] = RssiDbm;
                    Raise(EventRssiEnd);
                }
                if(Short(ShortAddressBcStart))
                {
                    Raise(EventBcMatch);
                }
                After(Us((bodyBytes + crc) * 8 * bitUs), () =>
                {
                    this.Log(LogLevel.Noisy, "end in {0}", state);
                    state = idle;
                    Raise(EventPayload);
                    if(idle == State.RxIdle)
                    {
                        regs[CrcStatus / 4] = 1;
                        Raise(EventCrcOk);
                    }
                    Raise(EventEnd);
                    Raise(EventPhyEnd);
                    if(Short(ShortEndDisable) || Short(ShortPhyEndDisable))
                    {
                        Disable();
                    }
                    else if(Short(ShortEndStart) || Short(ShortPhyEndStart))
                    {
                        Start();
                    }
                });
            });
        }

        private void Disable()
        {
            this.Log(LogLevel.Noisy, "disable in {0}", state);
            var fromTx = state >= State.TxRampUp;
            state = fromTx ? State.TxDisable : state == State.Disabled ? State.Disabled : State.RxDisable;
            After(fromTx ? TxDisableUs : RxDisableUs, () =>
            {
                state = State.Disabled;
                this.Log(LogLevel.Noisy, "disabled");
                Raise(EventDisabled);
                if(Short(ShortDisabledTxEn))
                {
                    Task(TaskTxEn);
                }
                else if(Short(ShortDisabledRxEn))
                {
                    Task(TaskRxEn);
                }
            });
        }

        // DACNF.ENA[n] compares DAB[n]/DAP[n] with the first 48 bits after
        // the header, and DACNF.TXADD[n] with the header's TxAdd bit.
        private void DeviceMatch(byte[] onAir)
        {
            var enable = regs[DaCnf / 4] & 0xFF;
            if(enable == 0 || onAir.Length < 8)
            {
                return;
            }
            var low = BitConverter.ToUInt32(onAir, 2);
            var high = (uint)(onAir[6] | (onAir[7] << 8));
            var txAdd = (uint)(onAir[0] >> 6) & 1;
            for(var n = 0; n < 8; n++)
            {
                if((enable & (1u << n)) != 0 && regs[Dab / 4 + n] == low && (regs[Dap / 4 + n] & 0xFFFF) == high
                   && ((regs[DaCnf / 4] >> (8 + n)) & 1) == txAdd)
                {
                    regs[Dai / 4] = (uint)n;
                    Raise(EventDevMatch);
                    return;
                }
            }
            Raise(EventDevMiss);
        }

        // Which enabled logical address the frame was sent to, or -1.
        // A frame is held for the window it was sent into, but one that went
        // to the other side of the advertising/connection divide was sent
        // into a window that is gone: a connection's packet still waiting
        // when the board is advertising again (it dropped the link, or reset
        // into its bootloader), or a CONNECT_IND resent for an advert the
        // board had already answered. On the air nobody heard it, so here it
        // goes, rather than standing in front of everything sent after it.
        private bool Stale(byte[] frame)
        {
            if(frame.Length < 4)
            {
                return true;
            }
            var advertising = BitConverter.ToUInt32(frame, 0) == AdvertisingAccess;
            var listening = false;
            for(uint n = 0; n < 8; n++)
            {
                if((regs[RxAddresses / 4] & (1u << (int)n)) != 0 && AddressLength() == 4
                   && BitConverter.ToUInt32(Address(n), 0) == AdvertisingAccess)
                {
                    listening = true;
                }
            }
            return advertising != listening;
        }

        private const uint AdvertisingAccess = 0x8E89BED6;

        private int Match(byte[] frame)
        {
            var length = AddressLength();
            if(frame.Length < length)
            {
                return -1;
            }
            for(uint n = 0; n < 8; n++)
            {
                if((regs[RxAddresses / 4] & (1u << (int)n)) == 0)
                {
                    continue;
                }
                var address = Address(n);
                var same = true;
                for(var i = 0; i < length && same; i++)
                {
                    same = frame[i] == address[i];
                }
                if(same)
                {
                    return (int)n;
                }
            }
            return -1;
        }

        // On air least significant byte first: the base address's top BALEN
        // bytes, then the prefix.
        private byte[] Address(uint logical)
        {
            var balen = (int)((regs[Pcnf1 / 4] >> 16) & 7);
            var baseAddress = logical == 0 ? regs[Base0 / 4] : regs[Base1 / 4];
            var prefixes = logical < 4 ? regs[Prefix0 / 4] : regs[Prefix1 / 4];
            var address = new byte[balen + 1];
            for(var i = 0; i < balen; i++)
            {
                address[i] = (byte)(baseAddress >> (8 * (4 - balen + i)));
            }
            address[balen] = (byte)(prefixes >> (int)(8 * (logical % 4)));
            return address;
        }

        private int AddressLength() => (int)((regs[Pcnf1 / 4] >> 16) & 7) + 1;
        private uint Mode() => regs[ModeRegister / 4] & 0xF;
        private bool Short(int bit) => (regs[Shorts / 4] & (1u << bit)) != 0;
        private IBusController Bus => machine.GetSystemBus(this);

        private void Raise(long offset)
        {
            regs[offset / 4] = 1;
            EventTriggered?.Invoke((uint)offset);
            UpdateInterrupt();
        }

        private void UpdateInterrupt()
        {
            var pending = false;
            for(var i = 0; i < 32 && !pending; i++)
            {
                pending = (regs[Inten / 4] & (1u << i)) != 0 && regs[0x100 / 4 + i] != 0;
            }
            IRQ.Set(pending);
        }

        // The radio does one thing at a time, so one timer: a new step
        // replaces whatever was due, which is what DISABLE and STOP mean.
        private void After(ulong us, Action action)
        {
            if(Bus.TryGetCurrentCPU(out var cpu))
            {
                cpu.SyncTime();
            }
            step.Enabled = false;
            step.Limit = Math.Max(1UL, us);
            step.Value = 0;
            due = action;
            step.Enabled = true;
        }

        private void Cancel()
        {
            step.Enabled = false;
            due = null;
        }

        private static ulong Us(double us) => (ulong)Math.Ceiling(us);

        private static byte[] Concat(byte[] a, byte[] b)
        {
            var all = new byte[a.Length + b.Length];
            Array.Copy(a, all, a.Length);
            Array.Copy(b, 0, all, a.Length, b.Length);
            return all;
        }

        private State state;
        private Action due;

        private readonly IMachine machine;
        private readonly LimitTimer step;
        private readonly uint[] regs = new uint[0x1000 / 4];
        private readonly ConcurrentQueue<byte[]> arriving = new ConcurrentQueue<byte[]>();

        // nRF52840 product specification, RADIO: the BLE_1M ramp-up is 40 us
        // with MODECNF0.RU set and 140 us without; disabling takes 6 us from
        // transmit and 0 from receive.
        private const ulong FastRampUs = 40;
        private const ulong DefaultRampUs = 140;
        private const ulong TxDisableUs = 6;
        private const ulong RxDisableUs = 1;
        private const uint RssiDbm = 60;
        private const uint ModeBle2Mbit = 4;

        private const long TaskTxEn = 0x000, TaskRxEn = 0x004, TaskStart = 0x008, TaskStop = 0x00C;
        private const long TaskDisable = 0x010, TaskRssiStart = 0x014;
        private const long EventReady = 0x100, EventAddress = 0x104, EventPayload = 0x108, EventEnd = 0x10C;
        private const long EventDisabled = 0x110, EventDevMatch = 0x114, EventDevMiss = 0x118;
        private const long EventRssiEnd = 0x11C, EventBcMatch = 0x128, EventCrcOk = 0x130;
        private const long EventTxReady = 0x154, EventRxReady = 0x158, EventPhyEnd = 0x16C;
        private const long Shorts = 0x200, Inten = 0x304, IntenSet = 0x304, IntenClr = 0x308;
        private const long CrcStatus = 0x400, RxMatch = 0x408, Dai = 0x410;
        private const long PacketPtr = 0x504, Frequency = 0x508, ModeRegister = 0x510;
        private const long Pcnf0 = 0x514, Pcnf1 = 0x518, Base0 = 0x51C, Base1 = 0x520;
        private const long Prefix0 = 0x524, Prefix1 = 0x528, TxAddress = 0x52C, RxAddresses = 0x530;
        private const long CrcCnf = 0x534, RssiSample = 0x548, StateRegister = 0x550;
        private const long Dab = 0x600, Dap = 0x620, DaCnf = 0x640, ModeCnf0 = 0x650, Power = 0xFFC;

        private const int ShortReadyStart = 0, ShortEndDisable = 1, ShortDisabledTxEn = 2;
        private const int ShortDisabledRxEn = 3, ShortAddressRssiStart = 4, ShortEndStart = 5;
        private const int ShortAddressBcStart = 6, ShortTxReadyStart = 19, ShortRxReadyStart = 20;
        private const int ShortPhyEndDisable = 21, ShortPhyEndStart = 22;

        private enum State
        {
            Disabled = 0,
            RxRampUp = 1,
            RxIdle = 2,
            Rx = 3,
            RxDisable = 4,
            TxRampUp = 9,
            TxIdle = 10,
            Tx = 11,
            TxDisable = 12,
        }
    }
}

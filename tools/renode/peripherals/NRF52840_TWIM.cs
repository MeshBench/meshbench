//
// TWIM — the nRF52840's I2C controller, the EasyDMA one.
//
// Renode has an NRF52840_I2C and it models the legacy TWI registers. The part
// the firmware drives is TWIM, which starts a transfer with TASKS_STARTTX and
// reports progress through EVENTS_TXSTARTED, EVENTS_ERROR and EVENTS_STOPPED.
// None of those arrive from the legacy model, so MeshCore's published nRF52
// build spins here for ever while probing for sensors, reading EVENTS_ERROR and
// EVENTS_TXSTARTED in turn.
//
// What this models is a bus with only what the board declares on it. An
// address nobody claims goes unanswered, so ERROR is raised with the
// address-NACK bit: firmware probing for a sensor gets the answer real hardware
// gives on a board without one - not there - and carries on, rather than
// waiting for a reply that cannot come. That stays the default.
//
// The block is also SPIM0 and SPIM1, the SPI master sharing each address, and
// the older TWI and SPI that move a byte at a time (NRF52840_SerialBytes): what
// ENABLE holds decides which one runs - 1 SPI, 5 TWI, 6 TWIM, 7 SPIM. Which of
// them drives a board's radio is the firmware's choice, so an SPI transfer goes
// to whichever device MeshBenchSpiWires has on the pin PSEL.SCK names. Heltec's
// T114 bootloader drives a display this way and polls EVENTS_END after each
// byte, so a TASKS_START completes at once even with nothing there.
//
// A device registered at an address (a display, `oled: ... @ twi0 0x3C`) is
// answered instead: the transfer's bytes move through EasyDMA between memory
// and the device, the AMOUNT registers say how many, and the shortcuts the
// driver set decide what follows. That is the slave registry #602 asked for.
//
using System.Collections.Generic;
using Antmicro.Renode.Core;
using Antmicro.Renode.Core.Structure;
using Antmicro.Renode.Core.Structure.Registers;
using Antmicro.Renode.Peripherals.Bus;
using Antmicro.Renode.Peripherals.SPI;

namespace Antmicro.Renode.Peripherals.I2C
{
    public class NRF52840_TWIM : BasicDoubleWordPeripheral, IKnownSize,
        IPeripheralContainer<II2CPeripheral, NumberRegistrationPoint<int>>
    {
        public NRF52840_TWIM(IMachine machine) : base(machine)
        {
            DefineRegisters();
            Reset();
        }

        public void Register(II2CPeripheral peripheral, NumberRegistrationPoint<int> registrationPoint)
        {
            slaves[registrationPoint.Address] = peripheral;
            machine.RegisterAsAChildOf(this, peripheral, registrationPoint);
        }

        public void Unregister(II2CPeripheral peripheral)
        {
            foreach(var at in new List<int>(slaves.Keys))
            {
                if(slaves[at] == peripheral)
                {
                    slaves.Remove(at);
                }
            }
            machine.UnregisterAsAChildOf(this, peripheral);
        }

        public IEnumerable<NumberRegistrationPoint<int>> GetRegistrationPoints(II2CPeripheral peripheral)
        {
            var points = new List<NumberRegistrationPoint<int>>();
            foreach(var kv in slaves)
            {
                if(kv.Value == peripheral)
                {
                    points.Add(new NumberRegistrationPoint<int>(kv.Key));
                }
            }
            return points;
        }

        public IEnumerable<IRegistered<II2CPeripheral, NumberRegistrationPoint<int>>> Children
        {
            get
            {
                var children = new List<IRegistered<II2CPeripheral, NumberRegistrationPoint<int>>>();
                foreach(var kv in slaves)
                {
                    children.Add(Registered.Create(kv.Value, new NumberRegistrationPoint<int>(kv.Key)));
                }
                return children;
            }
        }

        public long Size => 0x1000;
        public GPIO IRQ { get; } = new GPIO();

        // Wires is where the board's SPI devices hang, for a firmware that
        // drives one from this block. Left out, an SPI transfer reads as a line
        // nobody holds.
        public MeshBenchSpiWires Wires { get; set; }

        private void DefineRegisters()
        {
            Registers.StartRx.Define(this)
                .WithValueField(0, 32, FieldMode.Write,
                                writeCallback: (_, __) => Start(receiving: true),
                                name: "TASKS_STARTRX");
            Registers.StartTx.Define(this)
                .WithValueField(0, 32, FieldMode.Write,
                                writeCallback: (_, __) => Start(receiving: false),
                                name: "TASKS_STARTTX");
            Registers.Stop.Define(this)
                .WithValueField(0, 32, FieldMode.Write, writeCallback: (_, __) =>
                {
                    II2CPeripheral slave;
                    if(slaves.TryGetValue((int)address.Value, out slave))
                    {
                        bytes.Stop(slave);
                        slave.FinishTransmission();
                    }
                    stopped.Value = true;
                    UpdateInterrupt();
                }, name: "TASKS_STOP");
            Registers.Suspend.Define(this)
                .WithValueField(0, 32, FieldMode.Write, writeCallback: (_, __) =>
                {
                    suspended.Value = true;
                    UpdateInterrupt();
                }, name: "TASKS_SUSPEND");
            Registers.Resume.Define(this)
                .WithValueField(0, 32, FieldMode.Write,
                                writeCallback: (_, __) => ByteArrives(), name: "TASKS_RESUME");
            Registers.RxdReady.Define(this)
                .WithFlag(0, valueProviderCallback: _ => bytes.Ready, writeCallback: (_, v) => bytes.Ready = v, name: "TWI EVENTS_RXDREADY")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.TxdSent.Define(this)
                .WithFlag(0, valueProviderCallback: _ => bytes.Sent, writeCallback: (_, v) => bytes.Sent = v, name: "TWI EVENTS_TXDSENT")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.ByteBoundary.Define(this)
                .WithFlag(0, valueProviderCallback: _ => bytes.Boundary, writeCallback: (_, v) => bytes.Boundary = v, name: "TWI EVENTS_BB")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.Rxd.Define(this)
                .WithValueField(0, 8, FieldMode.Read, valueProviderCallback: _ => TakeByte(), name: "TWI RXD")
                .WithReservedBits(8, 24);
            Registers.Txd.Define(this)
                .WithValueField(0, 8, FieldMode.Write, writeCallback: (_, v) => ByteLeaves((byte)v), name: "TWI TXD")
                .WithReservedBits(8, 24);
            // PSEL.SCK in the SPI modes, and PSEL.SCL in the others.
            Registers.SelectSck.Define(this, 0xFFFFFFFF).WithValueField(0, 32, out selectSck, name: "PSEL.SCK");
            Registers.SpiStart.Define(this)
                .WithValueField(0, 32, FieldMode.Write,
                                writeCallback: (_, __) => SpiTransfer(), name: "SPIM TASKS_START");
            Registers.SpiEndRx.Define(this).WithFlag(0, out spiEndRx, name: "SPIM EVENTS_ENDRX")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.SpiEnd.Define(this).WithFlag(0, out spiEnd, name: "SPIM EVENTS_END")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.SpiEndTx.Define(this).WithFlag(0, out spiEndTx, name: "SPIM EVENTS_ENDTX")
                .WithWriteCallback((_, __) => UpdateInterrupt());

            Registers.Stopped.Define(this).WithFlag(0, out stopped, name: "EVENTS_STOPPED")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.Error.Define(this).WithFlag(0, out error, name: "EVENTS_ERROR")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.Suspended.Define(this).WithFlag(0, out suspended, name: "EVENTS_SUSPENDED")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.RxStarted.Define(this).WithFlag(0, out rxStarted, name: "EVENTS_RXSTARTED")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.TxStarted.Define(this).WithFlag(0, out txStarted, name: "EVENTS_TXSTARTED")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.LastRx.Define(this).WithFlag(0, out lastRx, name: "EVENTS_LASTRX")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.LastTx.Define(this).WithFlag(0, out lastTx, name: "EVENTS_LASTTX")
                .WithWriteCallback((_, __) => UpdateInterrupt());

            // ERRORSRC: bit 1 is address NACK, which is what an empty address gives.
            Registers.ErrorSource.Define(this)
                .WithValueField(0, 32, FieldMode.Read | FieldMode.WriteOneToClear,
                                valueProviderCallback: _ => errorSource,
                                writeCallback: (_, v) => errorSource &= ~(uint)v, name: "ERRORSRC");

            Registers.Shorts.Define(this)
                .WithValueField(0, 32, out shorts, name: "SHORTS");
            Registers.Address.Define(this)
                .WithValueField(0, 7, out address, name: "ADDRESS")
                .WithReservedBits(7, 25);
            Registers.RxdPtr.Define(this).WithValueField(0, 32, out rxdPtr, name: "RXD.PTR");
            Registers.RxdMaxCnt.Define(this).WithValueField(0, 16, out rxdMaxCnt, name: "RXD.MAXCNT")
                .WithReservedBits(16, 16);
            Registers.RxdAmount.Define(this).WithValueField(0, 16, FieldMode.Read,
                valueProviderCallback: _ => rxdAmount, name: "RXD.AMOUNT").WithReservedBits(16, 16);
            Registers.TxdPtr.Define(this).WithValueField(0, 32, out txdPtr, name: "TXD.PTR");
            Registers.TxdMaxCnt.Define(this).WithValueField(0, 16, out txdMaxCnt, name: "TXD.MAXCNT")
                .WithReservedBits(16, 16);
            Registers.TxdAmount.Define(this).WithValueField(0, 16, FieldMode.Read,
                valueProviderCallback: _ => txdAmount, name: "TXD.AMOUNT").WithReservedBits(16, 16);

            // The whole mask in one write; the next two set and clear bits of it.
            Registers.InterruptEnable.Define(this)
                .WithValueField(0, 32, writeCallback: (_, v) => interruptEnabled = (uint)v,
                                valueProviderCallback: _ => interruptEnabled, name: "INTEN")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.InterruptEnableSet.Define(this)
                .WithValueField(0, 32, FieldMode.Read | FieldMode.Set,
                                writeCallback: (_, v) => interruptEnabled |= (uint)v,
                                valueProviderCallback: _ => interruptEnabled, name: "INTENSET")
                .WithWriteCallback((_, __) => UpdateInterrupt());
            Registers.InterruptEnableClear.Define(this)
                .WithValueField(0, 32, FieldMode.Read | FieldMode.WriteOneToClear,
                                writeCallback: (_, v) => interruptEnabled &= ~(uint)v,
                                valueProviderCallback: _ => interruptEnabled, name: "INTENCLR")
                .WithWriteCallback((_, __) => UpdateInterrupt());

            Registers.OverRead.Define(this).WithValueField(0, 8, out overRead, name: "SPIM ORC")
                .WithReservedBits(8, 24);
            Registers.Enable.Define(this)
                .WithValueField(0, 32, writeCallback: (_, v) => enabled = (uint)v,
                                valueProviderCallback: _ => enabled, name: "ENABLE");
        }

        // An SPI transfer through EasyDMA: as many bytes as the longer buffer
        // holds, padded out where there is nothing left to send. With no device
        // on the pins MISO reads as nothing. STARTED shares its address with
        // TWIM's RXSTARTED.
        private void SpiTransfer()
        {
            rxStarted.Value = true;
            var device = SpiDevice();
            var send = (int)txdMaxCnt.Value;
            var want = (int)rxdMaxCnt.Value;
            if(device != null)
            {
                var sent = sysbus.ReadBytes(txdPtr.Value, send);
                var got = new byte[want];
                for(var i = 0; i < System.Math.Max(send, want); i++)
                {
                    var back = device.Transmit(i < send ? sent[i] : (byte)overRead.Value);
                    if(i < want)
                    {
                        got[i] = back;
                    }
                }
                device.FinishTransmission();
                sysbus.WriteBytes(got, rxdPtr.Value, want);
            }
            txdAmount = (uint)send;
            rxdAmount = (uint)want;
            spiEndRx.Value = spiEnd.Value = spiEndTx.Value = true;
            UpdateInterrupt();
        }

        private void Start(bool receiving)
        {
            if(enabled != ByteTwi)
            {
                Transfer(receiving);
                return;
            }
            II2CPeripheral slave;
            if(!slaves.TryGetValue((int)address.Value, out slave))
            {
                // The controller stays on the bus until it is told to stop.
                errorSource = AddressNack;
                error.Value = true;
                UpdateInterrupt();
                return;
            }
            bytes.Start(slave, receiving);
            if(receiving)
            {
                ByteArrives();
            }
        }

        // One byte from the device, on the start and on each resume after it.
        private void ByteArrives()
        {
            II2CPeripheral slave;
            if(slaves.TryGetValue((int)address.Value, out slave) && bytes.Fetch(slave))
            {
                AtBoundary(slave);
            }
        }

        private void ByteLeaves(byte value)
        {
            if(enabled == ByteSpi)
            {
                bytes.Exchange(SpiDevice(), value);
                UpdateInterrupt();
                return;
            }
            II2CPeripheral slave;
            if(slaves.TryGetValue((int)address.Value, out slave) && bytes.Send(slave, value))
            {
                AtBoundary(slave);
            }
        }

        // What the driver asked to follow a byte: it sets the stop before the
        // last one, and a pause before any other.
        private void AtBoundary(II2CPeripheral slave)
        {
            if((shorts.Value & ShortBoundaryStop) != 0)
            {
                bytes.Stop(slave);
                Stop(slave);
            }
            else if((shorts.Value & ShortBoundarySuspend) != 0)
            {
                suspended.Value = true;
            }
            UpdateInterrupt();
        }

        private byte TakeByte()
        {
            var value = bytes.Read();
            UpdateInterrupt();
            return value;
        }

        // The device whose clock is on the pin the firmware chose.
        private ISPIPeripheral SpiDevice()
        {
            var psel = (uint)selectSck.Value;
            return Wires == null || (psel & PselDisconnected) != 0 ? null : Wires.On((int)(psel & 0x3F));
        }

        // Start, then either find nobody - the NACK an empty address gives -
        // or move the bytes to or from the device that is there. Both events
        // in that order, because firmware polls STARTED to know the controller
        // took the job and ERROR or STOPPED to know how it ended.
        private void Transfer(bool receiving)
        {
            if(receiving)
            {
                rxStarted.Value = true;
            }
            else
            {
                txStarted.Value = true;
            }
            II2CPeripheral slave;
            if(!slaves.TryGetValue((int)address.Value, out slave))
            {
                if(receiving)
                {
                    lastRx.Value = true;
                }
                else
                {
                    lastTx.Value = true;
                }
                errorSource = AddressNack;
                error.Value = true;
                stopped.Value = true;
                UpdateInterrupt();
                return;
            }
            if(receiving)
            {
                var want = (int)rxdMaxCnt.Value;
                var got = slave.Read(want) ?? new byte[0];
                var n = System.Math.Min(want, got.Length);
                sysbus.WriteBytes(got, rxdPtr.Value, n);
                rxdAmount = (uint)n;
                lastRx.Value = true;
                if((shorts.Value & ShortLastRxStop) != 0)
                {
                    Stop(slave);
                }
                else if((shorts.Value & ShortLastRxStartTx) != 0)
                {
                    Transfer(receiving: false);
                    return;
                }
            }
            else
            {
                var n = (int)txdMaxCnt.Value;
                var bytes = sysbus.ReadBytes(txdPtr.Value, n);
                slave.Write(bytes);
                txdAmount = (uint)n;
                lastTx.Value = true;
                if((shorts.Value & ShortLastTxStop) != 0)
                {
                    Stop(slave);
                }
                else if((shorts.Value & ShortLastTxStartRx) != 0)
                {
                    Transfer(receiving: true);
                    return;
                }
                else if((shorts.Value & ShortLastTxSuspend) != 0)
                {
                    suspended.Value = true;
                }
            }
            UpdateInterrupt();
        }

        private void Stop(II2CPeripheral slave)
        {
            slave.FinishTransmission();
            stopped.Value = true;
        }

        // A reset the firmware asks for resets every peripheral, and the
        // registers are only half of this one: the plain fields and the IRQ
        // line are not in the collection. Left set, they carried an enabled
        // interrupt through the reboot, which fired into a handler the driver
        // had not installed yet and hard-faulted the board before it booted.
        public override void Reset()
        {
            base.Reset();
            rxdAmount = txdAmount = errorSource = interruptEnabled = 0;
            enabled = 0;
            bytes.Reset();
            IRQ.Unset();
        }

        private void UpdateInterrupt()
        {
            var pending =
                (stopped.Value ? 1u << 1 : 0) |
                (bytes.Ready ? 1u << 2 : 0) |
                (spiEndRx.Value ? 1u << 4 : 0) |
                (spiEnd.Value ? 1u << 6 : 0) |
                (bytes.Sent ? 1u << 7 : 0) |
                (spiEndTx.Value ? 1u << 8 : 0) |
                (error.Value ? 1u << 9 : 0) |
                (bytes.Boundary ? 1u << 14 : 0) |
                (suspended.Value ? 1u << 18 : 0) |
                (rxStarted.Value ? 1u << 19 : 0) |
                (txStarted.Value ? 1u << 20 : 0) |
                (lastRx.Value ? 1u << 23 : 0) |
                (lastTx.Value ? 1u << 24 : 0);
            IRQ.Set((pending & interruptEnabled) != 0);
        }

        private const uint AddressNack = 1u << 1;
        private const uint ByteSpi = 1, ByteTwi = 5;
        private const uint PselDisconnected = 1u << 31;
        private const ulong ShortBoundarySuspend = 1u << 0;
        private const ulong ShortBoundaryStop = 1u << 1;
        private const ulong ShortLastTxStartRx = 1u << 7;
        private const ulong ShortLastTxSuspend = 1u << 8;
        private const ulong ShortLastTxStop = 1u << 9;
        private const ulong ShortLastRxStartTx = 1u << 10;
        private const ulong ShortLastRxStop = 1u << 12;

        private readonly Dictionary<int, II2CPeripheral> slaves = new Dictionary<int, II2CPeripheral>();
        private IValueRegisterField shorts, address, rxdPtr, rxdMaxCnt, txdPtr, txdMaxCnt, selectSck, overRead;
        private uint rxdAmount, txdAmount, errorSource;

        private IFlagRegisterField stopped, error, suspended, rxStarted, txStarted, lastRx, lastTx;
        private IFlagRegisterField spiEndRx, spiEnd, spiEndTx;
        private readonly NRF52840_SerialBytes bytes = new NRF52840_SerialBytes();
        private uint interruptEnabled, enabled;

        private enum Registers : long
        {
            StartRx = 0x000,
            StartTx = 0x008,
            SpiStart = 0x010,
            Stop = 0x014,
            Suspend = 0x01C,
            Resume = 0x020,
            Stopped = 0x104,
            RxdReady = 0x108,
            SpiEndRx = 0x110,
            SpiEnd = 0x118,
            TxdSent = 0x11C,
            SpiEndTx = 0x120,
            Error = 0x124,
            ByteBoundary = 0x138,
            Suspended = 0x148,
            RxStarted = 0x14C,
            TxStarted = 0x150,
            LastRx = 0x15C,
            LastTx = 0x160,
            Shorts = 0x200,
            InterruptEnable = 0x300,
            InterruptEnableSet = 0x304,
            InterruptEnableClear = 0x308,
            ErrorSource = 0x4C4,
            Enable = 0x500,
            SelectSck = 0x508,
            Rxd = 0x518,
            Txd = 0x51C,
            RxdPtr = 0x534,
            RxdMaxCnt = 0x538,
            RxdAmount = 0x53C,
            TxdPtr = 0x544,
            TxdMaxCnt = 0x548,
            TxdAmount = 0x54C,
            Address = 0x588,
            OverRead = 0x5C0,
        }
    }
}

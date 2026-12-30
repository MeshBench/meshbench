//
// The line from an emulated node's radio to the RF engine.
//
// Separate from the peripheral because it is a different job. The peripheral is
// pins and SPI, which is what the firmware can see; this is the simulated air,
// which it cannot: what else is transmitting, when a waveform this node started
// has finished occupying the channel, and what arrived. Only the engine knows
// any of that, because the channel is shared with every other node in the
// scenario.
//
// The chip is not here. It belongs to the peripheral, and this reaches it under
// the lock the peripheral owns, because SPI arrives on the CPU thread and this
// runs on its own. The library says plainly that it is not thread safe and that
// the host serialises; that lock is the host doing so.
//
// Wire format, both directions: [kind:1][length:2 big-endian][payload]. Shared
// with the native firmware bridge and with the simulator's Go half, and frozen
// by both.
//
using System;
using System.Collections.Generic;
using System.IO;
using System.Net.Sockets;
using System.Threading;

namespace Antmicro.Renode.Peripherals.Radio
{
    public class VirtualSX1262Engine : IDisposable
    {
        // settle is called after anything that could have moved the DIO1 line,
        // outside the chip lock. It is a callback rather than a direct GPIO
        // write because setting a Renode GPIO can enter the CPU, and doing that
        // under the lock while the CPU thread waits on the same lock in
        // Transmit is a deadlock.
        // cpuMs is the machine's own virtual time, in milliseconds. It is what
        // the firmware's millis() counts, and it only agrees with the chip's
        // time, which is the engine's, when the board runs in lockstep. cpuWork
        // is the CPU's instructions, its MIPS, and the RAM written and its size.
        public VirtualSX1262Engine(VirtualSX1262Lib lib, IntPtr chip, object chipLock,
                                   Action settle, Func<bool> femLevel,
                                   Func<ulong> cpuMs, Func<ulong[]> cpuWork, Action<string> log)
        {
            this.lib = lib;
            this.cpuWork = cpuWork;
            this.cpuMs = cpuMs;
            this.chip = chip;
            this.chipLock = chipLock;
            this.settle = settle;
            this.femLevel = femLevel;
            this.log = log;
            // One clock for the firmware and the engine, so a receiver that was
            // not listening for the whole of a frame has missed it.
            if(Lockstep && lib.SetStrictReceive != null)
            {
                lib.SetStrictReceive(chip, 1);
            }
        }

        // Returns false when there is no engine to join, which is a node that
        // will boot and then wait for ever on a transmission that cannot
        // complete. The caller says so; this only reports.
        public bool Connect(string host, int port)
        {
            try
            {
                client = new TcpClient(host, port) { NoDelay = true };
                stream = client.GetStream();
            }
            catch(Exception e)
            {
                log(string.Format("no engine at {0}:{1} - {2}", host, port, e.Message));
                return false;
            }
            // The stream is handed to the thread rather than read from the
            // field on every pass: this thread must serve the connection it was
            // started for and no other, whatever else happens to the field.
            thread = new Thread(Serve)
            {
                IsBackground = true,
                Name = "virtual-sx1262 engine"
            };
            thread.Start(stream);
            return true;
        }

        private void Serve(object opaque)
        {
            var wire = (NetworkStream)opaque;
            var header = new byte[3];

            while(true)
            {
                try
                {
                    if(!ReadAll(wire, header, 3))
                    {
                        break;
                    }
                    var length = (header[1] << 8) | header[2];
                    var payload = new byte[length];
                    if(length > 0 && !ReadAll(wire, payload, length))
                    {
                        break;
                    }
                    Handle(header[0], payload);
                }
                catch(Exception e)
                {
                    log("the engine went away - " + e.Message);
                    break;
                }
            }
            stream = null;
            Release();
        }

        private void Handle(byte kind, byte[] payload)
        {
            switch(kind)
            {
            case Frame:
                // A packet the channel delivered. Only frames that passed CRC
                // arrive here, exactly as on hardware: everything else was
                // recorded and withheld.
                if(payload.Length > 0)
                {
                    lock(chipLock)
                    {
                        lib.DeliverFrame(chip, payload, (UIntPtr)payload.Length);
                    }
                }
                break;

            case FrameFailed:
                // One the receiver locked onto and lost: why, then its bytes.
                if(payload.Length > 1 && lib.DeliverFrameFailed != null)
                {
                    var lost = Tail(payload, 1);
                    lock(chipLock)
                    {
                        lib.DeliverFrameFailed(chip, lost, (UIntPtr)lost.Length, payload[0]);
                    }
                }
                break;

            case FrameStarted:
                // The millisecond a frame's carrier begins, then the frame.
                if(payload.Length > 4 && TakesStarts)
                {
                    lock(chipLock)
                    {
                        starts.Enqueue(new KeyValuePair<uint, byte[]>(Get32(payload), Tail(payload, 4)));
                    }
                }
                break;

            case TxDone:
                lock(chipLock)
                {
                    lib.TransmitFinished(chip);
                }
                break;

            case Signal:
                // What the next frame measured on arrival, for the packet
                // status the firmware reads back: [rssi][snr], int16
                // big-endian quarter-dBs.
                if(payload.Length >= 4)
                {
                    var rssi = (short)((payload[0] << 8) | payload[1]) / 4.0f;
                    var snr = (short)((payload[2] << 8) | payload[3]) / 4.0f;
                    lock(chipLock)
                    {
                        lib.SetLastSignal(chip, rssi, snr);
                    }
                }
                break;

            case ChannelBusy:
                if(payload.Length >= 1)
                {
                    lock(chipLock)
                    {
                        if(payload.Length >= 3 && lib.SetChannelLevel != null)
                        {
                            lib.SetChannelLevel(chip, (short)(payload[1] << 8 | payload[2]) / 4f);
                        }
                        lib.SetChannelBusy(chip, payload[0] != 0 ? 1 : 0);
                    }
                }
                break;

            case Tick:
                if(payload.Length == 4)
                {
                    Advance(Get32(payload));
                }
                break;

            default:
                // Skipped, not fatal. Console traffic reaches an emulated node
                // over the emulator's own serial port, so the engine's console
                // messages arrive here and are meant to be ignored. Treating an
                // unknown kind as fatal once killed the radio the moment
                // anybody typed at the fleet, and the node then reported "radio
                // init failed: -2", which points at wiring.
                break;
            }
            settle();
        }

        private void Advance(uint toMs)
        {
            if(Lockstep)
            {
                AdvanceInLockstep(toMs);
            }
            else
            {
                lock(chipLock)
                {
                    // A millisecond at a time, as a native node is stepped.
                    // Stepping rather than jumping is what keeps the chip's own
                    // timeouts behaving: a preamble flag that should clear after
                    // 66 ms does not, if time arrives in 500 ms lumps.
                    while(simMs < toMs)
                    {
                        simMs++;
                        lib.Tick(chip, simMs);
                        DrainTx();
                    }
                    lib.Tick(chip, simMs);
                    DrainTx();
                    SendStats();
                }
                settle();
            }

            var ack = new byte[4];
            Put32(ack, 0, toMs);
            Send(Ack, ack, ack.Length);
        }

        // Lockstep. The machine runs, but a clock entry in its own
        // virtual time calls OnVirtualMillisecond once a millisecond, on the
        // CPU's thread, and that is where the chip is ticked and where the CPU
        // waits until the engine has asked for the next millisecond. So the
        // CPU and the chip never run ahead of the engine, and since Renode's
        // virtual time comes from the instructions executed rather than the
        // host clock, the same tick runs the same firmware on an idle machine
        // and a loaded one. Advance only grants time and waits for the CPU to
        // reach it.
        private void AdvanceInLockstep(uint toMs)
        {
            lock(gate)
            {
                granted = Math.Max(granted, toMs);
                Monitor.PulseAll(gate);
                while(simMs < toMs && !released)
                {
                    Monitor.Wait(gate, 1000);
                }
            }
            lock(chipLock)
            {
                SendStats();
            }
        }

        // OnVirtualMillisecond is the clock entry's handler; see
        // AdvanceInLockstep.
        public void OnVirtualMillisecond()
        {
            lock(chipLock)
            {
                simMs++;
                lib.Tick(chip, simMs);
                while(starts.Count > 0 && starts.Peek().Key <= simMs)
                {
                    var frame = starts.Dequeue().Value;
                    lib.FrameStarted(chip, frame, (UIntPtr)frame.Length);
                }
                DrainTx();
            }
            settle();
            lock(gate)
            {
                Monitor.PulseAll(gate);
                // A timeout and a re-check rather than a bare wait, so a
                // machine being shut down is not held for ever by an engine
                // that has gone.
                while(simMs >= granted && !released)
                {
                    Monitor.Wait(gate, 1000);
                }
            }
        }

        // Release lets the machine run free: the engine has gone, or the
        // machine is shutting down.
        private void Release()
        {
            lock(gate)
            {
                released = true;
                Monitor.PulseAll(gate);
            }
        }

        // Anything the firmware handed its radio goes out to the engine now.
        //
        // A transmission reaches the channel immediately and is not immediately
        // complete: the chip stays in transmit until the engine sends TxDone,
        // exactly as a native node does, because that is what stops a node
        // talking over itself.
        //
        // Called with chipLock held.
        private void DrainTx()
        {
            var n = (int)lib.TakeTx(chip, txBuffer, (UIntPtr)txBuffer.Length);
            if(n <= 0)
            {
                return;
            }
            if(n > txBuffer.Length)
            {
                // Truncated, and said out loud. A frame this long is not
                // something MeshCore sends, so it means the chip and this
                // disagree about the buffer rather than that a node had a lot
                // to say.
                log(string.Format("the chip offered a {0} byte frame", n));
                n = txBuffer.Length;
            }
            Send(Frame, txBuffer, n);
        }

        // What this radio has been configured to be, and what it has counted.
        //
        // The native bridge and QEMU's device write the same payload in the
        // same order: an emulated node and a native one reporting different
        // shapes would make every comparison between them a comparison of our
        // own code. Called with chipLock held.
        private void SendStats()
        {
            VsxState state;
            VsxCounters counters;
            var sb = new byte[StatsLength + VirtualSX1262Lib.PowerTailLength + 8 + NetworkTailLength];

            lib.GetState(chip, out state);
            lib.GetCounters(chip, out counters);

            Put32(sb, 0, counters.IrqReads);
            Put32(sb, 4, counters.BusyReads);
            Put32(sb, 8, counters.BusyMs);
            Put32(sb, 12, counters.SpuriousRaises);

            sb[16] = state.RxGainReg;
            sb[17] = (byte)state.TxPowerDbm;
            // The line as it stands now, which the peripheral knows because the
            // board drives it there: the module sits beside the chip, not
            // inside it, so the chip has no view of it and reports none.
            sb[18] = (byte)(femLevel() ? 1 : 0);
            sb[19] = state.Mode;
            sb[20] = state.SpreadingFactor;
            sb[21] = state.CodingRate;
            Put32(sb, 22, state.FreqHz);
            Put32(sb, 26, state.BandwidthHz);
            Put16(sb, 30, state.PreambleSyms);
            Put16(sb, 32, state.IrqMask);
            Put16(sb, 34, state.IrqFlags);
            // Three states, because "has not transmitted" is not "transmitted
            // with the module out".
            sb[36] = state.FemAtTx;
            // The DIO1 routing mask, which is not the enable mask above.
            // Reported separately because confusing the two is a fault that has
            // already happened: HeaderValid raised DIO1 part-way through a
            // carrier, the pin was still high when RxDone arrived, and a driver
            // that attaches on the rising edge never learned the packet existed.
            Put16(sb, 37, state.Dio1Mask);
            // The console's line rate. Zero, which the engine reads as "not
            // on a UART": the chip cannot see the console, and the board's
            // UART is not this peripheral's to ask.
            Put32(sb, 39, 0);
            // What IrqMask kept out, only from a chip new enough to count it.
            // An older one leaves the field zero, and zero there would read as
            // "nothing suppressed" rather than "not counted", so the record
            // stops short of it instead.
            var length = StatsLength;
            if(lib.Minor >= VirtualSX1262Lib.AbiIrqSuppressed)
            {
                Put32(sb, 43, counters.IrqSuppressed);
                // What this host takes: the signal before each frame, the
                // frames that failed, and in lockstep each frame's start. Then
                // the two clocks. Running free, the chip is ticked on the engine's
                // time and the CPU on the machine's, which a busy host holds
                // back: the firmware's timers then stretch against the channel
                // by however far the second falls behind the first.
                sb[47] = (byte)(CapSignal | (lib.DeliverFrameFailed != null ? CapFailed : 0) |
                                (TakesStarts ? CapFrameStarted : 0));
                Put32(sb, 48, (uint)Math.Min(cpuMs(), uint.MaxValue));
                Put32(sb, 52, simMs);
                sb[56] = (byte)(Lockstep ? 1 : 0);
                var work = cpuWork();
                length = lib.AppendPower(chip, sb, StatsLength, work[0], (uint)work[1],
                                         state.RegulatorMode);
                Put32(sb, length, (uint)work[2]); // data RAM written, then its size
                Put32(sb, length + 4, (uint)work[3]);
                length += 8;
                if(lib.Minor >= VirtualSX1262Lib.AbiInvertIq)
                {
                    sb[47] |= CapNetwork;
                    Put16(sb, length, state.SyncWord);
                    sb[length + 2] = (byte)((state.InvertIq != 0 ? 0x01 : 0) | FramingReported |
                                            (state.HeaderImplicit != 0 ? 0x04 : 0) |
                                            (state.CrcOn == 0 ? 0x08 : 0) |
                                            (state.LowDataRateOptimize != 0 ? 0x10 : 0));
                    length += NetworkTailLength;
                }
            }
            else
            {
                // Before the count, so a zero is not read as "none". A chip
                // this old still has its signal set, but the record cannot
                // say so without claiming the count; it goes without.
                length = IrqSuppressedAt;
            }

            Send(RadioStats, sb, length);
        }

        private static bool ReadAll(NetworkStream wire, byte[] buffer, int count)
        {
            var at = 0;
            while(at < count)
            {
                var got = wire.Read(buffer, at, count - at);
                if(got <= 0)
                {
                    return false;
                }
                at += got;
            }
            return true;
        }

        private void Send(byte kind, byte[] payload, int length)
        {
            var wire = stream;
            if(wire == null)
            {
                return;
            }
            try
            {
                lock(writeLock)
                {
                    wire.WriteByte(kind);
                    wire.WriteByte((byte)(length >> 8));
                    wire.WriteByte((byte)length);
                    if(length > 0)
                    {
                        wire.Write(payload, 0, length);
                    }
                }
            }
            catch(IOException e)
            {
                log("the engine stopped listening - " + e.Message);
                stream = null;
            }
        }

        private static uint Get32(byte[] b)
        {
            return ((uint)b[0] << 24) | ((uint)b[1] << 16) | ((uint)b[2] << 8) | b[3];
        }

        private static byte[] Tail(byte[] b, int from)
        {
            var rest = new byte[b.Length - from];
            Array.Copy(b, from, rest, 0, rest.Length);
            return rest;
        }

        private static void Put32(byte[] b, int at, uint v)
        {
            b[at] = (byte)(v >> 24);
            b[at + 1] = (byte)(v >> 16);
            b[at + 2] = (byte)(v >> 8);
            b[at + 3] = (byte)v;
        }

        private static void Put16(byte[] b, int at, ushort v)
        {
            b[at] = (byte)(v >> 8);
            b[at + 1] = (byte)v;
        }

        public void Dispose()
        {
            Release();
            var wire = stream;
            stream = null;
            if(wire != null)
            {
                wire.Close();
            }
            client = null;
        }

        // Lockstep runs the machine from the tick instead of letting it run
        // free; see Advance. Set from MESHBENCH_RENODE_LOCKSTEP, which also
        // decides the script: a seeded machine, its idle time skipped.
        public static readonly bool Lockstep =
            Environment.GetEnvironmentVariable("MESHBENCH_RENODE_LOCKSTEP") == "1";

        // Running free, the firmware is not where the engine is when a frame
        // begins, so only lockstep takes starts.
        private bool TakesStarts
        {
            get { return Lockstep && lib.FrameStarted != null; }
        }

        // Frames whose carrier begins at a millisecond not reached yet.
        private readonly Queue<KeyValuePair<uint, byte[]>> starts =
            new Queue<KeyValuePair<uint, byte[]>>();

        private const byte Frame = 0x01;
        private const byte Tick = 0x02;
        private const byte Ack = 0x03;
        private const byte TxDone = 0x04;
        private const byte ChannelBusy = 0x08;
        private const byte RadioStats = 0x09;
        private const byte FrameFailed = 0x0A;
        private const byte FrameStarted = 0x0B;
        private const byte Signal = 0x0C;
        // Byte 47 of the stats record: this host takes Signal.
        private const byte CapSignal = 0x10;
        // FrameFailed, with every reason numbered to ABI 1.8, and FrameStarted.
        private const byte CapFailed = 0x07;
        private const byte CapFrameStarted = 0x08;
        // And this record ends with the network tail: the sync word, then a
        // byte of flags. From the lowest: inverted IQ, the rest are filled in,
        // no header, no CRC, low data rate optimisation.
        private const byte FramingReported = 0x02;
        private const byte CapNetwork = 0x20;
        private const int NetworkTailLength = 3;

        // The stats record, whose layout the engine reads on length: up to
        // irq_suppressed, which ends at byte 47; then the capabilities byte;
        // then the CPU's and the chip's milliseconds and whether the two are
        // held together.
        private const int StatsLength = 57;
        // Where the record stops for a chip too old to count suppressed
        // events: before the count, so a zero is not read as "none".
        private const int IrqSuppressedAt = 43;

        // gate guards granted, how far the engine has asked the machine to
        // run in lockstep, and released, set once nothing will ask again.
        private readonly object gate = new object();
        private uint granted;
        private bool released;

        private readonly VirtualSX1262Lib lib;
        private readonly IntPtr chip;
        private readonly object chipLock;
        private readonly Action settle;
        private readonly Func<bool> femLevel;
        private readonly Func<ulong> cpuMs;
        private readonly Func<ulong[]> cpuWork;
        private readonly Action<string> log;
        private readonly byte[] txBuffer = new byte[512];
        private readonly object writeLock = new object();

        // Held only so it is not collected: a TcpClient with no reference left
        // is finalised, and finalising it closes the socket the reader thread
        // is still serving.
        private TcpClient client;
        private NetworkStream stream;
        private Thread thread;
        private volatile uint simMs;
    }
}

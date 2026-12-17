//
// The air around the nRF52840's 2.4 GHz radio, as far as MeshBench is
// concerned: what the board transmits goes to the workbench, and what the
// workbench sends goes to the board's radio.
//
// It is a bridge and not a medium. The workbench plays the other device - the
// phone, the DFU tool - and runs that device's link layer itself, so this end
// only carries frames. Timing is the radio's: NRF52840_BluetoothRadio holds a
// frame until a receive window for its access address opens, and delivers it
// on the datasheet's timeline. A Bluetooth central never needs an answer
// sooner than that: CONNECT_IND may answer any advert, and a central sends one
// packet per connection event and waits for the peripheral's reply.
//
// Frames are the radio's own layout: the access address, then the header and
// the payload. Every message on the socket is a tag, a little-endian 16-bit
// length and that many bytes:
//
//     T  board -> workbench   u16 Bluetooth channel, u64 virtual
//                             microseconds, frame
//     R  workbench -> board   frame
//
using System;
using System.Net.Sockets;
using System.Threading;

using Antmicro.Renode.Core;
using Antmicro.Renode.Logging;
using Antmicro.Renode.Peripherals.Bus;

namespace Antmicro.Renode.Peripherals.Wireless
{
    public class MeshBenchBleAir : IDoubleWordPeripheral, IKnownSize, IDisposable
    {
        public MeshBenchBleAir(IMachine machine, int port, IRadio radio)
        {
            this.machine = machine;
            this.port = port;
            this.radio = radio;
            radio.FrameSent += OnFrameSent;
            running = true;
            thread = new Thread(Serve) { IsBackground = true, Name = "meshbench-bleair" };
            thread.Start();
        }

        public long Size => 0x100;

        public uint ReadDoubleWord(long offset) => 0;

        public void WriteDoubleWord(long offset, uint value)
        {
        }

        public void Reset()
        {
        }

        public void Dispose()
        {
            running = false;
            radio.FrameSent -= OnFrameSent;
            var c = client;
            client = null;
            if(c != null)
            {
                try { c.Close(); } catch(Exception) { }
            }
        }

        private void OnFrameSent(IRadio sender, byte[] frame)
        {
            var c = client;
            if(c == null)
            {
                return;
            }
            var body = new byte[10 + frame.Length];
            var channel = (ushort)radio.Channel;
            body[0] = (byte)channel;
            body[1] = (byte)(channel >> 8);
            var us = (ulong)machine.LocalTimeSource.ElapsedVirtualTime.TotalMicroseconds;
            for(var i = 0; i < 8; i++)
            {
                body[2 + i] = (byte)(us >> (8 * i));
            }
            Array.Copy(frame, 0, body, 10, frame.Length);
            var message = new byte[3 + body.Length];
            message[0] = (byte)'T';
            message[1] = (byte)body.Length;
            message[2] = (byte)(body.Length >> 8);
            Array.Copy(body, 0, message, 3, body.Length);
            lock(sendLock)
            {
                try
                {
                    c.GetStream().Write(message, 0, message.Length);
                }
                catch(Exception)
                {
                }
            }
        }

        // One connection, retried until the machine goes away, as the inputs
        // model does: the workbench is normally listening before Renode starts.
        private void Serve()
        {
            while(running)
            {
                try
                {
                    client = new TcpClient("127.0.0.1", port) { NoDelay = true };
                }
                catch(Exception e)
                {
                    this.Log(LogLevel.Debug, "bleair: not connected yet: {0}", e.Message);
                    Thread.Sleep(RetryMs);
                    continue;
                }
                this.Log(LogLevel.Info, "bleair: connected on port {0}", port);
                Read(client.GetStream());
                client = null;
                if(running)
                {
                    this.Log(LogLevel.Warning, "bleair: the workbench closed the air");
                }
                return;
            }
        }

        private void Read(NetworkStream wire)
        {
            var head = new byte[3];
            while(running)
            {
                if(!ReadFull(wire, head))
                {
                    return;
                }
                var body = new byte[head[1] | (head[2] << 8)];
                if(!ReadFull(wire, body))
                {
                    return;
                }
                if(head[0] == (byte)'R')
                {
                    radio.ReceiveFrame(body, null);
                }
            }
        }

        private static bool ReadFull(NetworkStream wire, byte[] buffer)
        {
            var at = 0;
            while(at < buffer.Length)
            {
                int got;
                try
                {
                    got = wire.Read(buffer, at, buffer.Length - at);
                }
                catch(Exception)
                {
                    return false;
                }
                if(got <= 0)
                {
                    return false;
                }
                at += got;
            }
            return true;
        }

        private volatile TcpClient client;
        private volatile bool running;

        private readonly IMachine machine;
        private readonly int port;
        private readonly IRadio radio;
        private readonly Thread thread;
        private readonly object sendLock = new object();

        private const int RetryMs = 200;
    }
}

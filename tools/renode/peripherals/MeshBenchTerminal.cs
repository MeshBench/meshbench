//
// The board's console as a socket on this computer, and on nothing else.
//
// Renode's own server socket terminal listens on every address the computer
// has. That puts a board's command line on the network for anybody to type at,
// and on Windows it makes the firewall ask about Renode every time a board
// starts. The workbench is always on the same machine, so this one listens on
// the loopback address alone.
//
// What the board prints before the workbench has connected is kept and sent
// first, up to a limit: the lines from its first instruction are the ones that
// say why it did not start.
//
using System;
using System.Collections.Generic;
using System.Net;
using System.Net.Sockets;
using System.Threading;

using Antmicro.Renode.Backends.Terminals;
using Antmicro.Renode.Core;

namespace Antmicro.Renode.Backends.Terminals
{
    public static class MeshBenchTerminalExtensions
    {
        public static void CreateMeshBenchTerminal(this Emulation emulation, int port, string name)
        {
            emulation.ExternalsManager.AddExternal(new MeshBenchTerminal(port), name);
        }
    }

    public class MeshBenchTerminal : BackendTerminal, IDisposable
    {
        public MeshBenchTerminal(int port)
        {
            listener = new TcpListener(IPAddress.Loopback, port);
            listener.Start(1);
            running = true;
            new Thread(Serve) { IsBackground = true, Name = "meshbench-terminal" }.Start();
            new Thread(Send) { IsBackground = true, Name = "meshbench-terminal-out" }.Start();
        }

        // Called on the machine's own thread, so it never waits for the socket.
        public override void WriteChar(byte value)
        {
            lock(waiting)
            {
                if(waiting.Count >= MostWaiting)
                {
                    waiting.Dequeue();
                }
                waiting.Enqueue(value);
                Monitor.Pulse(waiting);
            }
        }

        public void Dispose()
        {
            lock(waiting)
            {
                running = false;
                client?.Close();
                Monitor.PulseAll(waiting);
            }
            listener.Stop();
        }

        private void Serve()
        {
            var bytes = new byte[256];
            while(running)
            {
                try
                {
                    var c = listener.AcceptTcpClient();
                    c.NoDelay = true;
                    lock(waiting)
                    {
                        client = c;
                        Monitor.PulseAll(waiting);
                    }
                    int n;
                    while((n = c.GetStream().Read(bytes, 0, bytes.Length)) > 0)
                    {
                        for(var i = 0; i < n; i++)
                        {
                            CallCharReceived(bytes[i]);
                        }
                    }
                }
                catch(Exception e) when(e is SocketException || e is System.IO.IOException || e is ObjectDisposedException || e is InvalidOperationException)
                {
                    // The workbench went away, or this terminal did: the loop's
                    // own condition says which.
                }
                lock(waiting)
                {
                    client?.Close();
                    client = null;
                }
            }
        }

        private void Send()
        {
            while(true)
            {
                TcpClient to;
                byte[] bytes;
                lock(waiting)
                {
                    while(running && (client == null || waiting.Count == 0))
                    {
                        Monitor.Wait(waiting);
                    }
                    if(!running)
                    {
                        return;
                    }
                    to = client;
                    bytes = waiting.ToArray();
                    waiting.Clear();
                }
                try
                {
                    to.GetStream().Write(bytes, 0, bytes.Length);
                }
                catch(Exception e) when(e is System.IO.IOException || e is ObjectDisposedException || e is InvalidOperationException)
                {
                    // Serve sees the same connection end and waits for the next.
                }
            }
        }

        private volatile bool running;
        private TcpClient client;
        private readonly TcpListener listener;
        private readonly Queue<byte> waiting = new Queue<byte>();
        private const int MostWaiting = 1 << 20;
    }
}

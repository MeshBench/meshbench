//
// The far end of a board's buttons, under Renode.
//
// A board profile declares what somebody can press on it, and the workbench
// draws whatever it declared. That declaration is worth nothing on its own: a
// button nothing drives is a control that reports success and changes no pin,
// which is indistinguishable from firmware that ignores the button - and the
// second is a bug somebody would go looking for.
//
// The QEMU boards have had this since the T-Deck: a device inside the machine
// reads a socket the workbench listens on and moves the pins. This is the same
// device for the other emulator, reading the same eight-byte messages, so a
// press on a Heltec T114 and a press on a T-Deck differ in nothing above this
// file.
//
// TCP rather than a socket file because Renode offers nothing else, which is
// the same reason its console is on a port.
//
// It also watches the board's lamps (#600). A lamp is an output the firmware
// drives, and the platform description connects each declared lamp pin's
// output to this peripheral; every change of level goes back over the same
// socket as an eight-byte message tagged 'L', with the pin and the level.
//
using System;
using System.Net.Sockets;
using System.Threading;
using Antmicro.Renode.Core;
using Antmicro.Renode.Logging;
using Antmicro.Renode.Peripherals;
using Antmicro.Renode.Peripherals.Bus;

namespace Antmicro.Renode.Peripherals.Miscellaneous
{
    // The converter this feeds, named as an interface so the input channel does
    // not have to know which model is registered - and so a board with no
    // converter can leave it out.
    public interface IMeshBenchMeter : IPeripheral
    {
        void SetInput(int input, uint raw);
    }

    // The board's own USB port, for the one thing a host does to it that is
    // not bytes: the 1200-baud touch a flasher sends to ask for the bootloader.
    public interface IMeshBenchUsbPort : IPeripheral
    {
        void Touch();
    }

    // The chip's power, for what is done to it from outside: a USB cable put in
    // or pulled out, and a pin that wakes it from System OFF.
    public interface IMeshBenchPower : IPeripheral
    {
        bool Vbus { get; set; }
        bool Off { get; }
        void Wake(uint reason);
        void PowerOn();
        event Action<bool> TurnedOff;
    }

    // On the bus at an address nothing on this chip uses, because that is how a
    // .repl registers a peripheral and there is no lighter way to declare one.
    // Nothing reads or writes it: the guest does not know it is there, which is
    // correct - a person pressing a button is not something firmware can query.
    public class MeshBenchInputs : IDoubleWordPeripheral, IKnownSize, IDisposable, IGPIOReceiver
    {
        // The two GPIO ports of an nRF52840 and, optionally, the converter its
        // cell is read through. Ports are required: a board with no buttons
        // does not get one of these at all.
        public MeshBenchInputs(int port, IGPIOReceiver gpio0, IGPIOReceiver gpio1,
                               IMeshBenchMeter meter = null, IMeshBenchUsbPort usb = null,
                               IMeshBenchPower power = null)
        {
            this.port = port;
            this.gpio0 = gpio0;
            this.gpio1 = gpio1;
            this.meter = meter;
            this.usb = usb;
            this.power = power;
            if(power != null)
            {
                power.TurnedOff += off => Send('P', (byte)(off ? 1 : 0), 0);
            }
            Start();
        }

        public long Size => 0x100;

        public uint ReadDoubleWord(long offset) => 0;

        public void WriteDoubleWord(long offset, uint value)
        {
        }

        // A lamp pin changed level. The number is the flat pin the platform
        // description connected it as. Sent as it happens; a level seen before
        // the workbench is connected is sent when it connects.
        public void OnGPIO(int number, bool value)
        {
            lock(lampLock)
            {
                bool was;
                if(lamps.TryGetValue(number, out was) && was == value)
                {
                    return;
                }
                lamps[number] = value;
            }
            SendLamp(number, value);
        }

        private void SendLamp(int pin, bool level)
        {
            Send('L', (byte)pin, (byte)(level ? 1 : 0));
        }

        private void Send(char tag, byte first, byte second)
        {
            var c = client;
            if(c == null)
            {
                return;
            }
            var message = new byte[MessageLength];
            message[0] = (byte)tag;
            message[1] = first;
            message[2] = second;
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

        public void Reset()
        {
            // Deliberately nothing. A reset is the board restarting, and the
            // workbench is still holding the same buttons it was holding - it
            // re-sends what is held when the connection is remade, and this end
            // has no opinion about the levels in between.
        }

        public void Dispose()
        {
            running = false;
            var c = client;
            client = null;
            if(c != null)
            {
                try { c.Close(); } catch(Exception) { }
            }
        }

        private void Start()
        {
            running = true;
            thread = new Thread(Serve)
            {
                IsBackground = true,
                Name = "meshbench-inputs"
            };
            thread.Start();
        }

        // One connection, retried until the machine goes away.
        //
        // The workbench is listening before Renode starts, so the first attempt
        // normally succeeds; the retry is for a board brought up while the
        // workbench is still opening its sockets, which is a race nobody should
        // have to think about.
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
                    if(!running)
                    {
                        return;
                    }
                    this.Log(LogLevel.Debug, "inputs: not connected yet: {0}", e.Message);
                    Thread.Sleep(RetryMs);
                    continue;
                }
                this.Log(LogLevel.Info, "inputs: connected on port {0}", port);
                // Whatever the lamps already are, so a light lit at boot is
                // not lost to a workbench that connected after it.
                var seen = new System.Collections.Generic.List<System.Collections.Generic.KeyValuePair<int, bool>>();
                lock(lampLock)
                {
                    seen.AddRange(lamps);
                }
                foreach(var kv in seen)
                {
                    SendLamp(kv.Key, kv.Value);
                }
                Read(client.GetStream());
                if(running)
                {
                    this.Log(LogLevel.Warning, "inputs: the workbench let go of this board's buttons");
                }
                return;
            }
        }

        private void Read(NetworkStream wire)
        {
            var message = new byte[MessageLength];
            while(running)
            {
                var at = 0;
                while(at < MessageLength)
                {
                    int got;
                    try
                    {
                        got = wire.Read(message, at, MessageLength - at);
                    }
                    catch(Exception)
                    {
                        return;
                    }
                    if(got <= 0)
                    {
                        return;
                    }
                    at += got;
                }
                Apply(message);
            }
        }

        // Every message is a tag and seven bytes of payload, fixed width so a
        // reader can skip what is not its own without knowing how long it was.
        private void Apply(byte[] message)
        {
            switch((char)message[0])
            {
            case 'B':
                Drive(message[1], message[2] != 0);
                break;
            case 'A':
                var raw = (uint)(message[2] | (message[3] << 8));
                if(meter == null)
                {
                    this.Log(LogLevel.Debug, "inputs: a reading for a converter this board has not got");
                    break;
                }
                meter.SetInput(message[1], raw);
                // Logged because it is otherwise unobservable from outside: no
                // MeshCore console build here prints its cell voltage, so this
                // line is the only place the number the firmware will read can
                // be checked against the one the simulation sent.
                this.Log(LogLevel.Info, "inputs: converter input {0} reads {1} counts", message[1], raw);
                break;
            case 'U':
                // The host opened the port at 1200 baud and dropped DTR. What
                // that does is the firmware's to decide: the Adafruit core
                // restarts into its bootloader, a bootloader already running
                // carries on.
                if(usb == null)
                {
                    this.Log(LogLevel.Warning, "inputs: a USB touch for a board whose console is not on USB");
                    break;
                }
                usb.Touch();
                break;
            case 'V':
                if(power != null)
                {
                    power.Vbus = message[1] != 0;
                    this.Log(LogLevel.Info, "inputs: USB power {0}", message[1] != 0 ? "on" : "off");
                }
                break;
            case 'O':
                power?.PowerOn();
                break;
            case 'K':
            case 'T':
                // A keyboard and a touch panel, which no board this emulator
                // runs carries. Skipped rather than logged: the workbench sends
                // to every device on the channel and each keeps its own.
                break;
            default:
                this.Log(LogLevel.Warning, "inputs: a message tagged '{0}'", (char)message[0]);
                break;
            }
        }

        // Pins arrive in the flat numbering the nRF52 Arduino core and every
        // board profile use: P0.x is x and P1.x is 32+x. Renode names the two
        // ports separately, so this is where the two conventions meet, in one
        // place rather than in each board's wiring.
        private void Drive(int pin, bool level)
        {
            var line = pin < PinsPerPort ? gpio0 : gpio1;
            // Straight onto the port from this reader's own thread, which is
            // what the monitor does for the pins a board holds high at bring-up
            // - "gpio1 OnGPIO 10 true" in a node's own script, running on
            // Renode's monitor thread and not on the emulation one.
            line.OnGPIO(pin % PinsPerPort, level);
            if(power != null && power.Off && Senses(pin, level))
            {
                power.Wake(WokenByPin);
            }
        }

        // PIN_CNF's SENSE field: 2 wakes the chip on a high pin, 3 on a low one.
        private bool Senses(int pin, bool level)
        {
            var port = 0x50000000ul + (pin < PinsPerPort ? 0ul : 0x300ul);
            var config = power.GetMachine().SystemBus.ReadDoubleWord(port + 0x700 + 4 * (ulong)(pin % PinsPerPort));
            return ((config >> 16) & 3) == (level ? 2u : 3u);
        }

        private const uint WokenByPin = 1u << 16;

        private readonly System.Collections.Generic.Dictionary<int, bool> lamps =
            new System.Collections.Generic.Dictionary<int, bool>();
        private readonly object lampLock = new object();
        private readonly object sendLock = new object();

        private const int MessageLength = 8;
        private const int PinsPerPort = 32;
        private const int RetryMs = 200;

        private readonly int port;
        private readonly IGPIOReceiver gpio0;
        private readonly IGPIOReceiver gpio1;
        private readonly IMeshBenchMeter meter;
        private readonly IMeshBenchUsbPort usb;
        private readonly IMeshBenchPower power;

        private volatile bool running;
        private TcpClient client;
        private Thread thread;
    }
}

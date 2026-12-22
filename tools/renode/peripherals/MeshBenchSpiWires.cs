//
// The SPI devices on an nRF52 board, hung off the pins they are wired to
// rather than off one controller.
//
// The radio on a board is soldered to pins, not to SPIM3. Which of the part's
// four SPI controllers drives those pins is the firmware's choice, made by
// writing the pin numbers into that controller's PSEL registers: MeshCore's
// Arduino core puts the T114's SX1262 on SPIM3 and its display on SPIM2, and
// mesh-rs puts the same SX1262 on SPIM2. Renode's controller holds one device
// for good, so with the radio fixed to SPIM3 the second firmware's radio
// commands went to the display and the radio never heard a byte.
//
// So the devices sit on MeshBenchSpiWires, addressed by the flat number of
// their SCK pin (P0.x is x, P1.x is 32+x), and each controller carries a
// MeshBenchSpiPort that forwards to whichever device is on the pin its
// PSEL.SCK names. Until the firmware writes PSEL.SCK, and for a value naming no
// device, the port forwards to its home device: what the board profile says
// sits on that controller, which is the arrangement that held before this.
//
// A device whose SCK pin the profile does not record sits at an address no pin
// has (64 and up), so it is only ever reached as a home device.
//
using System.Collections.Generic;
using Antmicro.Renode.Core;
using Antmicro.Renode.Core.Structure;
using Antmicro.Renode.Core.Structure.Registers;
using Antmicro.Renode.Logging;
using Antmicro.Renode.Peripherals.Bus;

namespace Antmicro.Renode.Peripherals.SPI
{
    public class MeshBenchSpiWires : SimpleContainer<ISPIPeripheral>, IDoubleWordPeripheral, IKnownSize
    {
        public MeshBenchSpiWires(IMachine machine) : base(machine)
        {
        }

        public override void Reset()
        {
        }

        // Nothing to read or write: the block exists so the platform
        // description has somewhere to hang the devices.
        public uint ReadDoubleWord(long offset) => 0;

        public void WriteDoubleWord(long offset, uint value)
        {
        }

        public long Size => 0x4;

        public ISPIPeripheral On(int pin)
        {
            ISPIPeripheral device;
            return TryGetByAddress(pin, out device) ? device : null;
        }
    }

    public class MeshBenchSpiPort : ISPIPeripheral
    {
        public MeshBenchSpiPort(IMachine machine, NRF52840_SPI controller, MeshBenchSpiWires wires, int home = -1)
        {
            this.wires = wires;
            this.home = home;
            sck = home;
            // PSEL is not defined by Renode's controller, so there is nothing
            // to hook; the port defines the three registers, keeping what is
            // written as the part does, and listens to SCK.
            controller.RegistersCollection.DefineRegister(PselSck, Disconnected)
                .WithValueField(0, 32, name: "PSEL.SCK", writeCallback: (_, value) => Select((uint)value));
            controller.RegistersCollection.DefineRegister(PselMosi, Disconnected)
                .WithValueField(0, 32, name: "PSEL.MOSI");
            controller.RegistersCollection.DefineRegister(PselMiso, Disconnected)
                .WithValueField(0, 32, name: "PSEL.MISO");
            // Nor are STOP and its event, which a driver waits on as it closes
            // the controller. A transfer here is over by the time STOP is
            // written, so there is nothing to stop and the event is at once.
            var stopped = false;
            controller.RegistersCollection.DefineRegister(TasksStop)
                .WithValueField(0, 32, name: "TASKS_STOP", writeCallback: (_, value) => stopped |= value != 0);
            controller.RegistersCollection.DefineRegister(EventsStopped)
                .WithValueField(0, 32, name: "EVENTS_STOPPED", valueProviderCallback: _ => stopped ? 1u : 0u,
                    writeCallback: (_, value) => stopped = value != 0);
        }

        public void Reset()
        {
            sck = home;
        }

        public byte Transmit(byte data)
        {
            var device = Target();
            return device != null ? device.Transmit(data) : (byte)0xFF;
        }

        public void FinishTransmission()
        {
            Target()?.FinishTransmission();
        }

        private ISPIPeripheral Target() => wires.On(sck) ?? wires.On(home);

        private void Select(uint psel)
        {
            var pin = (psel & DisconnectedBit) != 0 ? home : (int)(psel & 0x3F);
            if(pin == sck)
            {
                return;
            }
            sck = pin;
            if(pin != home && wires.On(pin) != null)
            {
                this.Log(LogLevel.Info, "SCK on pin {0}: the device wired there now answers this controller", pin);
            }
        }

        private const long TasksStop = 0x14;
        private const long EventsStopped = 0x104;
        private const long PselSck = 0x508;
        private const long PselMosi = 0x50C;
        private const long PselMiso = 0x510;
        private const uint DisconnectedBit = 1u << 31;
        private const uint Disconnected = 0xFFFFFFFF;

        private readonly MeshBenchSpiWires wires;
        private readonly int home;
        private int sck;
    }
}

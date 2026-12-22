//
// The older halves of the nRF52840's shared serial block: TWI and SPI without
// EasyDMA, which move one byte at a time through RXD and TXD and raise an event
// for each.
//
// MeshCore's Arduino core never uses them. Zephyr does: a RAK 4631's I2C is TWI
// there, and on other boards its SPI is the plain one. NRF52840_TWIM holds the
// registers, since both halves answer at its address, and asks this for what
// the bytes do.
//
using System;
using System.Collections.Generic;
using Antmicro.Renode.Peripherals.I2C;
using Antmicro.Renode.Peripherals.SPI;

namespace Antmicro.Renode.Peripherals.I2C
{
    public class NRF52840_SerialBytes
    {
        // The three events, in the driver's order of interest: a byte is there
        // to read, a byte has gone, and the edge between two of them.
        public bool Ready, Sent, Boundary;

        public void Reset()
        {
            Ready = Sent = Boundary = false;
            receiving = sending = false;
            outgoing.Clear();
            incoming.Clear();
            latched = 0;
        }

        // Start opens a message to a device that is there. Whatever the last
        // one left unsent goes first: a start in the middle is a repeated one.
        public void Start(II2CPeripheral slave, bool receive)
        {
            Flush(slave);
            receiving = receive;
            sending = !receive;
        }

        // Fetch clocks the next byte in from the device, and says whether it did.
        public bool Fetch(II2CPeripheral slave)
        {
            if(!receiving)
            {
                return false;
            }
            var got = slave.Read(1);
            Arrive(got == null || got.Length == 0 ? (byte)0xFF : got[0]);
            Boundary = true;
            return true;
        }

        public bool Send(II2CPeripheral slave, byte value)
        {
            if(!sending)
            {
                return false;
            }
            outgoing.Add(value);
            Sent = Boundary = true;
            return true;
        }

        public void Stop(II2CPeripheral slave)
        {
            Flush(slave);
            receiving = sending = false;
        }

        // Exchange is SPI's byte: one out and one in at once. TXD and RXD are
        // each two deep, so a driver may write a second before it has read the
        // first.
        public void Exchange(ISPIPeripheral device, byte value)
        {
            Arrive(device != null ? device.Transmit(value) : (byte)0xFF);
        }

        // Read takes the byte waiting in RXD. Another behind it raises the
        // event again, because the driver cleared it before reading.
        public byte Read()
        {
            if(incoming.Count > 0)
            {
                latched = incoming.Dequeue();
            }
            Ready |= incoming.Count > 0;
            return latched;
        }

        private void Arrive(byte value)
        {
            incoming.Enqueue(value);
            Ready = true;
        }

        // A device takes a whole message, so the bytes wait for the stop or the
        // repeated start that ends it.
        private void Flush(II2CPeripheral slave)
        {
            if(outgoing.Count > 0)
            {
                slave.Write(outgoing.ToArray());
                outgoing.Clear();
            }
        }

        private readonly List<byte> outgoing = new List<byte>();
        private readonly Queue<byte> incoming = new Queue<byte>();
        private bool receiving, sending;
        private byte latched;
    }
}

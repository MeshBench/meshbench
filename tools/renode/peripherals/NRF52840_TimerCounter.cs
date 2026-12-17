//
// TIMER - the nRF52840 timer/counter, with the three registers Renode's model
// leaves unhandled. Derived from Renode's NRF52840_Timer, MIT licence,
// Copyright (c) 2010-2025 Antmicro.
//
// The SoftDevice schedules every radio event on TIMER0 and drives it with
// TASKS_SHUTDOWN, not STOP and CLEAR:
//
//     shutdown, mode, bitmode, prescaler, CC[0] = 0x3D, INTENSET
//     ... PPI: RTC0 COMPARE[0] -> TIMER0 START
//
// Shutdown stops the timer and leaves the counter at zero; nothing else in
// the sequence clears it. Renode ignores the write, so the second radio
// event starts a counter already past 0x3D and its compare is 2^32 ticks
// away. Bluetooth then waits for ever on its first flash erase. Shortcuts
// and BitMode are the other two writes the SoftDevice makes and Renode drops.
//
// The counter is 32 bits whatever BITMODE says: the inner timers fix their
// limit at construction. A narrower width only changes when an uncleared
// counter wraps, at 16 s for the 24 bits the SoftDevice picks, and it clears
// on every event. CAPTURE is masked to the width, so what firmware reads back
// is right. Like the RTC beside it, every access first brings the CPU's
// elapsed time into the clock. This replaces Renode's model because a peripheral registers once
// at an address, and PPI is reloaded after it so its fixed channels bind to
// this one.
//
using System;

using Antmicro.Renode.Core;
using Antmicro.Renode.Core.Structure.Registers;
using Antmicro.Renode.Exceptions;
using Antmicro.Renode.Logging;
using Antmicro.Renode.Peripherals.Miscellaneous;

namespace Antmicro.Renode.Peripherals.Timers
{
    public class NRF52840_TimerCounter : BasicDoubleWordPeripheral, IKnownSize, INRFEventProvider
    {
        public NRF52840_TimerCounter(IMachine machine, int numberOfEvents) : base(machine)
        {
            IRQ = new GPIO();

            if(numberOfEvents > MaxNumberOfEvents)
            {
                throw new ConstructionException($"Cannot create {nameof(NRF52840_TimerCounter)} with {numberOfEvents} events (must be less than {MaxNumberOfEvents})");
            }
            this.numberOfEvents = numberOfEvents;

            this.eventCompareEnabled = new IFlagRegisterField[numberOfEvents];
            innerTimers = new ComparingTimer[numberOfEvents];
            for(var i = 0u; i < innerTimers.Length; i++)
            {
                var j = i;
                innerTimers[j] = new ComparingTimer(machine.ClockSource, InitialFrequency, this, $"compare{j}", eventEnabled: true);
                innerTimers[j].CompareReached += () =>
                {
                    this.Log(LogLevel.Noisy, "Compare Reached on CC{0} is {1}", j, innerTimers[j].Compare);
                    eventCompareEnabled[j].Value = true;
                    EventTriggered?.Invoke((uint)Register.Compare0EventPending + 0x4u * j);
                    ApplyShortcuts((int)j);
                    UpdateInterrupts();
                };
            }

            DefineRegisters();
        }

        public override void Reset()
        {
            base.Reset();

            foreach(var timer in innerTimers)
            {
                timer.Reset();
            }

            IRQ.Unset();
        }

        public override uint ReadDoubleWord(long offset)
        {
            SyncTime();
            return base.ReadDoubleWord(offset);
        }

        public override void WriteDoubleWord(long offset, uint value)
        {
            SyncTime();
            base.WriteDoubleWord(offset, value);
        }

        public GPIO IRQ { get; }

        public long Size => 0x1000;

        public event Action<uint> EventTriggered;

        private void DefineRegisters()
        {
            Register.Start.Define(this)
                .WithFlag(0, FieldMode.Write, name: "TASKS_START", writeCallback: (_, value) =>
                {
                    if(value)
                    {
                        timerRunning = true;
                        if(mode.Value == Mode.Timer)
                        {
                            foreach(var timer in innerTimers)
                            {
                                timer.Enabled = true;
                            }
                        }
                    }
                })
                .WithReservedBits(1, 31)
            ;

            Register.Stop.Define(this)
                .WithFlag(0, FieldMode.Write, name: "TASKS_STOP", writeCallback: (_, value) =>
                {
                    if(value)
                    {
                        StopCounter();
                    }
                })
                .WithReservedBits(1, 31)
            ;

            Register.Count.Define(this)
                .WithFlag(0, FieldMode.Write, name: "TASK_COUNT", writeCallback: (_, value) =>
                {
                    if(value)
                    {
                        if(!timerRunning)
                        {
                            this.Log(LogLevel.Warning, "Triggered TASK_COUNT before issuing TASK_START, ignoring...");
                            return;
                        }
                        if(mode.Value == Mode.Timer)
                        {
                            this.Log(LogLevel.Warning, "Triggered TASK_COUNT in TIMER mode, ignoring...");
                            return;
                        }
                        var i = 0;
                        foreach(var timer in innerTimers)
                        {
                            timer.Value++;
                            if(timer.Compare == timer.Value)
                            {
                                eventCompareEnabled[i].Value = true;
                                UpdateInterrupts();
                            }
                            i++;
                        }
                    }
                })
                .WithReservedBits(1, 31)
            ;

            Register.Clear.Define(this)
                .WithFlag(0, FieldMode.Write, name: "TASK_CLEAR", writeCallback: (_, value) =>
                {
                    if(value)
                    {
                        ClearCounter();
                    }
                })
                .WithReservedBits(1, 31)
            ;

            Register.Shutdown.Define(this)
                .WithFlag(0, FieldMode.Write, name: "TASKS_SHUTDOWN", writeCallback: (_, value) =>
                {
                    if(value)
                    {
                        StopCounter();
                        ClearCounter();
                    }
                })
                .WithReservedBits(1, 31)
            ;

            Register.Shortcuts.Define(this)
                .WithFlags(0, MaxNumberOfEvents, out compareClear, name: "COMPARE_CLEAR")
                .WithReservedBits(MaxNumberOfEvents, 8 - MaxNumberOfEvents)
                .WithFlags(8, MaxNumberOfEvents, out compareStop, name: "COMPARE_STOP")
                .WithReservedBits(8 + MaxNumberOfEvents, 24 - MaxNumberOfEvents)
            ;

            Register.BitMode.Define(this)
                .WithValueField(0, 2, out bitMode, name: "BITMODE")
                .WithReservedBits(2, 30)
            ;

            Register.Capture0.DefineMany(this, (uint)numberOfEvents, setup: (register, idx) =>
            {
                register
                    .WithFlag(0, FieldMode.Write, name: "TASKS_CAPTURE", writeCallback: (_, __) =>
                    {
                        SetCompare(idx, innerTimers[idx].Value & CounterMask);
                    })
                    .WithReservedBits(1, 31);
            });

            Register.Compare0EventPending.DefineMany(this, (uint)numberOfEvents, setup: (register, idx) =>
            {
                register
                    .WithFlag(0, out eventCompareEnabled[idx], name: $"EVENTS_COMPARE[{idx}]", writeCallback: (_, __) =>
                    {
                        UpdateInterrupts();
                    })
                    .WithReservedBits(1, 31);
            });

            Register.InterruptEnableSet.Define(this)
                .WithReservedBits(0, 16)
                .WithFlags(16, numberOfEvents, out eventCompareInterruptEnabled, FieldMode.Set | FieldMode.Read, name: "COMPARE")
                .WithReservedBits(22 - MaxNumberOfEvents + numberOfEvents, 10 + MaxNumberOfEvents - numberOfEvents)
                .WithChangeCallback((_, __) =>
                {
                    UpdateInterrupts();
                })
            ;

            Register.InterruptEnableClear.Define(this)
                .WithReservedBits(0, 16)
                .WithFlags(16, numberOfEvents, name: "COMPARE", writeCallback: (i, _, value) => { if(value) eventCompareInterruptEnabled[i].Value = false; })
                .WithReservedBits(22 - MaxNumberOfEvents + numberOfEvents, 10 + MaxNumberOfEvents - numberOfEvents)
                .WithChangeCallback((_, __) =>
                {
                    UpdateInterrupts();
                })
            ;

            Register.Mode.Define(this)
                .WithEnumField(0, 2, out mode, name: "MODE", changeCallback: (_, value) =>
                {
                    if(value != Mode.Timer && innerTimers[0].Enabled)
                    {
                        this.Log(LogLevel.Error, "Switching timer to COUNTER mode while the timer is running");
                    }
                })
            ;

            Register.Prescaler.Define(this)
                .WithValueField(0, 4, out prescaler, name: "PRESCALER", writeCallback: (_, value) =>
                {
                    foreach(var timer in innerTimers)
                    {
                        timer.Divider = (uint)(1 << (int)value);
                    }
                })
                .WithReservedBits(12, 20)
            ;

            Register.Compare0.DefineMany(this, (uint)numberOfEvents, setup: (register, idx) =>
            {
                register
                    .WithValueField(0, 32, name: "CAPTURE_COMPARE", writeCallback: (_, value) =>
                    {
                        SetCompare(idx, value);
                    },
                    valueProviderCallback: _ =>
                    {
                        return (uint)innerTimers[idx].Compare;
                    });
            });
        }

        // CAPTURE and the compares are taken against the CPU's own clock,
        // which runs ahead of everything else for up to a quantum. Without
        // this a read made a millisecond into the quantum sees the timer as
        // it was at its start.
        private void SyncTime()
        {
            if(machine.GetSystemBus(this).TryGetCurrentCPU(out var cpu))
            {
                cpu.SyncTime();
            }
        }

        private void StopCounter()
        {
            timerRunning = false;
            foreach(var timer in innerTimers)
            {
                timer.Enabled = false;
            }
        }

        private void ClearCounter()
        {
            foreach(var timer in innerTimers)
            {
                timer.Value = 0;
            }
        }

        private void ApplyShortcuts(int idx)
        {
            if(compareClear[idx].Value)
            {
                ClearCounter();
            }
            if(compareStop[idx].Value)
            {
                StopCounter();
            }
        }

        // BITMODE 0..3 is 16, 8, 24 and 32 bits.
        private ulong CounterMask => bitMode.Value switch
        {
            0 => 0xFFFFUL,
            1 => 0xFFUL,
            2 => 0xFFFFFFUL,
            _ => 0xFFFFFFFFUL,
        };

        private void SetCompare(int idx, ulong value)
        {
            eventCompareEnabled[idx].Value = false;
            UpdateInterrupts();
            innerTimers[idx].Compare = value;
        }

        private void UpdateInterrupts()
        {
            var flag = false;

            for(var i = 0; i < numberOfEvents; i++)
            {
                flag |= eventCompareInterruptEnabled[i].Value && eventCompareEnabled[i].Value;
            }

            IRQ.Set(flag);
        }

        private IFlagRegisterField[] eventCompareInterruptEnabled;
        private IValueRegisterField prescaler;
        private IEnumRegisterField<Mode> mode;
        private IValueRegisterField bitMode;
        private IFlagRegisterField[] compareClear;
        private IFlagRegisterField[] compareStop;
        private bool timerRunning;

        private readonly IFlagRegisterField[] eventCompareEnabled;

        private readonly ComparingTimer[] innerTimers;

        private readonly int numberOfEvents;
        private const int InitialFrequency = 16000000;
        private const int MaxNumberOfEvents = 6;

        private enum Mode
        {
            Timer,
            Counter,
            LowPowerCounter
        }

        private enum Register : long
        {
            Start = 0x000,
            Stop = 0x004,
            Count = 0x008,
            Clear = 0x00C,
            Shutdown = 0x010,

            Capture0 = 0x040,
            Capture1 = 0x044,
            Capture2 = 0x048,
            Capture3 = 0x04C,
            Capture4 = 0x050,
            Capture5 = 0x054,

            Compare0EventPending = 0x140,
            Compare1EventPending = 0x144,
            Compare2EventPending = 0x148,
            Compare3EventPending = 0x14C,
            Compare4EventPending = 0x150,
            Compare5EventPending = 0x154,

            Shortcuts = 0x200,

            InterruptEnableSet = 0x304,
            InterruptEnableClear = 0x308,

            Mode = 0x504,
            BitMode = 0x508,
            Prescaler = 0x510,

            Compare0 = 0x540,
            Compare1 = 0x544,
            Compare2 = 0x548,
            Compare3 = 0x54C,
            Compare4 = 0x550,
            Compare5 = 0x554
        }
    }
}
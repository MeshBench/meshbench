//
// Loading virtual-sx1262, and the ABI it exposes.
//
// The chip is a C library, and this is the declaration of it. Two things are
// done the long way round here on purpose.
//
// The library is opened by path rather than by a DllImport name, because the
// path is decided by whoever started this emulator and named in
// MESHBENCH_RADIO_LIB. A DllImport name would need the file on the loader's
// search path, which means an environment variable set around Renode on Linux,
// a different one on macOS and a directory on Windows - three ways to get the
// same thing subtly wrong, for a file whose location we already know.
//
// And the entry points are delegates over dlsym rather than DllImport
// declarations, because Renode compiles this file at load time and may be
// running on Mono or on .NET. NativeLibrary and its resolver are not on both.
// dlopen and LoadLibrary are.
//
// The ABI is a contract, and the other side of it is
// MeshBench/virtual-sx1262's include/virtual_sx1262.h. It is append-only:
// never reorder a struct, never change what an entry point means. The floor is
// ABI 1.3, the version that added the byte-at-a-time SPI path, which is the
// only one an emulator can use - Renode's ISPIPeripheral.Transmit is called
// once per clocked byte and must answer that byte before the next.
//
// The two structs below are laid out to the newest ABI this file knows, 1.7.
// Append-only cuts one way: an older library writes a prefix of them and the
// rest stays zero, which is safe, but a newer one may have appended fields
// and would write past the end, which corrupts whatever is beyond rather than
// failing. So a minor above the newest known is refused, and declaring it
// means bringing both structs up to its header first (#747).
//
using System;
using System.IO;
using System.Runtime.InteropServices;

namespace Antmicro.Renode.Peripherals.Radio
{
    // Laid out to match vsx_state exactly, as of ABI 1.7. Sequential, and no
    // field may be reordered or resized: a mismatch here does not fail, it
    // reads one setting as another. The comment on each group is the minor
    // that appended it; a library older than that leaves it zero.
    [StructLayout(LayoutKind.Sequential)]
    public struct VsxState
    {
        public uint FreqHz;
        public uint BandwidthHz;
        public ushort PreambleSyms;
        public ushort IrqMask;
        public ushort IrqFlags;
        public byte SpreadingFactor;
        public byte CodingRate;
        public byte Mode;          // 0 standby, 1 rx, 2 tx, 3 cad
        public sbyte TxPowerDbm;
        public byte RxGainReg;
        public byte FemAtTx;       // 0 never transmitted, 1 module out, 2 module in
        public ushort Dio1Mask;
        // 1.4
        public byte CadSymbolNum;
        public byte CadDetPeak;
        public byte CadDetMin;
        public byte CadExitMode;
        // 1.5
        public ushort SyncWord;
        public byte LowDataRateOptimize;
        // 1.6
        public byte PacketType;
        public byte FallbackMode;
        public byte RegulatorMode;
        public byte Dio2AsRfSwitch;
        public byte Dio3AsTcxo;
        public byte PaDutyCycle;
        public byte PaHpMax;
        public byte PaDeviceSel;
        public byte SymbNumTimeout;
        public byte StopTimerOnPreamble;
        public byte TxContinuousWave;
        public byte TxInfinitePreamble;
        public byte HeaderImplicit;
        public byte CrcOn;
        public byte InvertIq;
        public uint RxDutyRxPeriod;
        public uint RxDutySleepPeriod;
    }

    // vsx_counters, as of ABI 1.7.
    [StructLayout(LayoutKind.Sequential)]
    public struct VsxCounters
    {
        public uint IrqReads;
        public uint BusyReads;
        public uint BusyMs;
        public uint SpuriousRaises;
        public uint PreambleRaises;
        public uint FramesDropped;
        // 1.4
        public uint IrqSuppressed;
        public uint CadRuns;
        public uint CadDetections;
        // 1.5
        public uint SyncMismatches;
        public uint ParamsRejected;
        // 1.6
        public ushort StatRxPackets;
        public ushort StatCrcErrors;
        public ushort StatHeaderErrors;
    }

    // vsx_power, as of ABI 1.10: microseconds in each physical state, the
    // transmit time again by output power from -17 dBm, and wakes from sleep.
    [StructLayout(LayoutKind.Sequential)]
    public struct VsxPower
    {
        public ulong SleepColdUs;
        public ulong SleepWarmUs;
        public ulong StbyRcUs;
        public ulong StbyXoscUs;
        public ulong FsUs;
        public ulong RxBoostedUs;
        public ulong RxSavingUs;
        public ulong TxUs;
        public ulong CadUs;
        [MarshalAs(UnmanagedType.ByValArray, SizeConst = 40)]
        public ulong[] TxUsByDbm;
        public uint WakesCold;
        public uint WakesWarm;
        public uint SniffWindows;
    }

    [UnmanagedFunctionPointer(CallingConvention.Cdecl)]
    public delegate void VsxDio1Callback(IntPtr user, int asserted);

    public class VirtualSX1262Lib
    {
        public const int AbiMajor = 1;
        public const int AbiMinor = 3;
        // The newest minor the structs above are laid out for.
        // 1.8 added receive failures 4 to 6 and header registers, and nothing
        // to either struct, so its layouts are 1.7's. 1.9 added only
        // vsx_frame_started, so the layouts are still 1.7's. 1.10 added vsx_get_power, with a struct of
        // its own, and nothing to these two. 1.11 added vsx_set_channel_level.
        public const int AbiNewestMinor = 11;
        // The minor that added vsx_get_power. Bound only from it, so an older
        // chip still loads and simply reports no power.
        public const int AbiPower = 10;
        public const int PowerSize = 408;
        // The minor that added vsx_set_channel_level.
        public const int AbiChannelLevel = 11;
        // The minors that numbered receive failures up to 6 and that added
        // vsx_frame_started.
        public const int AbiRxFaults = 8;
        public const int AbiFrameStarted = 9;
        // The minor that appended irq_suppressed to vsx_counters.
        public const int AbiIrqSuppressed = 4;

        // The minor that added InvertIq to the state.
        public const int AbiInvertIq = 6;
        // sizeof(vsx_state) and sizeof(vsx_counters) at AbiNewestMinor, as a C
        // compiler lays them out. Checked on load, so a field mistyped here
        // fails loudly rather than shifting every field after it.
        public const int StateSize = 52;
        public const int CountersSize = 52;

        public static VirtualSX1262Lib Open(string path)
        {
            var handle = NativeOpen(path);
            if(handle == IntPtr.Zero)
            {
                throw new InvalidOperationException(
                    string.Format("cannot load the chip model at {0}: {1}", path, NativeError()));
            }
            var lib = new VirtualSX1262Lib(handle, path);
            int major, minor;
            lib.AbiVersion(out major, out minor);
            // A major that does not match means every host has to be rebuilt,
            // and the library is saying so; a minor below the floor means an
            // entry point this peripheral calls is not there. Refusing is the
            // point of asking: an unchecked mismatch is a chip that answers
            // plausible nonsense.
            if(major != AbiMajor || minor < AbiMinor)
            {
                throw new InvalidOperationException(string.Format(
                    "{0} is ABI {1}.{2}, and this peripheral needs {3}.{4} or a later minor",
                    path, major, minor, AbiMajor, AbiMinor));
            }
            // A later minor may have appended to vsx_state or vsx_counters,
            // and the library would write the longer struct into the shorter
            // one declared here.
            if(minor > AbiNewestMinor)
            {
                throw new InvalidOperationException(string.Format(
                    "{0} is ABI {1}.{2}, newer than the {1}.{3} this peripheral's structs are laid out for: " +
                    "bring VsxState and VsxCounters up to its header first",
                    path, major, minor, AbiNewestMinor));
            }
            if(Marshal.SizeOf(typeof(VsxState)) != StateSize || Marshal.SizeOf(typeof(VsxCounters)) != CountersSize)
            {
                throw new InvalidOperationException(string.Format(
                    "VsxState is {0} bytes and VsxCounters {1}, where the C header lays them out at {2} and {3}",
                    Marshal.SizeOf(typeof(VsxState)), Marshal.SizeOf(typeof(VsxCounters)), StateSize, CountersSize));
            }
            if(minor >= AbiPower)
            {
                if(Marshal.SizeOf(typeof(VsxPower)) != PowerSize)
                {
                    throw new InvalidOperationException(string.Format(
                        "VsxPower is {0} bytes, where the C header lays it out at {1}",
                        Marshal.SizeOf(typeof(VsxPower)), PowerSize));
                }
                lib.GetPower = (GetPowerFn)lib.Bind("vsx_get_power", typeof(GetPowerFn));
            }
            if(minor >= AbiChannelLevel)
            {
                lib.SetChannelLevel = (SetChannelLevelFn)lib.Bind("vsx_set_channel_level", typeof(SetChannelLevelFn));
            }
            if(minor >= AbiRxFaults)
            {
                lib.DeliverFrameFailed = (DeliverFrameFailedFn)lib.Bind("vsx_deliver_frame_failed", typeof(DeliverFrameFailedFn));
            }
            if(minor >= AbiFrameStarted)
            {
                lib.FrameStarted = (DeliverFrameFn)lib.Bind("vsx_frame_started", typeof(DeliverFrameFn));
                lib.SetStrictReceive = (SetStrictReceiveFn)lib.Bind("vsx_set_strict_receive", typeof(SetStrictReceiveFn));
            }
            lib.Minor = minor;
            return lib;
        }

        public string Path { get; private set; }

        // The library's ABI minor, which says how much of each struct it fills.
        public int Minor { get; private set; }

        public AbiVersionFn AbiVersion;
        public CreateFn Create;
        public DestroyFn Destroy;
        public SetDio1CallbackFn SetDio1Callback;
        public SpiBeginFn SpiBegin;
        public SpiByteFn SpiByte;
        public SpiEndFn SpiEnd;
        public BusyFn Busy;
        public TickFn Tick;
        public SetChannelBusyFn SetChannelBusy;
        public SetChannelLevelFn SetChannelLevel;
        public DeliverFrameFn DeliverFrame;
        // Null from a chip too old to have them.
        public DeliverFrameFailedFn DeliverFrameFailed;
        public DeliverFrameFn FrameStarted;
        public SetStrictReceiveFn SetStrictReceive;
        public TransmitFinishedFn TransmitFinished;
        public TakeTxFn TakeTx;
        public SetFemEnabledFn SetFemEnabled;
        public SetLastSignalFn SetLastSignal;
        public GetStateFn GetState;
        public GetCountersFn GetCounters;
        public GetPowerFn GetPower;
        public SetNoiseSeedFn SetNoiseSeed;

        public delegate void AbiVersionFn(out int major, out int minor);
        public delegate IntPtr CreateFn();
        public delegate void DestroyFn(IntPtr chip);
        public delegate void SetDio1CallbackFn(IntPtr chip, VsxDio1Callback fn, IntPtr user);
        public delegate void SpiBeginFn(IntPtr chip);
        public delegate byte SpiByteFn(IntPtr chip, byte outByte);
        public delegate void SpiEndFn(IntPtr chip);
        public delegate int BusyFn(IntPtr chip);
        public delegate void TickFn(IntPtr chip, ulong nowMs);
        public delegate void SetChannelBusyFn(IntPtr chip, int busy);
        public delegate void SetChannelLevelFn(IntPtr chip, float dbm);
        public delegate void DeliverFrameFn(IntPtr chip, byte[] frame, UIntPtr len);
        public delegate void DeliverFrameFailedFn(IntPtr chip, byte[] frame, UIntPtr len, byte failure);
        public delegate void SetStrictReceiveFn(IntPtr chip, int on);
        public delegate void TransmitFinishedFn(IntPtr chip);
        public delegate UIntPtr TakeTxFn(IntPtr chip, byte[] dst, UIntPtr cap);
        public delegate void SetFemEnabledFn(IntPtr chip, int enabled);
        public delegate void SetLastSignalFn(IntPtr chip, float rssiDbm, float snrDb);
        public delegate void GetStateFn(IntPtr chip, out VsxState state);
        public delegate void GetCountersFn(IntPtr chip, out VsxCounters counters);
        public delegate void GetPowerFn(IntPtr chip, out VsxPower power);
        public delegate void SetNoiseSeedFn(IntPtr chip, ulong seed);

        private VirtualSX1262Lib(IntPtr handle, string path)
        {
            this.handle = handle;
            Path = path;

            AbiVersion = (AbiVersionFn)Bind("vsx_abi_version", typeof(AbiVersionFn));
            Create = (CreateFn)Bind("vsx_create", typeof(CreateFn));
            Destroy = (DestroyFn)Bind("vsx_destroy", typeof(DestroyFn));
            SetDio1Callback = (SetDio1CallbackFn)Bind("vsx_set_dio1_callback", typeof(SetDio1CallbackFn));
            SpiBegin = (SpiBeginFn)Bind("vsx_spi_begin", typeof(SpiBeginFn));
            SpiByte = (SpiByteFn)Bind("vsx_spi_byte", typeof(SpiByteFn));
            SpiEnd = (SpiEndFn)Bind("vsx_spi_end", typeof(SpiEndFn));
            Busy = (BusyFn)Bind("vsx_busy", typeof(BusyFn));
            Tick = (TickFn)Bind("vsx_tick", typeof(TickFn));
            SetChannelBusy = (SetChannelBusyFn)Bind("vsx_set_channel_busy", typeof(SetChannelBusyFn));
            DeliverFrame = (DeliverFrameFn)Bind("vsx_deliver_frame", typeof(DeliverFrameFn));
            TransmitFinished = (TransmitFinishedFn)Bind("vsx_transmit_finished", typeof(TransmitFinishedFn));
            TakeTx = (TakeTxFn)Bind("vsx_take_tx", typeof(TakeTxFn));
            SetFemEnabled = (SetFemEnabledFn)Bind("vsx_set_fem_enabled", typeof(SetFemEnabledFn));
            // In the ABI from 1.0, so bound without a version check.
            SetLastSignal = (SetLastSignalFn)Bind("vsx_set_last_signal", typeof(SetLastSignalFn));
            GetState = (GetStateFn)Bind("vsx_get_state", typeof(GetStateFn));
            GetCounters = (GetCountersFn)Bind("vsx_get_counters", typeof(GetCountersFn));
            SetNoiseSeed = (SetNoiseSeedFn)Bind("vsx_set_noise_seed", typeof(SetNoiseSeedFn));
        }

        // The power tail of the stats record, from byte at: the chip's time in
        // each state, its wakes, transmit time by output power, and the CPU's
        // executed instructions and the rate Renode times them at. Running
        // time is instructions over that rate, which is how Renode advanced
        // the machine's clock; the rest of the clock the CPU spent halted in
        // WFI. Returns where the record now ends, or at unchanged from a chip
        // too old to say.
        public int AppendPower(IntPtr chip, byte[] b, int at, ulong instructions, uint mips, byte regulator)
        {
            if(GetPower == null)
            {
                return at;
            }
            VsxPower p;
            GetPower(chip, out p);
            var states = new[] { p.SleepColdUs, p.SleepWarmUs, p.StbyRcUs, p.StbyXoscUs,
                                 p.FsUs, p.RxBoostedUs, p.RxSavingUs, p.TxUs, p.CadUs };
            foreach(var us in states)
            {
                Put(b, ref at, us, 8);
            }
            Put(b, ref at, p.WakesCold, 4);
            Put(b, ref at, p.WakesWarm, 4);
            Put(b, ref at, p.SniffWindows, 4);
            foreach(var us in p.TxUsByDbm)
            {
                Put(b, ref at, us / 1000, 4);
            }
            Put(b, ref at, instructions, 8);
            Put(b, ref at, mips, 4);
            // The regulator the firmware chose, 0 LDO and 1 DC-DC, because it
            // nearly doubles what receive costs.
            b[at++] = regulator;
            return at;
        }

        // Big-endian, as the rest of the record is.
        private static void Put(byte[] b, ref int at, ulong v, int width)
        {
            for(var i = width - 1; i >= 0; i--)
            {
                b[at++] = (byte)(v >> (8 * i));
            }
        }

        // What AppendPower adds: nine states, three wakes, forty powers, the
        // CPU's two figures, and the regulator.
        public const int PowerTailLength = 9 * 8 + 3 * 4 + 40 * 4 + 8 + 4 + 1;

        private Delegate Bind(string name, Type type)
        {
            var symbol = NativeSymbol(handle, name);
            if(symbol == IntPtr.Zero)
            {
                throw new InvalidOperationException(
                    string.Format("{0} has no {1}: is it virtual-sx1262?", Path, name));
            }
            return Marshal.GetDelegateForFunctionPointer(symbol, type);
        }

        // The platform's loader, by hand, and it is three loaders rather than
        // two.
        //
        // Windows is the odd one, and macOS is the other odd one: dlopen lives
        // in libSystem there, not in a libdl.so.2 - that is a Linux SONAME and
        // naming it on a Mac fails at the P/Invoke rather than at the file
        // being loaded. "Unable to load shared library 'libdl.so.2'" is what
        // came back, which reads as the chip model being missing when the chip
        // model was sitting right there, and left every nRF52 board on macOS
        // running for ever with no radio.
        private static bool OnWindows
        {
            get
            {
                var p = (int)Environment.OSVersion.Platform;
                return p != 4 && p != 6 && p != 128;
            }
        }

        private static bool OnMac
        {
            get
            {
                if(OnWindows)
                {
                    return false;
                }
                // Platform 6 is what Mono reports; modern .NET reports Unix for
                // macOS too, so the directory every Mac has is the tiebreak.
                return (int)Environment.OSVersion.Platform == 6
                    || Directory.Exists("/System/Library/Frameworks");
            }
        }

        private static IntPtr NativeOpen(string path)
        {
            // RTLD_NOW | RTLD_LOCAL: every symbol is resolved below anyway, and
            // a missing one should be named here rather than crash the machine
            // at the first SPI byte.
            if(OnWindows)
            {
                return LoadLibraryW(path);
            }
            return OnMac ? mac_dlopen(path, 2) : dlopen(path, 2);
        }

        private static IntPtr NativeSymbol(IntPtr handle, string name)
        {
            if(OnWindows)
            {
                return GetProcAddress(handle, name);
            }
            return OnMac ? mac_dlsym(handle, name) : dlsym(handle, name);
        }

        private static string NativeError()
        {
            if(OnWindows)
            {
                return string.Format("error {0}", Marshal.GetLastWin32Error());
            }
            var err = OnMac ? mac_dlerror() : dlerror();
            return err == IntPtr.Zero ? "no reason given" : Marshal.PtrToStringAnsi(err);
        }

        private readonly IntPtr handle;

        [DllImport("libdl.so.2", EntryPoint = "dlopen")]
        private static extern IntPtr dlopen(string path, int flags);
        [DllImport("libdl.so.2", EntryPoint = "dlsym")]
        private static extern IntPtr dlsym(IntPtr handle, string name);
        [DllImport("libdl.so.2", EntryPoint = "dlerror")]
        private static extern IntPtr dlerror();

        // The same three, from where macOS keeps them. Separate declarations
        // rather than one name resolved per platform, because a DllImport name
        // is fixed at compile time and Renode compiles this file at load time
        // on whichever runtime it is running.
        [DllImport("libSystem.B.dylib", EntryPoint = "dlopen")]
        private static extern IntPtr mac_dlopen(string path, int flags);
        [DllImport("libSystem.B.dylib", EntryPoint = "dlsym")]
        private static extern IntPtr mac_dlsym(IntPtr handle, string name);
        [DllImport("libSystem.B.dylib", EntryPoint = "dlerror")]
        private static extern IntPtr mac_dlerror();

        [DllImport("kernel32", SetLastError = true, CharSet = CharSet.Unicode)]
        private static extern IntPtr LoadLibraryW(string path);
        [DllImport("kernel32", SetLastError = true)]
        private static extern IntPtr GetProcAddress(IntPtr handle, string name);
    }
}

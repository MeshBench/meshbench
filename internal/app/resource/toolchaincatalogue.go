package resource

// What is published, where, and under what terms.
//
// Data rather than code, and pinned by digest rather than trusted by URL,
// because these are the files an emulated node's whole existence rests on and
// a release asset can be replaced under its own tag.
//
// The platform map is the honest half. A key that is absent means no build
// exists for that machine, and the row says so instead of offering a download
// that could not work; Unsupported is the stronger statement, for a platform
// where the build exists and the path still does not.

// Where each tool's release lives, spelled once so a bump moves one line
// rather than four.
//
// Every one of these names a tag and never "latest". The rule a pin is held
// to, and who moves it, is written down once in packaging/emulator-pins.env,
// which the release pipeline fetches by and which the tests beside this file
// check these URLs against: what CI puts in a bundle and what a first run
// downloads have to be the same build, or a bug reproduces on one machine and
// not the other.
const (
	qemuBase   = "https://github.com/MeshBench/qemu/releases/download/v9.2.2-meshbench-sx1262-19/"
	renodeBase = "https://github.com/MeshBench/renode/releases/download/meshbench-20261217-a4d3ba3/"
	chipBase   = "https://github.com/MeshBench/virtual-sx1262/releases/download/v1.7.0-rc.1/"
)

// qemuArm64LinuxIsUntried is the one platform the fork builds and this does not
// serve.
//
// Not a missing build: the release carries an aarch64 Linux tarball beside the
// three the bundles are cut for. What is missing is anybody having run an
// emulated board on arm64 Linux, and the pins the bundle and this catalogue are
// held to name three platforms. Pinning a fourth digest nothing has ever
// unpacked would be a claim rather than a check, so the row says where the
// build is instead.
const qemuArm64LinuxIsUntried = "the fork publishes an aarch64 Linux build and " +
	"nothing here has started an emulated board on arm64 Linux, so it is not " +
	"pinned. Take qemu-xtensa-softmmu-*-aarch64-linux-gnu.tar.xz from the " +
	"MeshBench/qemu release and put qemu-system-xtensa in this directory, or " +
	"set MESHBENCH_QEMU"

// toolReleases is every tool the emulator lookup asks for, in the order they
// are needed: nothing boots without the chip, and which emulator follows
// depends on the board.
//
// The chip's version tracks its ABI rather than the library, because a host
// declares the version it needs and refuses one that cannot serve it. 1.3 is
// the one with the byte-at-a-time SPI path, which is the only path an emulator
// can use: its controller clocks one byte and wants the answering byte back
// before it clocks the next.
var toolReleases = []toolRelease{{
	Name:    "virtual-sx1262",
	Version: "v1.7.0-rc.1",
	MCU:     "",
	Why: "the SX1262 itself, which both emulators load and a native node links; " +
		"every emulated node needs it, ESP32 or nRF52",
	Terms: chipModelTerms,
	Assets: map[string]toolAsset{
		"linux/amd64": {
			URL:    chipBase + "virtual-sx1262-linux-amd64.tar.gz",
			SHA256: "14c5ae90e1f63c6ab158e5175f13981692a2b77d9a522f5f9189b3f1aef35e00",
			Bytes:  47704, Kind: tarGzip, Magic: elfAMD64,
			Root:   "virtual-sx1262-linux-amd64",
			Binary: "virtual-sx1262-linux-amd64/lib/libvirtualsx1262.so",
		},
		"darwin/arm64": {
			URL:    chipBase + "virtual-sx1262-macos-arm64.tar.gz",
			SHA256: "cbd63b34c66e13ae85b1b4eb4837fa384aaf3ae641ffb109c1d63405e7d7f24d",
			Bytes:  34014, Kind: tarGzip, Magic: machARM64,
			Root:   "virtual-sx1262-macos-arm64",
			Binary: "virtual-sx1262-macos-arm64/lib/libvirtualsx1262.dylib",
		},
		"windows/amd64": {
			URL:    chipBase + "virtual-sx1262-windows-amd64.tar.gz",
			SHA256: "2c4c93d4d38d37aa92e79e6742f12287ebde7733fd881b760a062622008a0c88",
			Bytes:  190524, Kind: tarGzip, Magic: peAMD64,
			Root:   "virtual-sx1262-windows-amd64",
			Binary: "virtual-sx1262-windows-amd64/lib/libvirtualsx1262.dll",
		},
	},
}, {
	Name:    "qemu-system-xtensa",
	Version: "v9.2.2-meshbench-sx1262-19",
	MCU:     "ESP32",
	Why: "the emulator for the ESP32 family, carrying our SX1262 device, its " +
		"DIO1 line and the GPIO implementation upstream has not got, and the " +
		"Wi-Fi model the boards' own network and update page need, and the " +
		"Bluetooth controller their BLE companions need",
	Terms: qemuTerms,
	Assets: map[string]toolAsset{
		"linux/amd64": {
			URL:    qemuBase + "qemu-xtensa-softmmu-v9.2.2_meshbench_sx1262_19-x86_64-linux-gnu.tar.xz",
			SHA256: "71554950a70c579a9a2f8a1e341f9a4d9bd98c5aa949631783af254e019d12a6",
			Bytes:  17216908, Kind: tarXZ, Magic: elfAMD64,
			Root: "qemu", Binary: "qemu/bin/qemu-system-xtensa",
		},
		"windows/amd64": {
			URL:    qemuBase + "qemu-xtensa-softmmu-v9.2.2_meshbench_sx1262_19-x86_64-w64-mingw32.tar.xz",
			SHA256: "af71fd20328fa99d945bcb8deffe148ddfaca4bf1b5c83f953e30a6d81cb5c89",
			Bytes:  17742936, Kind: tarXZ, Magic: peAMD64,
			Root: "qemu", Binary: "qemu/bin/qemu-system-xtensa.exe",
		},
		"darwin/arm64": {
			URL:    qemuBase + "qemu-xtensa-softmmu-v9.2.2_meshbench_sx1262_19-aarch64-apple-darwin.tar.xz",
			SHA256: "3a4beabb89ab5222d38288c623999d800faa6d419d0e30c068f3c614b0cc662d",
			Bytes:  5105096, Kind: tarXZ, Magic: machARM64,
			Root: "qemu", Binary: "qemu/bin/qemu-system-xtensa",
		},
	},
	Unsupported: map[string]string{
		"linux/arm64": qemuArm64LinuxIsUntried,
	},
}, {
	Name:    "renode",
	Version: "meshbench-20261217-a4d3ba3",
	MCU:     "nRF52",
	Why: "the emulator for the nRF52 boards, carrying the SEVONPEND fix without " +
		"which the firmware sleeps for ever with its wake condition already true, " +
		"and the GPIO fix without which a Bluetooth companion boots into its " +
		"rescue console",
	Terms: renodeTerms,
	Assets: map[string]toolAsset{
		"linux/amd64": {
			URL:    renodeBase + "renode-1.16.1.linux-portable-meshbench.tar.gz",
			SHA256: "882f029bb7744ecfd6bcc6da1e4417e4fbcafe387e236902e0a4c9162f14fec5",
			Bytes:  62307735, Kind: tarGzip, Magic: elfAMD64,
			Root: "renode_1.16.1-portable", Binary: "renode_1.16.1-portable/renode",
		},
		// The one app bundle in the catalogue, and the reason its Root and
		// Binary look unlike the others: macOS Renode is published as a .app,
		// so the launcher is inside it rather than at the archive's top level.
		//
		// What this row now claims is that the download is a real Renode and a
		// node will find it - the launcher is a Mach-O arm64 executable where
		// the old asset had none. It does not claim an nRF52 board has been
		// booted on macOS: nothing has run one there, and no workflow does. So
		// this is offered rather than asserted, and the bring-up is still owed.
		"darwin/arm64": {
			URL:    renodeBase + "renode-meshbench-macos-arm64-portable.tar.gz",
			SHA256: "fbca568e1d8f754ccfe09e09e7b3a055e67261e404dfdc71c43b5dbec785e552",
			Bytes:  56567268, Kind: tarGzip, Magic: machARM64,
			Root: "Renode.app", Binary: "Renode.app/Contents/MacOS/renode",
		},
		// The one zip in the catalogue. Renode publishes its Windows build that
		// way, which is the second of the three things that used to make a
		// Windows fetch impossible.
		"windows/amd64": {
			URL:    renodeBase + "meshbench-renode-1.16.1.windows-portable.zip",
			SHA256: "4e3405e21335297cef84110baff13e72f8985c99ceb341b5fe1347be20cc303e",
			Bytes:  104733916, Kind: zipArchive, Magic: peAMD64,
			Root: "renode_1.16.1-portable", Binary: "renode_1.16.1-portable/renode.exe",
		},
	},
	Unsupported: map[string]string{
		"darwin/amd64": "no macOS Intel package is published",
	},
}}

// The terms each tool arrives under, readable before the download rather than
// after it. The full texts are in the application's own Licences window and in
// every release bundle's LICENCES directory; what belongs here is the part
// somebody has to have read before pressing Fetch.
const (
	chipModelTerms = "The SX1262 model is MeshBench/virtual-sx1262, which is MIT " +
		"and public. It is a separate repository because four things link the same " +
		"chip - MeshCore built for this host, our QEMU fork, Renode's peripheral, " +
		"and eventually MeshBench - and it stays permissive because QEMU is GPLv2 " +
		"and MeshBench is GPL-3.0-or-later, which no one copyleft licence can serve " +
		"both of. It is loaded by the emulator at runtime and is not linked into " +
		"MeshBench."
	qemuTerms = "QEMU is GPL-2.0, with parts under compatible licences. This build " +
		"is our own fork - the meshbench-main branch of MeshBench/qemu, which is " +
		"public, and every release carries the source archive the licence requires " +
		"beside the binaries. It is run as a separate process and is never linked " +
		"into MeshBench, so the two sit beside each other as aggregation rather " +
		"than as one work."
	renodeTerms = "Renode is MIT, from Antmicro, and this is the meshbench branch " +
		"of MeshBench/renode, which is public. The portable package carries a .NET " +
		"runtime (MIT, Microsoft) and renode-infrastructure (MIT, with LGPL parts) " +
		"inside it. Run as a separate process, never linked into MeshBench."
)

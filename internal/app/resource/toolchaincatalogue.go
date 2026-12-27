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
	qemuBase   = "https://github.com/MeshBench/qemu/releases/download/v9.2.2-meshbench-sx1262-35/"
	renodeBase = "https://github.com/MeshBench/renode/releases/download/meshbench-20261227-f3f5fcd/"
	chipBase   = "https://github.com/MeshBench/virtual-sx1262/releases/download/v1.8.1/"
	// The Linux VM's emulator, a release of its own: it carries the x86_64
	// builds alone, so the ESP32 emulator above stays where it is.
	qemuX86Base = "https://github.com/MeshBench/qemu/releases/download/v9.2.2-meshbench-sx1262-32/"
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
	Version: "v1.8.1",
	MCU:     "",
	Why: "the SX1262 itself, which both emulators load and a native node links; " +
		"every emulated node needs it, ESP32 or nRF52",
	Terms: chipModelTerms,
	Assets: map[string]toolAsset{
		"linux/amd64": {
			URL:    chipBase + "virtual-sx1262-linux-amd64.tar.gz",
			SHA256: "548b42f7fdb4de9389b775837c0b4d361d0e1e4cf7ff02494a09b4651a43e56a",
			Bytes:  84047, Kind: tarGzip, Magic: elfAMD64,
			Root:   "virtual-sx1262-linux-amd64",
			Binary: "virtual-sx1262-linux-amd64/lib/libvirtualsx1262.so",
		},
		"darwin/arm64": {
			URL:    chipBase + "virtual-sx1262-macos-arm64.tar.gz",
			SHA256: "5da2cfa9c442855b687a86505c63048ed89afd4b31a5d092918305c366c21e23",
			Bytes:  39335, Kind: tarGzip, Magic: machARM64,
			Root:   "virtual-sx1262-macos-arm64",
			Binary: "virtual-sx1262-macos-arm64/lib/libvirtualsx1262.dylib",
		},
		"windows/amd64": {
			URL:    chipBase + "virtual-sx1262-windows-amd64.tar.gz",
			SHA256: "6a09fde44d928a294b76da4c7041824dd9eacabcaa0c95bb48c6b7fd446c717f",
			Bytes:  195936, Kind: tarGzip, Magic: peAMD64,
			Root:   "virtual-sx1262-windows-amd64",
			Binary: "virtual-sx1262-windows-amd64/lib/libvirtualsx1262.dll",
		},
	},
}, {
	Name:    "qemu-system-xtensa",
	Version: "v9.2.2-meshbench-sx1262-35",
	MCU:     "ESP32",
	Why: "the emulator for the ESP32 family, carrying our SX1262 device, its " +
		"DIO1 line and the GPIO implementation upstream has not got, and the " +
		"Wi-Fi model the boards' own network and update page need, and the " +
		"Bluetooth controller their BLE companions need",
	Terms: qemuTerms,
	Assets: map[string]toolAsset{
		"linux/amd64": {
			URL:    qemuBase + "qemu-xtensa-softmmu-v9.2.2_meshbench_sx1262_35-x86_64-linux-gnu.tar.xz",
			SHA256: "db6a022eded0d80f5a730e0e5c405d89a35f7bd031833b24cb84dc21de5c6543",
			Bytes:  17293788, Kind: tarXZ, Magic: elfAMD64,
			Root: "qemu", Binary: "qemu/bin/qemu-system-xtensa",
		},
		"windows/amd64": {
			URL:    qemuBase + "qemu-xtensa-softmmu-v9.2.2_meshbench_sx1262_35-x86_64-w64-mingw32.tar.xz",
			SHA256: "30024d8a374156966f997ffe00a050c86a86cf4ee4c33ee067e33085991f7152",
			Bytes:  17924708, Kind: tarXZ, Magic: peAMD64,
			Root: "qemu", Binary: "qemu/bin/qemu-system-xtensa.exe",
		},
		"darwin/arm64": {
			URL:    qemuBase + "qemu-xtensa-softmmu-v9.2.2_meshbench_sx1262_35-aarch64-apple-darwin.tar.xz",
			SHA256: "5bf6886b06a68819f073e76ce41f174a80f7c3800b57201d1855aec569d3e153",
			Bytes:  5130148, Kind: tarXZ, Magic: machARM64,
			Root: "qemu", Binary: "qemu/bin/qemu-system-xtensa",
		},
	},
	Unsupported: map[string]string{
		"linux/arm64": qemuArm64LinuxIsUntried,
	},
}, {
	Name:    "renode",
	Version: "meshbench-20261227-f3f5fcd",
	MCU:     "nRF52",
	Why: "the emulator for the nRF52 boards, carrying the SEVONPEND fix without " +
		"which the firmware sleeps for ever with its wake condition already true, " +
		"and the GPIO fix without which a Bluetooth companion boots into its " +
		"rescue console, and the wake-up fix without which its Bluetooth " +
		"restarts it after a few minutes, and the reset fix without which its " +
		"bootloader sometimes stops before an update can begin",
	Terms: renodeTerms,
	Assets: map[string]toolAsset{
		"linux/amd64": {
			URL:    renodeBase + "renode-1.16.1.linux-portable-meshbench.tar.gz",
			SHA256: "363fb334363cfeb744711e797e1552d5e016d70299e9b48ceaf0b6c12500bb24",
			Bytes:  62357740, Kind: tarGzip, Magic: elfAMD64,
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
			SHA256: "fb578612087b03348f1a7d3de2e88b8d0af6174aba48c8fc79c1d2db8a196251",
			Bytes:  56569133, Kind: tarGzip, Magic: machARM64,
			Root: "Renode.app", Binary: "Renode.app/Contents/MacOS/renode",
		},
		// The one zip in the catalogue. Renode publishes its Windows build that
		// way, which is the second of the three things that used to make a
		// Windows fetch impossible.
		"windows/amd64": {
			URL:    renodeBase + "meshbench-renode-1.16.1.windows-portable.zip",
			SHA256: "97b25b54bd3ba16229ef40bb73f820b22b220aebfdb357fe34963408370f056b",
			Bytes:  104737062, Kind: zipArchive, Magic: peAMD64,
			Root: "renode_1.16.1-portable", Binary: "renode_1.16.1-portable/renode.exe",
		},
	},
	Unsupported: map[string]string{
		"darwin/amd64": "no macOS Intel package is published",
	},
}}

// linuxVMRelease is the image a program built for a Linux board runs in on a
// computer that cannot run it directly. Assembled here from published parts
// (see linuxvmimage.go), so its asset is the same on every platform: what
// differs is only whether this computer needs it.
var linuxVMRelease = toolRelease{
	Name:    "linux-vm",
	Version: "ubuntu-26.04",
	MCU:     LinuxVMNeed,
	Why: "a small Linux for the virtual machine a build for a Linux board runs in " +
		"on Windows and macOS: Ubuntu's kernel and C runtime, and the chip model's " +
		"Linux host, put together on this computer",
	Terms: linuxVMTerms,
	Assets: map[string]toolAsset{
		"windows/amd64": linuxVMAsset,
		"darwin/arm64":  linuxVMAsset,
		// Offered on Linux too, where nothing needs it, so the VM can be
		// tried on the machine it is developed on.
		"linux/amd64": linuxVMAsset,
	},
	Unsupported: map[string]string{
		"darwin/amd64": "no x86_64 emulator is published for Intel Macs",
	},
}

// LinuxVMNeed is what a node needing the Linux VM is counted under, in place
// of a microcontroller: ToolsFor(LinuxVMNeed) is what such a node cannot
// start without.
const LinuxVMNeed = "linux-vm"

var linuxVMAsset = toolAsset{
	Bytes: linuxVMBytes(), Kind: assembled, Root: "linux-vm",
	Binary: "linux-vm/initramfs.gz",
}

// qemuX86Release is the emulator the Linux VM runs in.
var qemuX86Release = toolRelease{
	Name:    "qemu-system-x86_64",
	Version: "v9.2.2-meshbench-sx1262-32",
	MCU:     LinuxVMNeed,
	Why: "the emulator the Linux VM runs in, our QEMU fork's x86_64 build; on " +
		"Windows it uses the Windows hypervisor where it is turned on",
	Terms: qemuTerms,
	Assets: map[string]toolAsset{
		"windows/amd64": {
			URL:    qemuX86Base + "qemu-x86_64-softmmu-v9.2.2_meshbench_sx1262_32-x86_64-w64-mingw32.tar.xz",
			SHA256: "d1c13cf13ce736fe024d0d367a041f4b0e999f63bf59dca7caa215b5ff1f366d",
			Bytes:  19303880, Kind: tarXZ, Magic: peAMD64, Into: "qemu-x86_64",
			Root: "qemu-x86_64", Binary: "qemu-x86_64/qemu/bin/qemu-system-x86_64.exe",
		},
		"darwin/arm64": {
			URL:    qemuX86Base + "qemu-x86_64-softmmu-v9.2.2_meshbench_sx1262_32-aarch64-apple-darwin.tar.xz",
			SHA256: "0152c67f74ac12ce0218556d34451d6f30d0fa90b54f4ba9894380b1fad459e4",
			Bytes:  4682756, Kind: tarXZ, Magic: machARM64, Into: "qemu-x86_64",
			Root: "qemu-x86_64", Binary: "qemu-x86_64/qemu/bin/qemu-system-x86_64",
		},
	},
	Unsupported: map[string]string{
		"linux/amd64": "A Linux computer runs a build for a Linux board directly, " +
			"so nothing is needed",
		"darwin/amd64": "no x86_64 emulator is published for Intel Macs",
	},
}

func init() { toolReleases = append(toolReleases, qemuX86Release, linuxVMRelease, zigRelease) }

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
	linuxVMTerms = "Put together on this computer from Ubuntu 26.04's own packages, " +
		"fetched from Ubuntu's archive: the Linux kernel (GPL-2.0), the GNU C " +
		"library (LGPL-2.1) and GCC's runtime libraries (GPL-3.0 with the runtime " +
		"exception), whose sources Ubuntu publishes beside them; with " +
		"virtual-sx1262's preload library (MIT) and MeshBench's own guest agent " +
		"(GPL-3.0-or-later). It runs inside QEMU, as a separate process."
	renodeTerms = "Renode is MIT, from Antmicro, and this is the meshbench branch " +
		"of MeshBench/renode, which is public. The portable package carries a .NET " +
		"runtime (MIT, Microsoft) and renode-infrastructure (MIT, with LGPL parts) " +
		"inside it. Run as a separate process, never linked into MeshBench."
)

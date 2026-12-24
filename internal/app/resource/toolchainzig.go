package resource

import "github.com/MeshBench/meshbench/internal/firmware"

// SourceBuildNeed is what a build from source is counted under: ToolsFor
// (SourceBuildNeed) is what a branch cannot be built without. No node needs it.
const SourceBuildNeed = "source build"

const zigVersion, zigBase = "0.17.1", "https://ziglang.org/download/0.17.1/"

func zigAsset(platform, ext, sha string, bytes int64, kind archiveKind, magic execFormat) toolAsset {
	name, exe := "zig-"+platform+"-"+zigVersion, "zig"
	if kind == zipArchive {
		exe += ".exe"
	}
	return toolAsset{URL: zigBase + name + ext, SHA256: sha, Bytes: bytes, Kind: kind, Magic: magic,
		Into: firmware.BuildToolsDir, Root: firmware.BuildToolsDir,
		Binary: firmware.BuildToolsDir + "/" + name + "/" + exe}
}

// zigRelease is the compiler a branch or pull request is built with, as its
// own project publishes it. One download with every header and library in it,
// so nothing else has to be installed.
var zigRelease = toolRelease{
	Name:    "zig",
	Version: zigVersion,
	MCU:     SourceBuildNeed,
	Why: "builds a MeshCore branch or pull request into something a node here can " +
		"run; needed for that and nothing else, and fetched by the first build. " +
		"It takes about 400 MB unpacked",
	Terms: zigTerms,
	Assets: map[string]toolAsset{
		"linux/amd64": zigAsset("x86_64-linux", ".tar.xz",
			"3581863e3cbcfd0fce0efc682ce7e9e93da96668a977791d356a26d2a7e9b17a", 57411036, tarXZ, elfAMD64),
		"linux/arm64": zigAsset("aarch64-linux", ".tar.xz",
			"a1546d5646eb184437918d6635ca6b762a0e889eac09cef720ee7a1ed3fe7795", 52977364, tarXZ, elfARM64),
		"darwin/arm64": zigAsset("aarch64-macos", ".tar.xz",
			"75f1bc7a1e9852f17ec9a0c1895f767c4ec56d46bc8a834920eece1d0359dd8d", 54001240, tarXZ, machARM64),
		"windows/amd64": zigAsset("x86_64-windows", ".zip",
			"b03f477a1943673e02aca0f570e8030dffd536ce1f45cbc4d3326ec31159562e", 100343666, zipArchive, peAMD64),
	},
}

const zigTerms = "Zig is MIT, from the Zig Software Foundation, and is downloaded from " +
	"its own site. It carries LLVM and Clang (Apache-2.0 with LLVM exceptions) " +
	"and the headers and libraries of each system it builds for, under their " +
	"own licences. It is run as a separate process and is not linked into MeshBench."

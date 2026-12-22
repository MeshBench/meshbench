// What an emulated board needs from this machine, asked before it is started
// rather than found out by starting it.
//
// A boot that fails for a missing emulator says so at the point it gives up,
// which is after the radio model is running and among the lines of a start
// that was already under way. Everything needed to know it in advance is here:
// which boards are involved, which tool each of their MCUs needs, and whether
// the lookup a boot would do can find it.
package session

import (
	"fmt"
	"sort"

	"github.com/MeshBench/meshbench/internal/app/resource"
	"github.com/MeshBench/meshbench/internal/app/state"
	"github.com/MeshBench/meshbench/internal/firmware"
	hw "github.com/MeshBench/meshbench/internal/firmware/board"
	"github.com/MeshBench/meshbench/internal/firmware/emulated"
	"github.com/MeshBench/meshbench/internal/firmware/linuxvm"
	"github.com/MeshBench/meshbench/internal/world/scenario"
)

// EmulatorToolsNeeded counts the nodes here that cannot boot without each
// emulator tool, keyed by the tool's name.
//
// Exported because the resource page asks the same question to decide whether
// a missing tool is optional or blocking, and one loop answering it twice is
// two loops that come to disagree. Which tool a board needs is the catalogue's
// own MCU field rather than a list of board names kept anywhere.
func (s *Sim) EmulatorToolsNeeded() map[string]int {
	needed := map[string]int{}
	var installed []firmware.Installed
	for _, n := range s.Nodes() {
		if !n.Firmware.Emulated() {
			// A build for a Linux board needs no emulator where it runs as
			// it is, and the Linux VM's two parts where it cannot.
			if !linuxvm.Wanted() {
				continue
			}
			if installed == nil {
				installed = firmware.ListInstalled(firmware.DefaultCacheDir())
			}
			if isLinuxBuild(n, installed) {
				for _, name := range resource.ToolsFor(resource.LinuxVMNeed) {
					needed[name]++
				}
			}
			continue
		}
		for _, name := range boardTools(n.Firmware.Board) {
			needed[name]++
		}
	}
	return needed
}

// isLinuxBuild is whether a node runs a build marked as a program for a Linux
// board, found the way its console dialect is.
func isLinuxBuild(n scenario.Node, installed []firmware.Installed) bool {
	for _, in := range installed {
		if in.Board == n.Firmware.Board && in.Version == n.Firmware.Version &&
			sameRole(in.Role, string(n.Firmware.Role)) {
			return firmware.LoadBuildSettings(in.Path).Linux != nil
		}
	}
	return false
}

// boardTools is what one board's MCU has to have, and nothing where the board
// is unknown to this build.
func boardTools(board string) []string {
	b, err := hw.BoardByName(board)
	if err != nil {
		return nil
	}
	return resource.ToolsFor(b.MCU)
}

// boardToolCount is the same shape for one board about to be pinned, which is
// the other way an emulated node comes to be started.
func boardToolCount(board string) map[string]int {
	needed := map[string]int{}
	for _, name := range boardTools(board) {
		needed[name] = 1
	}
	return needed
}

// sayMissingEmulatorTools reports the tools a start is about to need and this
// machine has not got, and opens the page that can fetch them.
//
// Setup rather than a control of its own: that page already carries a Fetch on
// every toolchain row, with the size it will spend and the terms it arrives
// under, and a second button here would be a second place for the licence
// question to be got wrong. Opening it puts the row in front of somebody
// instead of leaving them to go looking for it.
func (s *Sim) sayMissingEmulatorTools(w *state.World, needed map[string]int) {
	missing := missingTools(needed)
	if len(missing) == 0 {
		return
	}
	for _, name := range missing {
		w.Say(fmt.Sprintf("%s is not on this machine, and %s. Resources "+
			"has the download and what it will cost; resource.fetch does the "+
			"same from a script", name, nodesBlocked(needed[name])))
	}
	if s.ui != nil {
		// Best effort: a session with no window says the lines above and
		// nothing else, which is all a script wanted anyway.
		_ = s.ui.OpenPanel("Setup", "")
	}
}

// missingTools is which of the needed tools this machine has not got, sorted.
func missingTools(needed map[string]int) []string {
	var missing []string
	for name := range needed {
		if _, err := emulated.FindTool(name); err != nil {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	return missing
}

// outdatedTools is which of the needed tools are here as an older download than
// this build expects, sorted. A run starts on them all the same.
func outdatedTools(needed map[string]int) []string {
	var old []string
	have := &resource.Toolchain{Dir: emulated.ToolsDir(), Find: emulated.FindTool}
	for _, name := range have.Outdated() {
		if needed[name] > 0 {
			old = append(old, name)
		}
	}
	sort.Strings(old)
	return old
}

// nodesBlocked says how much of this is stuck, in the singular where it is one
// node, because "1 node(s)" reads as a message nobody finished writing.
func nodesBlocked(n int) string {
	if n == 1 {
		return "a node here cannot boot without it"
	}
	return fmt.Sprintf("%d nodes here cannot boot without it", n)
}

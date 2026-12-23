package resources

import (
	"runtime"
	"testing"

	"github.com/MeshBench/meshbench/internal/firmware/linuxvm"
)

// This machine marked the Linux VM's emulator as trouble on Linux, where
// nothing uses it.
func TestTheLinuxMachineIsOnlyListedWhereItIsUsed(t *testing.T) {
	t.Setenv(linuxvm.EnvForce, "")
	for _, name := range []string{"linux-vm", "qemu-system-x86_64"} {
		if got, want := neededHere(name), runtime.GOOS != "linux"; got != want {
			t.Errorf("neededHere(%s) = %v on %s", name, got, runtime.GOOS)
		}
	}
	if !neededHere("renode") {
		t.Error("an emulator every computer can use was left out")
	}
}

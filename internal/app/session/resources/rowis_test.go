package resources

import (
	"testing"

	"github.com/MeshBench/meshbench/internal/app/resource"
)

// s140 is two rows. A fetch, licence or removal of 7.x went to 6.1.1, the
// first row with the name, so "Do it" on the 7.x row finished at once having
// fetched nothing, and removing 7.x would have taken 6.1.1 away.
func TestARowIsFoundByItsVersion(t *testing.T) {
	old := resource.Row{Name: "s140", Version: "6.1.1"}
	v7 := resource.Row{Name: "s140", Version: "7.x"}
	if rowIs(old, "s140", "7.x") {
		t.Error("a request for 7.x matched 6.1.1")
	}
	if !rowIs(v7, "s140", "7.x") {
		t.Error("a request for 7.x did not match 7.x")
	}
	if !rowIs(old, "s140", "") {
		t.Error("a request naming no version no longer matches by name")
	}
	if !rowIs(resource.Row{Name: "qemu"}, "qemu", "9.2.2") {
		t.Error("a row with no version of its own refused a request naming one")
	}
}

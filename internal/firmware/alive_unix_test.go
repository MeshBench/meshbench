//go:build !windows

package firmware

import (
	"os/exec"
	"strconv"
	"strings"
)

// alive asks ps, which also tells a zombie from a process.
func alive(pid int) bool {
	out, err := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	s := strings.TrimSpace(string(out))
	return err == nil && s != "" && !strings.HasPrefix(s, "Z")
}

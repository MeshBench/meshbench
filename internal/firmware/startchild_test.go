package firmware

import (
	"bufio"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

// A parent that is killed outright has no chance to tidy up, and what it
// started has to go with it all the same. The test starts itself as that
// parent, which starts itself again as the child.
func TestAChildGoesWhenItsParentIsKilled(t *testing.T) {
	switch os.Getenv("MB_TEST_CHILD") {
	case "parent":
		c := exec.Command(os.Args[0], "-test.run", t.Name())
		c.Env = append(os.Environ(), "MB_TEST_CHILD=child")
		if err := StartChild(c); err != nil {
			t.Fatal(err)
		}
		_, _ = os.Stdout.WriteString("child " + strconv.Itoa(c.Process.Pid) + "\n")
		time.Sleep(time.Minute)
		return
	case "child":
		time.Sleep(time.Minute)
		return
	}
	parent := exec.Command(os.Args[0], "-test.run", t.Name())
	parent.Env = append(os.Environ(), "MB_TEST_CHILD=parent")
	out, err := parent.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := parent.Start(); err != nil {
		t.Fatal(err)
	}
	line, _ := bufio.NewReader(out).ReadString('\n')
	pid, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "child ")))
	if err != nil {
		t.Fatalf("the parent said %q", line)
	}
	if !alive(pid) {
		t.Fatal("the child was not running to begin with")
	}
	_ = parent.Process.Kill()
	_ = parent.Wait()
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if !alive(pid) {
			return
		}
	}
	if p, err := os.FindProcess(pid); err == nil {
		_ = p.Kill()
	}
	t.Error("the child is still running ten seconds after its parent was killed")
}

package session

import (
	"strings"
	"testing"
)

func TestANativeNodeIsAttachedToWithTheDebuggerTheSystemHas(t *testing.T) {
	const path = "/Users/a person/fw/meshcore-simple_repeater"
	mac, mi, permit := nativeDebugger("darwin", 42, path)
	if mac != "lldb -p 42" || mi != "lldb" || !strings.Contains(permit, "Xcode") {
		t.Errorf("a Mac was handed %q (%s): %s", mac, mi, permit)
	}
	linux, mi, permit := nativeDebugger("linux", 42, path)
	if linux != `gdb -p 42 "`+path+`"` || mi != "gdb" || !strings.Contains(permit, "ptrace") {
		t.Errorf("Linux was handed %q (%s): %s", linux, mi, permit)
	}
	if _, _, permit := nativeDebugger("windows", 42, path); strings.Contains(permit, "ptrace") {
		t.Errorf("Windows was told about ptrace: %s", permit)
	}
}

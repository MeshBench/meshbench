package resource

import "testing"

// Leaving out another system's files must not leave out this one's: a header
// missing from a computer nobody here has fails only there.
func TestTheCompilerKeepsWhatEachSystemBuildsWith(t *testing.T) {
	kept := map[string][]string{
		"linux": {"lib/libc/include/generic-glibc/stdio.h", "lib/libc/include/x86_64-linux-gnu/bits/a.h",
			"lib/libc/include/x86-linux-any/asm/a.h", "lib/libc/include/aarch64-linux-gnu/bits/a.h", "lib/libc/glibc/abilists"},
		"windows": {"lib/libc/include/any-windows-any/winsock2.h", "lib/libc/mingw/crt/a.c"},
		"darwin":  {"lib/libc/include/any-darwin-any/stdio.h", "lib/libc/darwin/libSystem.tbd"},
	}
	every := []string{"zig", "zig.exe", "lib/std/std.zig", "lib/include/stddef.h", "lib/libcxx/include/vector", "lib/libc/include/", "lib/libc/", "LICENSE"}
	for goos := range kept {
		skip := forAnotherSystem(goos)
		for owner, files := range kept {
			for _, f := range files {
				if got := skip("zig-1/" + f); got != (owner != goos) {
					t.Errorf("on %s, %s left out: %v", goos, f, got)
				}
			}
		}
		for _, f := range every {
			if skip("zig-1/" + f) {
				t.Errorf("on %s, %s was left out", goos, f)
			}
		}
		if !skip("zig-1/lib/libc/include/s390x-linux-musl/bits/a.h") || !skip("zig-1/lib/libc/musl/src/a.c") {
			t.Errorf("on %s, files for other computers were kept", goos)
		}
	}
}

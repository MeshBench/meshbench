package firewall

import (
	"reflect"
	"strings"
	"testing"
)

const exe = `C:\Program Files\MeshBench\meshbench.exe`

func expand(s string) string { return strings.ReplaceAll(s, "%ProgramFiles%", `C:\Program Files`) }

func TestReadingWhatWindowsKeeps(t *testing.T) {
	const block = `v2.33|Action=Block|Active=TRUE|Dir=In|Protocol=6|Profile=Public|App=C:\program files\meshbench\meshbench.exe|Name=meshbench|`
	const allow = `v2.33|Action=Allow|Active=TRUE|Dir=In|App=%ProgramFiles%\MeshBench\meshbench.exe|Name=MeshBench|`
	for _, c := range []struct {
		name             string
		rules            []string
		allowed, blocked []string
	}{
		{"never asked", nil, []string{}, []string{}},
		{"Cancel was pressed", []string{block}, []string{}, []string{"public"}},
		{"allowed everywhere", []string{allow}, []string{"domain", "private", "public"}, []string{}},
		{"a block wins", []string{allow, block}, []string{"domain", "private"}, []string{"public"}},
		{"another program's", []string{strings.ReplaceAll(block, "meshbench.exe", "other.exe")}, []string{}, []string{}},
		{"switched off", []string{strings.Replace(block, "Active=TRUE", "Active=FALSE", 1)}, []string{}, []string{}},
		{"going out", []string{strings.Replace(block, "Dir=In", "Dir=Out", 1)}, []string{}, []string{}},
	} {
		got := readRules(c.rules, exe, expand)
		if !reflect.DeepEqual(got.Allowed, c.allowed) || !reflect.DeepEqual(got.Blocked, c.blocked) {
			t.Errorf("%s: allowed %v blocked %v, want %v and %v", c.name, got.Allowed, got.Blocked, c.allowed, c.blocked)
		}
	}
}

func TestAPathWithAQuoteStaysOnePath(t *testing.T) {
	if s := allowScript(`C:\Users\O'Neil\mb.exe`); strings.Count(s, `'C:\Users\O''Neil\mb.exe'`) != 2 {
		t.Fatalf("the path is not quoted for PowerShell: %s", s)
	}
}

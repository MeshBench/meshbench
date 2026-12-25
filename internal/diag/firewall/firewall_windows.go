package firewall

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const rulesKey = `SYSTEM\CurrentControlSet\Services\SharedAccess\Parameters\FirewallPolicy\FirewallRules`

// Read looks at the rules Windows keeps, which anybody may read.
func Read() State {
	none := State{Allowed: []string{}, Blocked: []string{}}
	exe, err := os.Executable()
	if err != nil {
		return none
	}
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, rulesKey, registry.QUERY_VALUE)
	if err != nil {
		return none
	}
	defer func() { _ = k.Close() }()
	names, err := k.ReadValueNames(-1)
	if err != nil {
		return none
	}
	rules := make([]string, 0, len(names))
	for _, n := range names {
		if v, _, err := k.GetStringValue(n); err == nil {
			rules = append(rules, v)
		}
	}
	return readRules(rules, exe, func(s string) string {
		if e, err := registry.ExpandString(s); err == nil {
			return e
		}
		return s
	})
}

// Allow asks for an administrator's permission and changes the rules. It
// returns once the question is answered; the rules follow a moment later.
func Allow() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	root, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	shell, _ := windows.UTF16PtrFromString(filepath.Join(root, `WindowsPowerShell\v1.0\powershell.exe`))
	args, err := windows.UTF16PtrFromString(`-NoProfile -NonInteractive -Command "` + allowScript(exe) + `"`)
	if err != nil {
		return err
	}
	err = windows.ShellExecute(0, verb, shell, args, nil, windows.SW_HIDE)
	if errors.Is(err, windows.ERROR_CANCELLED) {
		return errors.New("Windows was told no, so nothing changed") //nolint:staticcheck // a sentence shown as it is, and Windows is a name
	}
	if err != nil {
		return fmt.Errorf("asking Windows for permission: %w", err)
	}
	return nil
}

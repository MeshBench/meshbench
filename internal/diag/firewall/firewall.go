// Package firewall says whether this computer's firewall lets other devices
// reach this program, and asks the system to let them.
//
// Windows asks once, the first time a program listens. Pressing Cancel there
// keeps a rule that blocks it for good, and nothing says so afterwards: a
// phone that is given the right address never connects.
package firewall

import "strings"

// State is what the firewall does with a device calling this program.
type State struct {
	// Asks is whether this system's firewall decides program by program, and
	// so whether the rest means anything.
	Asks bool `json:"asks"`
	// Allowed and Blocked are the kinds of network a rule names, as the
	// system names them: domain, private, public.
	Allowed []string `json:"allowed"`
	Blocked []string `json:"blocked"`
}

var profiles = []string{"domain", "private", "public"}

// readRules works out the state from the rules Windows keeps, each a line of
// Key=Value fields between bars. expand resolves %ProgramFiles% and its like.
func readRules(rules []string, exe string, expand func(string) string) State {
	allowed, blocked := map[string]bool{}, map[string]bool{}
	for _, r := range rules {
		app, action, on := "", "", map[string]bool{}
		live, in := false, false
		for _, f := range strings.Split(r, "|") {
			k, v, _ := strings.Cut(f, "=")
			switch k {
			case "App":
				app = expand(v)
			case "Action":
				action = v
			case "Active":
				live = strings.EqualFold(v, "TRUE")
			case "Dir":
				in = v == "In"
			case "Profile":
				on[strings.ToLower(v)] = true
			}
		}
		if !live || !in || !strings.EqualFold(app, exe) {
			continue
		}
		into := allowed
		if action == "Block" {
			into = blocked
		}
		for _, p := range profiles {
			if len(on) == 0 || on[p] {
				into[p] = true
			}
		}
	}
	st := State{Asks: true, Allowed: []string{}, Blocked: []string{}}
	for _, p := range profiles {
		// A rule that blocks wins over one that allows, as it does in Windows.
		if blocked[p] {
			st.Blocked = append(st.Blocked, p)
		} else if allowed[p] {
			st.Allowed = append(st.Allowed, p)
		}
	}
	return st
}

// allowScript takes away every rule this program has and puts one in their
// place that lets devices in. The path is quoted for PowerShell, where a
// quote inside quotes is written twice.
func allowScript(exe string) string {
	q := "'" + strings.ReplaceAll(exe, "'", "''") + "'"
	return "Get-NetFirewallApplicationFilter -Program " + q + " -ErrorAction SilentlyContinue | Get-NetFirewallRule | " +
		"Where-Object Direction -eq Inbound | Remove-NetFirewallRule; " +
		"New-NetFirewallRule -DisplayName MeshBench -Direction Inbound -Action Allow -Profile Any -Program " + q
}

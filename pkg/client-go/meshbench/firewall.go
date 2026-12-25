package meshbench

import "context"

// FirewallState is whether this computer's firewall lets other devices reach
// the workbench. Asks is false where the firewall does not decide program by
// program, and the lists then say nothing.
type FirewallState struct {
	Asks    bool     `json:"asks"`
	Allowed []string `json:"allowed"`
	Blocked []string `json:"blocked"`
}

// Firewall reads what the firewall does with a device calling the workbench.
func (w *Workbench) Firewall(ctx context.Context) (FirewallState, error) {
	var st FirewallState
	return st, w.CallInto(ctx, "firewall.state", nil, &st)
}

// AllowFirewall has Windows ask to let other devices reach the workbench. It
// answers before the question does: read Firewall for what came of it.
func (w *Workbench) AllowFirewall(ctx context.Context) error {
	return w.CallInto(ctx, "firewall.allow", nil, nil)
}

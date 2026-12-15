package tenken

import (
	"go.peakoss.com/tenken/internal/rules"
)

// PolicyRules is the chain of rules that [Policies] starts.
type PolicyRules struct{ PackageRules }

// Policies starts a chain of rules about the policies in the packages under
// policies.
func Policies() PolicyRules { return PolicyRules{part("policies", "./policies/...")} }

// OnlyAbilities adds policies/only-abilities: every exported function of
// policies returns an auth.Ability or an auth.GuestAbility, which is what
// auth.Authorize and auth.Can check.
func (p PolicyRules) OnlyAbilities() PolicyRules {
	return PolicyRules{p.add(rules.PoliciesOnlyAbilities())}
}

// NoUpwardImports adds policies/no-upward-imports: the policies import none
// of the packages that use them, such as handlers and actions, and none of
// the HTTP packages of the framework.
func (p PolicyRules) NoUpwardImports() PolicyRules {
	return PolicyRules{p.add(rules.PoliciesNoUpwardImports())}
}

// All adds every built-in rule of the chain.
func (p PolicyRules) All() PolicyRules {
	return PolicyRules{p.with(Policies().OnlyAbilities().NoUpwardImports().rules...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (p PolicyRules) Hint(hint string) PolicyRules {
	return PolicyRules{p.hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (p PolicyRules) Except(patterns ...string) PolicyRules {
	return PolicyRules{p.except(patterns)}
}

// EventRules is the chain of rules that [Events] starts.
type EventRules struct{ PackageRules }

// Events starts a chain of rules about the events in the packages under events.
func Events() EventRules { return EventRules{part("events", "./events/...")} }

// NoUpwardImports adds events/no-upward-imports: the events import none of
// the packages that dispatch them or react to them and none of the HTTP
// packages of the framework.
func (e EventRules) NoUpwardImports() EventRules {
	return EventRules{e.add(rules.EventsNoUpwardImports())}
}

// All adds every built-in rule of the chain.
func (e EventRules) All() EventRules {
	return EventRules{e.with(Events().NoUpwardImports().rules...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (e EventRules) Hint(hint string) EventRules {
	return EventRules{e.hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (e EventRules) Except(patterns ...string) EventRules {
	return EventRules{e.except(patterns)}
}

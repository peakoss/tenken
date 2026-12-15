package tenken

import (
	"go.peakoss.com/tenken/internal/rules"
)

// ActionRules is the chain of rules that [Actions] starts.
type ActionRules struct{ PackageRules }

// Actions starts a chain of rules about the actions: the exported functions
// of the actions package, which hold every change of state.
func Actions() ActionRules { return ActionRules{part("actions", "./actions/...")} }

// OnlyFunctions adds actions/only-functions: an action is a function, so
// actions has no type with a method that does the work of an action, one that
// takes a context or a request first, or is called Handle, Execute, Run or
// the like.
func (a ActionRules) OnlyFunctions() ActionRules {
	return ActionRules{a.add(rules.ActionsOnlyFunctions())}
}

// All adds every built-in rule of the chain.
func (a ActionRules) All() ActionRules {
	all := Actions().OnlyFunctions()

	return ActionRules{a.with(all.rules...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (a ActionRules) Hint(hint string) ActionRules {
	return ActionRules{a.hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (a ActionRules) Except(patterns ...string) ActionRules {
	return ActionRules{a.except(patterns)}
}

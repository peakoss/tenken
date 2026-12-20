package laravel

import (
	"go.peakoss.com/tenken"
	"go.peakoss.com/tenken/internal/laravelrules"
)

// ActionRules is the chain of rules that [Actions] starts.
type ActionRules struct{ tenken.PackageRules }

// Actions starts a chain of rules about the actions: the exported functions
// of the actions package, which hold every change of state. They hold for the
// packages below actions too, in an application that leaves out
// [ActionRules.NoSubpackages].
func Actions() ActionRules { return ActionRules{part("actions", "./actions/...")} }

// OnlyFunctions adds actions/only-functions: an action is a function, so
// actions has no type with a method that does the work of an action, one that
// takes a context or a request first, or is called Handle, Execute, Run or
// the like.
func (a ActionRules) OnlyFunctions() ActionRules {
	return ActionRules{addPart(a.PackageRules, laravelrules.ActionsOnlyFunctions())}
}

// NoSubpackages adds actions/no-subpackages: actions is one flat package, with
// a file for each part of the application, such as actions/posts.go. A package
// below it, such as actions/posts, has the name of the handlers/posts that
// calls it, so one of the two imports needs an alias.
func (a ActionRules) NoSubpackages() ActionRules {
	return ActionRules{addPart(a.PackageRules, laravelrules.ActionsNoSubpackages())}
}

// NoMissingContext adds actions/no-missing-context: every action takes a
// context.Context as its first parameter, which carries the request, its
// transaction and its deadline.
func (a ActionRules) NoMissingContext() ActionRules {
	return ActionRules{addPart(a.PackageRules, laravelrules.ActionsNoMissingContext())}
}

// NoMissingError adds actions/no-missing-error: every action returns an error
// as its last result, so the caller learns that nothing changed.
func (a ActionRules) NoMissingError() ActionRules {
	return ActionRules{addPart(a.PackageRules, laravelrules.ActionsNoMissingError())}
}

// NoHTTP adds actions/no-http: the actions import no handlers, routes or
// bootstrap and none of the HTTP packages of the framework, so a job or a
// command calls an action the way a handler does.
func (a ActionRules) NoHTTP() ActionRules {
	return ActionRules{addPart(a.PackageRules, laravelrules.ActionsNoHTTP())}
}

// NoPartialWrites adds actions/no-partial-writes: an action that writes to
// the database more than once, or in a loop, runs the writes in
// db.Transaction. Without one, an error after the first write keeps half the
// change.
func (a ActionRules) NoPartialWrites() ActionRules {
	return ActionRules{addPart(a.PackageRules, laravelrules.ActionsNoPartialWrites())}
}

// All adds every built-in rule of the chain.
func (a ActionRules) All() ActionRules {
	all := Actions().OnlyFunctions().NoSubpackages().NoMissingContext().NoMissingError().NoHTTP().NoPartialWrites()

	return ActionRules{withPart(a.PackageRules, all.Rules()...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (a ActionRules) Hint(hint string) ActionRules {
	return ActionRules{a.PackageRules.Hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (a ActionRules) Except(patterns ...string) ActionRules {
	return ActionRules{a.PackageRules.Except(patterns...)}
}

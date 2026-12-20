package tenken

import (
	"cmp"
	"slices"

	"go.peakoss.com/tenken/internal/check"
	"go.peakoss.com/tenken/internal/rules"
)

// PackageRules is the chain of rules that [Package] starts.
type PackageRules struct {
	chain

	patterns []string
	part     string
}

// Package starts a chain of rules about the packages that the patterns match,
// such as "./billing" or "./handlers/...". Every method reads on from the
// packages, as in
//
//	tenken.Package("./billing/...").NoImportsOf("./handlers/...")
//	tenken.Package("./events").OnlyImports("time")
//
// A rule is named for the patterns and what it bans, such as
// billing/no-imports-of/handlers, or events,jobs/only-imports for "./events"
// and "./jobs".
//
// The chain of a part has the same rules for the packages of the part, so
// laravel.Events().OnlyImports("time") is the second rule above, and
// App().NoImportsOf("./billing/...") is the rule for every package.
func Package(patterns ...string) PackageRules {
	return PackageRules{patterns: patterns}
}

// part returns the rules about a part of the application, named for the part:
// migrations for ./database/migrations.
func part(name, pattern string) PackageRules {
	return PackageRules{patterns: []string{pattern}, part: name}
}

// NoCallsTo adds a rule that the packages call none of the functions and
// methods, written as their import path and name: "fmt.Println",
// "net/http.Request.FormValue" or the builtin "panic". A name that is not a
// function fails the rule, [PackageRules.NoUsesOf] denies those.
func (p PackageRules) NoCallsTo(functions ...string) PackageRules {
	rule := rules.NoCallsTo(p.denial("no-calls-to", functions), functions...)
	rule.Scope = p.patterns

	return p.scoped(rule)
}

// NoUsesOf adds a rule that the packages use none of the types, variables,
// constants and functions, written as their import path and name:
// "database/sql.DB", "net/http.DefaultClient" or the builtin "uint64".
func (p PackageRules) NoUsesOf(names ...string) PackageRules {
	rule := rules.NoUsesOf(p.denial("no-uses-of", names), "%s should not be used", names...)
	rule.Scope = p.patterns

	return p.scoped(rule)
}

// NoImportsOf adds a rule that the packages import none of the packages, such
// as "./billing/..." or "github.com/stripe/stripe-go/...".
func (p PackageRules) NoImportsOf(paths ...string) PackageRules {
	rule := rules.NoImportsOf(p.name("no-imports-of/"+check.PatternName(paths)), p.patterns, paths...)
	rule.Problems = check.PatternProblems(paths, true)

	return p.scoped(rule)
}

// OnlyImports adds a rule that the packages import the standard library and
// the given packages alone.
func (p PackageRules) OnlyImports(paths ...string) PackageRules {
	return p.scoped(rules.OnlyImports(p.name("only-imports"), p.patterns, paths...), check.PatternProblems(paths, true)...)
}

// OnlyImportedBy adds a rule that only the importers, and the packages
// themselves, import the packages.
func (p PackageRules) OnlyImportedBy(importers ...string) PackageRules {
	rule := rules.OnlyImportedBy(p.name("only-imported-by"), p.patterns, "", slices.Concat(importers, p.patterns)...)

	return p.scoped(rule, check.PatternProblems(importers, false)...)
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (p PackageRules) Hint(hint string) PackageRules {
	return p.hint(hint)
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (p PackageRules) Except(patterns ...string) PackageRules {
	return p.except(patterns)
}

func (p PackageRules) add(added ...check.Rule) PackageRules {
	p.chain = p.chain.add(added...)

	return p
}

func (p PackageRules) with(added ...Rule) PackageRules {
	p.chain = p.chain.with(added...)

	return p
}

func (p PackageRules) hint(hint string) PackageRules {
	p.chain = p.chain.hint(hint)

	return p
}

func (p PackageRules) except(patterns []string) PackageRules {
	p.chain = p.chain.except(patterns)

	return p
}

func (p PackageRules) scoped(rule check.Rule, problems ...string) PackageRules {
	rule.Problems = slices.Concat(rule.Problems, check.PatternProblems(p.patterns, false), problems)

	return p.add(rule)
}

func (p PackageRules) name(ban string) string {
	return cmp.Or(p.part, check.ScopeName(p.patterns)) + "/" + ban
}

func (p PackageRules) denial(ban string, names []string) string {
	name := p.name(ban)
	if len(names) > 0 {
		name += "/" + check.ParseSymbol(names[0]).String()
	}

	return name
}

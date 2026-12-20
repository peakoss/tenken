// Package laravel holds the rules of Tenken for Laravel Go applications, which
// run as a test like every rule:
//
//	func TestArch(t *testing.T) {
//		tenken.Test(t, laravel.Strict())
//	}
//
// [Essentials], [Security], [Strict] and [ActionPattern] are the presets.
// They hold the rules of the presets of package tenken of the same name, and a
// chain such as Handlers().NoUnauthorizedChanges().NoMassAssignment() adds
// rules one by one.
//
// Every rule is described in
// https://github.com/peakoss/tenken/blob/main/docs/rules.md.
package laravel

import (
	"slices"

	"go.peakoss.com/tenken"
	"go.peakoss.com/tenken/internal/check"
	"go.peakoss.com/tenken/internal/hooks"
)

// tenkenHooks build what only package tenken can.
var tenkenHooks = hooks.Get[tenken.Rule, tenken.PackageRules]()

// part starts the chain of rules about a part of the application, named for
// the part: migrations for ./database/migrations.
func part(name, pattern string) tenken.PackageRules {
	return tenkenHooks.Part(name, pattern)
}

// addPart adds built-in rules to the chain of a part.
func addPart(p tenken.PackageRules, rules ...check.Rule) tenken.PackageRules {
	return withPart(p, builtins(rules)...)
}

// withPart adds rules to the chain of a part.
func withPart(p tenken.PackageRules, rules ...tenken.Rule) tenken.PackageRules {
	return tenkenHooks.With(p, rules...)
}

// builtins returns the built-in rules as rules of package tenken.
func builtins(rules []check.Rule) []tenken.Rule {
	built := make([]tenken.Rule, len(rules))
	for i := range rules {
		built[i] = tenkenHooks.Rule(rules[i])
	}

	return built
}

// chain is the list of rules of a chain such as Database().NoUnknownTables(),
// about something other than the packages of a part. last is where the rules
// that the most recent method added start, so that Except and Hint change
// those alone.
type chain struct {
	rules []tenken.Rule
	last  int
}

// Rules returns the rules of the chain, which makes the chain a tenken.Set.
func (c chain) Rules() []tenken.Rule {
	return slices.Clone(c.rules)
}

func (c chain) add(rules ...check.Rule) chain {
	return c.with(builtins(rules)...)
}

func (c chain) with(rules ...tenken.Rule) chain {
	return chain{rules: slices.Concat(c.rules, rules), last: len(c.rules)}
}

func (c chain) changeLast(change func(rule tenken.Rule) tenken.Rule) chain {
	rules := slices.Clone(c.rules)
	for i := c.last; i < len(rules); i++ {
		rules[i] = change(rules[i])
	}

	return chain{rules: rules, last: c.last}
}

func (c chain) except(patterns []string) chain {
	return c.changeLast(func(rule tenken.Rule) tenken.Rule { return rule.Except(patterns...) })
}

func (c chain) hint(hint string) chain {
	return c.changeLast(func(rule tenken.Rule) tenken.Rule { return rule.Hint(hint) })
}

// Package hooks lets package laravel reach what only package tenken can do:
// build a tenken.Rule from a built-in rule, and the chain of rules about a
// part of the application. Package tenken sets the hooks in an init function,
// the way the packages of the framework set theirs.
package hooks

import (
	"go.peakoss.com/tenken/internal/check"
)

// Hooks are what package tenken sets. R is tenken.Rule and P is
// tenken.PackageRules, which this package can't name, as package tenken
// imports it.
type Hooks[R, P any] struct {
	// Rule returns the built-in rule as a tenken.Rule.
	Rule func(rule check.Rule) R

	// Part returns the chain of rules about the part of the application that
	// the pattern matches, whose custom rules are named after the part, such
	// as migrations for ./database/migrations.
	Part func(name, pattern string) P

	// With adds rules to the chain of a part, so that Except and Hint after
	// it change those alone.
	With func(part P, rules ...R) P

	// Checks returns the rules as the application checks them.
	Checks func(rules []R) []check.Rule
}

var hooks any

// Set sets the hooks.
func Set[R, P any](h Hooks[R, P]) {
	hooks = h
}

// Get returns the hooks that package tenken set.
func Get[R, P any]() Hooks[R, P] {
	h, ok := hooks.(Hooks[R, P])
	if !ok {
		panic("tenken: package tenken set no hooks")
	}

	return h
}

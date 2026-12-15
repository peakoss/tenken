package tenken

import (
	"go.peakoss.com/tenken/internal/rules"
)

// InertiaRules is the chain of rules that [Inertia] starts.
type InertiaRules struct{ chain }

// Inertia starts a chain of rules about the Inertia pages that the application
// renders.
func Inertia() InertiaRules { return InertiaRules{} }

// NoUnknownPages adds inertia/no-unknown-pages: every page that inertia.Render,
// the Component method of a page type or route.Inertia names has a component in
// resources/js/pages, Posts/Index.tsx for "Posts/Index", as a .tsx, .jsx, .ts,
// .js, .vue or .svelte file. The name must match the file exactly, as it does
// on a Linux server.
func (i InertiaRules) NoUnknownPages() InertiaRules {
	return InertiaRules{i.add(rules.InertiaNoUnknownPages())}
}

// All adds every built-in rule of the chain.
func (i InertiaRules) All() InertiaRules {
	return InertiaRules{i.with(Inertia().NoUnknownPages().rules...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (i InertiaRules) Hint(hint string) InertiaRules {
	return InertiaRules{i.hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (i InertiaRules) Except(patterns ...string) InertiaRules {
	return InertiaRules{i.except(patterns)}
}

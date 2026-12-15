package tenken

import (
	"go.peakoss.com/tenken/internal/rules"
)

// HandlerRules is the chain of rules that [Handlers] starts.
type HandlerRules struct{ PackageRules }

// Handlers starts a chain of rules about the handlers in the packages under
// handlers.
func Handlers() HandlerRules { return HandlerRules{part("handlers", "./handlers/...")} }

// ResourceNames are the names an exported handler may have.
var ResourceNames = []string{"Index", "Create", "Store", "Show", "Edit", "Update", "Destroy"}

// OnlyResourceNames adds handlers/only-resource-names: every exported
// function under handlers has the signature func(*web.Request) *web.Response
// and one of the names, [ResourceNames] when none are given. An operation
// that fits none of the names gets a resource of its own: publishing a post is
// Store in handlers/publications.
func (h HandlerRules) OnlyResourceNames(names ...string) HandlerRules {
	if len(names) == 0 {
		names = ResourceNames
	}

	return HandlerRules{h.add(rules.HandlersOnlyResourceNames(names))}
}

// All adds every built-in rule of the chain.
func (h HandlerRules) All() HandlerRules {
	all := Handlers().OnlyResourceNames()

	return HandlerRules{h.with(all.rules...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (h HandlerRules) Hint(hint string) HandlerRules {
	return HandlerRules{h.hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (h HandlerRules) Except(patterns ...string) HandlerRules {
	return HandlerRules{h.except(patterns)}
}

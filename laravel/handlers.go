package laravel

import (
	"go.peakoss.com/tenken"
	"go.peakoss.com/tenken/internal/laravelrules"
)

// HandlerRules is the chain of rules that [Handlers] starts.
type HandlerRules struct{ tenken.PackageRules }

// Handlers starts a chain of rules about the handlers in the packages under
// handlers. The rules about what a handler does also hold for a handler that
// a route file declares or writes inline, and they follow the calls of a
// handler into the functions of the application it calls.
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

	return HandlerRules{addPart(h.PackageRules, laravelrules.HandlersOnlyResourceNames(names))}
}

// NoUnauthorizedChanges adds handlers/no-unauthorized-changes: a handler that
// calls an action, writes to the database or dispatches something calls
// auth.Authorize or auth.AuthorizeFor before, outside any branch, and uses
// the error it gets back. The authorization may also be in a function the
// handler calls, in the action before it changes anything, or in the
// Authorize method of the form the handler validates. An endpoint that anyone
// may call authorizes a policy that returns an auth.GuestAbility, so the
// decision is written down.
func (h HandlerRules) NoUnauthorizedChanges() HandlerRules {
	return HandlerRules{addPart(h.PackageRules, laravelrules.HandlersNoUnauthorizedChanges())}
}

// NoValidationBeforeAuthorization adds
// handlers/no-validation-before-authorization: a handler that authorizes does
// so before it validates or binds input, so a user who may not act gets the
// denial and learns nothing from the validation errors.
func (h HandlerRules) NoValidationBeforeAuthorization() HandlerRules {
	return HandlerRules{addPart(h.PackageRules, laravelrules.HandlersNoValidationBeforeAuthorization())}
}

// NoMassAssignment adds handlers/no-mass-assignment: no handler validates,
// binds or decodes the request into a model, or into a struct that embeds
// one. The framework fills every field that the request names, so a user
// could set any column, such as is_admin. A handler reads the request into a
// form that lists the fields a user may set.
func (h HandlerRules) NoMassAssignment() HandlerRules {
	return HandlerRules{addPart(h.PackageRules, laravelrules.HandlersNoMassAssignment())}
}

// NoMultipleActions adds handlers/no-multiple-actions: a handler calls at
// most one action, itself and in what it calls. Two steps that belong
// together are one action that calls the other.
func (h HandlerRules) NoMultipleActions() HandlerRules {
	return HandlerRules{addPart(h.PackageRules, laravelrules.HandlersNoMultipleActions())}
}

// NoSideEffects adds handlers/no-side-effects: no handler writes to the
// database or dispatches a job, an event, a mail, a notification, a text
// message or a broadcast. Its action does.
func (h HandlerRules) NoSideEffects() HandlerRules {
	return HandlerRules{addPart(h.PackageRules, laravelrules.HandlersNoSideEffects())}
}

// NoUnvalidatedInput adds handlers/no-unvalidated-input: a handler reads what
// a user sent through r.Validate and r.Query alone, into a form with a Rules
// method. FormValue and the other readers of the standard library, r.Bind,
// r.JSON, r.PeekBody and URL.Query validate nothing, and neither does a form
// without rules.
func (h HandlerRules) NoUnvalidatedInput() HandlerRules {
	return HandlerRules{addPart(h.PackageRules, laravelrules.HandlersNoUnvalidatedInput())}
}

// OnlyImportedByRoutes adds handlers/only-imported-by-routes: only routes,
// bootstrap and other handler packages import a handler package.
func (h HandlerRules) OnlyImportedByRoutes() HandlerRules {
	return HandlerRules{addPart(h.PackageRules, laravelrules.HandlersOnlyImportedByRoutes())}
}

// All adds every built-in rule of the chain.
func (h HandlerRules) All() HandlerRules {
	all := Handlers().OnlyResourceNames().NoUnauthorizedChanges().NoValidationBeforeAuthorization().NoMassAssignment().
		NoUnvalidatedInput().OnlyImportedByRoutes().NoMultipleActions().NoSideEffects()

	return HandlerRules{withPart(h.PackageRules, all.Rules()...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (h HandlerRules) Hint(hint string) HandlerRules {
	return HandlerRules{h.PackageRules.Hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (h HandlerRules) Except(patterns ...string) HandlerRules {
	return HandlerRules{h.PackageRules.Except(patterns...)}
}

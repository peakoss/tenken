package laravelrules

import (
	"go/types"
	"slices"
	"strings"

	"go.peakoss.com/tenken/internal/check"
	"go.peakoss.com/tenken/internal/rules"
)

// rawInputs are the calls and fields that read what a user sent without
// validating it.
var rawInputs = check.Symbols(map[string][]string{
	"net/http": {
		"Request.FormValue", "Request.PostFormValue", "Request.FormFile",
		"Request.ParseForm", "Request.ParseMultipartForm", "Request.MultipartReader",
		"Request.Form", "Request.PostForm", "Request.MultipartForm", "Request.Body",
	},
	"net/url": {"URL.Query"},
	webPath:   {"Request.Bind", "Request.BindInto", "Request.JSON", "Request.JSONInto", "Request.PeekBody"},
})

// HandlersOnlyResourceNames reports an exported function under handlers that
// has none of the names, or not the signature of a handler.
func HandlersOnlyResourceNames(names []string) check.Rule {
	return check.Rule{
		Name:  "handlers/only-resource-names",
		Scope: []string{handlersPattern},
		Check: func(pass *check.Pass) {
			for _, function := range check.ExportedFunctions(pass.Pkg) {
				switch {
				case !slices.Contains(names, function.Name()):
					pass.Reportf(function.Pos(), "exported func %s should be named one of: %s", function.Name(), strings.Join(names, ", "))
				case !isHandler(function.Signature()):
					pass.Reportf(function.Pos(), "func %s should have signature func(*web.Request) *web.Response", function.Name())
				}
			}
		},
	}
}

// HandlersNoUnauthorizedChanges reports a handler that changes something
// before it authorizes.
func HandlersNoUnauthorizedChanges() check.Rule {
	return handlerRule("handlers/no-unauthorized-changes", func(pass *check.Pass, handler handler) {
		for _, s := range handler.steps {
			if s.authorizes && s.discarded {
				pass.Reportf(s.at, "result of %s call not used", s.name)
			}
		}

		first := slices.IndexFunc(handler.steps, func(s step) bool { return s.action && !s.authorized || s.change })
		if first < 0 {
			return
		}
		act := handler.steps[first]

		before, after := handler.steps[:first], handler.steps[first+1:]
		switch {
		case slices.ContainsFunc(before, func(s step) bool { return s.authorizes && !s.conditional }):
		case slices.ContainsFunc(before, func(s step) bool { return s.authorizes }):
			pass.Reportf(act.at, "%s calls %s after an auth.Authorize that only runs in a branch", handler.name, act.name)
		case slices.ContainsFunc(after, func(s step) bool { return s.authorizes }):
			pass.Reportf(act.at, "%s calls %s before auth.Authorize", handler.name, act.name)
		default:
			pass.Reportf(act.at, "%s calls %s without calling auth.Authorize first", handler.name, act.name)
		}
	})
}

// HandlersNoValidationBeforeAuthorization reports a handler that validates
// input before it authorizes.
func HandlersNoValidationBeforeAuthorization() check.Rule {
	return handlerRule("handlers/no-validation-before-authorization", func(pass *check.Pass, handler handler) {
		authorized := slices.IndexFunc(handler.steps, func(s step) bool { return s.authorizes })
		if authorized < 0 {
			return
		}

		if read := slices.IndexFunc(handler.steps[:authorized], func(s step) bool { return s.input }); read >= 0 {
			pass.Reportf(handler.steps[read].at, "%s calls %s before auth.Authorize", handler.name, handler.steps[read].name)
		}
	})
}

// HandlersNoMultipleActions reports a handler that calls more than one action.
func HandlersNoMultipleActions() check.Rule {
	return handlerRule("handlers/no-multiple-actions", func(pass *check.Pass, handler handler) {
		var actions []step
		var names []string
		for _, s := range handler.steps {
			if s.action {
				actions = append(actions, s)
				names = append(names, s.name)
			}
		}
		if len(actions) > 1 {
			pass.Reportf(actions[1].at, "%s calls %d actions (%s), want at most 1", handler.name, len(actions), strings.Join(names, ", "))
		}
	})
}

// HandlersNoSideEffects reports a handler that writes or dispatches itself.
func HandlersNoSideEffects() check.Rule {
	return check.Rule{
		Name:  "handlers/no-side-effects",
		Scope: []string{handlersPattern, routesPattern},
		Needs: changes,
		Check: func(pass *check.Pass) {
			rules.DenyUses(pass, changes, "%s should be called from an action, not from a handler")
		},
	}
}

// HandlersNoUnvalidatedInput reports a handler that reads input without
// validating it, or into a form without rules.
func HandlersNoUnvalidatedInput() check.Rule {
	return check.Rule{
		Name:  "handlers/no-unvalidated-input",
		Scope: []string{handlersPattern, routesPattern},
		Needs: slices.Concat(rawInputs, readerSymbols),
		Check: func(pass *check.Pass) {
			rules.DenyUses(pass, rawInputs, "should use r.Validate or r.Query instead of %s")
			pass.Calls(func(c check.Call) {
				reader, reads := readers[c.Symbol]
				if !reads || !reader.validates || reader.fields(c.Expr) {
					return
				}
				form := reader.filled(pass.TypesInfo, c.Ident, c.Expr)
				if form == nil || check.Method(valueType(form), "Rules") != nil {
					return
				}
				pass.Reportf(c.Ident.Pos(), "%s should have a Rules method", check.TypeString(valueType(form)))
			})
		},
	}
}

// HandlersNoMassAssignment reports a handler that fills a model from the
// request.
func HandlersNoMassAssignment() check.Rule {
	return check.Rule{
		Name:  "handlers/no-mass-assignment",
		Scope: []string{handlersPattern, routesPattern},
		Needs: readerSymbols,
		Check: func(pass *check.Pass) {
			pass.Calls(func(c check.Call) {
				reader, reads := readers[c.Symbol]
				if !reads {
					return
				}
				if model := modelIn(pass, reader.filled(pass.TypesInfo, c.Ident, c.Expr), map[*types.Named]bool{}); model != "" {
					pass.Reportf(c.Ident.Pos(), "%s fills the model %s from the request: validate into a form instead", c.Symbol, model)
				}
			})
		},
	}
}

// HandlersOnlyImportedByRoutes reports a package that imports a handler and is
// neither routes nor bootstrap.
func HandlersOnlyImportedByRoutes() check.Rule {
	return rules.OnlyImportedBy("handlers/only-imported-by-routes", []string{handlersPattern}, "routes",
		handlersPattern, routesPattern, bootstrapPattern)
}

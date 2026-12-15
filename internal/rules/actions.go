package rules

import (
	"go/types"
	"slices"

	"go.peakoss.com/tenken/internal/check"
)

var vagueVerbs = []string{"Do", "Execute", "Handle", "Invoke", "Manage", "Perform", "Process", "Run"}

// ActionsOnlyFunctions reports a method that does the work of an action.
func ActionsOnlyFunctions() check.Rule {
	return check.Rule{
		Name:  "actions/only-functions",
		Scope: []string{actionsPattern},
		Check: func(pass *check.Pass) {
			for _, declaration := range check.Functions(pass.Files) {
				object, ok := pass.TypesInfo.Defs[declaration.Name].(*types.Func)
				if ok && declaration.Recv != nil && doesAction(object) {
					receiver := "its type"
					if named := check.NamedType(object.Signature().Recv().Type()); named != nil {
						receiver = named.Obj().Name()
					}
					pass.Reportf(declaration.Name.Pos(), "method %s.%s should be a function", receiver, object.Name())
				}
			}
		},
	}
}

// ActionsNoSubpackages reports a package below actions.
func ActionsNoSubpackages() check.Rule {
	return NoSubpackages("actions/no-subpackages", []string{"./" + actionsDirectory})
}

// doesAction reports whether a method does the work of an action: it takes
// a context or a request first, or is named like Handle or Run.
func doesAction(method *types.Func) bool {
	if slices.Contains(vagueVerbs, method.Name()) {
		return true
	}
	params := method.Signature().Params()
	if params.Len() == 0 {
		return false
	}
	first := params.At(0).Type()

	return check.IsContext(first) || check.IsPointerTo(first, webPath, "Request")
}

// ActionsNoMissingContext reports an action that does not take a context
// first.
func ActionsNoMissingContext() check.Rule {
	return check.Rule{
		Name:  "actions/no-missing-context",
		Scope: []string{actionsPattern},
		Check: func(pass *check.Pass) {
			for _, function := range check.ExportedFunctions(pass.Pkg) {
				if params := function.Signature().Params(); params.Len() == 0 || !check.IsContext(params.At(0).Type()) {
					pass.Reportf(function.Pos(), "action %s should take a context.Context as its first parameter", function.Name())
				}
			}
		},
	}
}

// ActionsNoMissingError reports an action that does not return an error last.
func ActionsNoMissingError() check.Rule {
	return check.Rule{
		Name:  "actions/no-missing-error",
		Scope: []string{actionsPattern},
		Check: func(pass *check.Pass) {
			for _, function := range check.ExportedFunctions(pass.Pkg) {
				if results := function.Signature().Results(); results.Len() == 0 || !check.IsError(results.At(results.Len()-1).Type()) {
					pass.Reportf(function.Pos(), "action %s should return an error as its last result", function.Name())
				}
			}
		},
	}
}

// ActionsNoHTTP reports an action that imports an HTTP package.
func ActionsNoHTTP() check.Rule {
	return noHTTP(actionsDirectory)
}

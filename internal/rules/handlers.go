package rules

import (
	"slices"
	"strings"

	"go.peakoss.com/tenken/internal/check"
)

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

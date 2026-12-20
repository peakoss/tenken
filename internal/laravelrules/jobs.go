package laravelrules

import (
	"go/ast"
	"go/types"

	"go.peakoss.com/tenken/internal/check"
)

// JobsNoUnregisteredJobs reports a job that jobs.All does not list.
func JobsNoUnregisteredJobs() check.Rule {
	return noUnregistered("jobs/no-unregistered-jobs", "./jobs", "job", func(pass *check.Pass) []types.Object {
		return check.TypesWhere(pass.Pkg, func(named *types.Named) bool {
			handle := check.Method(named, "Handle")
			return handle != nil && check.TakesContext(handle, 1) && check.ReturnsError(handle)
		})
	})
}

// JobsNoHTTP reports a job that imports an HTTP package.
func JobsNoHTTP() check.Rule {
	return noHTTP("jobs")
}

// ListenersNoUnregisteredListeners reports a listener that listeners.All does
// not list.
func ListenersNoUnregisteredListeners() check.Rule {
	return noUnregistered("listeners/no-unregistered-listeners", "./listeners", "listener", func(pass *check.Pass) []types.Object {
		var listeners []types.Object
		for _, function := range check.ExportedFunctions(pass.Pkg) {
			if check.TakesContext(function, 2) && check.ReturnsError(function) {
				listeners = append(listeners, function)
			}
		}

		return listeners
	})
}

// ListenersNoHTTP reports a listener that imports an HTTP package.
func ListenersNoHTTP() check.Rule {
	return noHTTP("listeners")
}

// CommandsNoUnregisteredCommands reports a command that commands.All does not
// list.
func CommandsNoUnregisteredCommands() check.Rule {
	return noUnregistered("commands/no-unregistered-commands", "./commands", "command", func(pass *check.Pass) []types.Object {
		return check.TypesWhere(pass.Pkg, func(named *types.Named) bool {
			run := check.Method(named, "Run")
			return check.Method(named, "Name") != nil && check.Method(named, "Description") != nil &&
				run != nil && check.TakesContext(run, 2) && check.ReturnsError(run)
		})
	})
}

// CommandsNoHTTP reports a command that imports an HTTP package.
func CommandsNoHTTP() check.Rule {
	return noHTTP("commands")
}

// noUnregistered returns a rule that the All list of a package lists
// everything of a kind that the package declares.
func noUnregistered(name, directory, kind string, declared func(pass *check.Pass) []types.Object) check.Rule {
	return check.Rule{
		Name:  name,
		Scope: []string{directory},
		Check: func(pass *check.Pass) {
			objects := declared(pass)
			if len(objects) == 0 {
				return
			}

			list, _ := check.AllLiteral(pass.Files)
			if list == nil {
				pass.Reportf(objects[0].Pos(), "%s.All should be a list literal that lists every %s", pass.Pkg.Name(), kind)
				return
			}

			listed := map[types.Object]bool{}
			check.References(pass.TypesInfo, list, func(_ *ast.Ident, object types.Object, _ []ast.Node) {
				listed[object] = true
			})

			for _, object := range objects {
				if !listed[object] {
					pass.Reportf(object.Pos(), "%s %s is not listed in %s.All", kind, object.Name(), pass.Pkg.Name())
				}
			}
		},
	}
}

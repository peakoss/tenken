// Package rules holds every rule of Tenken. A rule is a function that returns
// a [check.Rule], named after the part of the application it is about and
// what it bans, such as MigrationsNoMalformedNames for
// migrations/no-malformed-names.
package rules

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"go.peakoss.com/tenken/internal/check"
)

// The custom rules, which the rules about the parts of an application are built
// from.

// NoImportsOf returns a rule that the packages import none of the denied
// packages.
func NoImportsOf(name string, patterns []string, denied ...string) check.Rule {
	return check.Rule{Name: name, Scope: patterns, Check: func(pass *check.Pass) {
		for _, spec := range imports(pass) {
			imported := check.ImportPath(spec)
			if slices.ContainsFunc(denied, func(pattern string) bool { return pass.Imports(pattern, imported) }) {
				pass.Reportf(spec.Pos(), "%s should not import %s", pass.Name(), imported)
			}
		}
	}}
}

// OnlyImports returns a rule that the packages import the standard library
// and the allowed packages alone.
func OnlyImports(name string, patterns []string, allowed ...string) check.Rule {
	return check.Rule{Name: name, Scope: patterns, Check: func(pass *check.Pass) {
		for _, spec := range imports(pass) {
			imported := check.ImportPath(spec)
			first, _, _ := strings.Cut(imported, "/")
			standard := !strings.Contains(first, ".") && !pass.Inside(imported)
			if !standard && !slices.ContainsFunc(allowed, func(pattern string) bool { return pass.Imports(pattern, imported) }) {
				pass.Reportf(spec.Pos(), "%s should not import %s (it may import %s)", pass.Name(), imported, strings.Join(allowed, ", "))
			}
		}
	}}
}

// OnlyImportedBy returns a rule that only the importers import the packages.
// who names the importers in what the rule reports.
func OnlyImportedBy(name string, patterns []string, who string, importers ...string) check.Rule {
	return check.Rule{Name: name, Scope: patterns, Whole: func(run *check.Run) {
		for _, pass := range run.Passes(check.Everything) {
			if pass.In(importers...) {
				continue
			}

			for _, spec := range imports(pass) {
				imported := check.ImportPath(spec)
				if imported == pass.Pkg.Path() || !slices.ContainsFunc(patterns, func(target string) bool { return pass.Imports(target, imported) }) {
					continue
				}

				message := fmt.Sprintf("%s should not import %s", pass.Name(), imported)
				if who != "" {
					message += " (only " + who + " may)"
				}
				pass.Reportf(spec.Pos(), "%s", message)
			}
		}
	}}
}

// NoUsesOf returns a rule that no package uses the named functions, methods,
// variables or types. format reports a use, with %s for what it uses.
func NoUsesOf(name, format string, names ...string) check.Rule {
	denied := symbols(names)

	return check.Rule{Name: name, Needs: denied, Check: func(pass *check.Pass) {
		denyUses(pass, denied, format)
	}}
}

// NoCallsTo returns a rule that no package calls the named functions and
// methods. A name that is not a function fails the rule.
func NoCallsTo(name string, names ...string) check.Rule {
	denied := symbols(names)
	isFunction := func(run *check.Run, s check.Symbol) bool {
		switch run.App().Object(s).(type) {
		case nil, *types.Func, *types.Builtin:
			return true
		}

		return false
	}

	return check.Rule{
		Name:  name,
		Needs: denied,
		Whole: func(run *check.Run) {
			for _, s := range denied {
				if !isFunction(run, s) {
					run.Reportf(token.NoPos, "%s is not a function: deny it with NoUsesOf", s)
				}
			}
		},
		Check: func(pass *check.Pass) {
			functions := slices.DeleteFunc(slices.Clone(denied), func(s check.Symbol) bool { return !isFunction(pass.Run(), s) })
			denyUses(pass, functions, "%s should not be called")
		},
	}
}

func symbols(names []string) []check.Symbol {
	parsed := make([]check.Symbol, len(names))
	for i, text := range names {
		parsed[i] = check.ParseSymbol(text)
	}

	return parsed
}

func denyUses(pass *check.Pass, denied []check.Symbol, format string) {
	for _, file := range pass.Files {
		for _, use := range check.Uses(pass.TypesInfo, file) {
			if slices.Contains(denied, use.Symbol) {
				pass.Reportf(use.Ident.Pos(), format, use.Symbol)
			}
		}
	}
}

// dependents are the parts of an application that use the models and the
// events, which import none of them.
var dependents = []string{"actions", "bootstrap", "commands", "database", "handlers", "jobs", "listeners", "policies", "routes", "services"}

// layer returns the patterns of the directories and the HTTP packages of the
// framework, which a package below them imports none of.
func layer(directories ...string) []string {
	patterns := slices.Clone(frameworkHTTP)
	for _, directory := range directories {
		patterns = append(patterns, "./"+directory+"/...")
	}

	return patterns
}

func noHTTP(part string) check.Rule {
	return NoImportsOf(part+"/no-http", []string{"./" + part + "/..."}, layer("bootstrap", "handlers", "routes")...)
}

func imports(pass *check.Pass) []*ast.ImportSpec {
	var specs []*ast.ImportSpec
	for _, file := range pass.Files {
		specs = append(specs, file.Imports...)
	}

	return specs
}

// NoInit returns a rule that no package declares an init function.
func NoInit(name string, patterns []string) check.Rule {
	return check.Rule{Name: name, Scope: patterns, Check: func(pass *check.Pass) {
		for _, function := range check.Functions(pass.Files) {
			if function.Recv == nil && function.Name.Name == "init" {
				pass.Reportf(function.Name.Pos(), "func init should not be declared: register what it sets up in bootstrap")
			}
		}
	}}
}

// NoSubpackages returns a rule that the directories of the patterns have no
// packages below them.
func NoSubpackages(name string, patterns []string) check.Rule {
	parents := make([]string, len(patterns))
	scope := make([]string, len(patterns))
	for i, pattern := range patterns {
		parents[i] = strings.TrimSuffix(pattern, "/...")
		scope[i] = parents[i] + "/..."
	}

	return check.Rule{Name: name, Scope: scope, Check: func(pass *check.Pass) {
		if pass.In(parents...) || len(pass.Files) == 0 {
			return
		}

		for _, parent := range parents {
			if pass.In(parent + "/...") {
				pass.Reportf(pass.Files[0].Name.Pos(), "package %s should not be nested under %s",
					pass.Pkg.Name(), check.PatternName([]string{parent}))

				return
			}
		}
	}}
}

package check

import (
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

// A dependency is a package that a rule looks for symbols in: loaded, not
// required by the application, in which case the rule has nothing to find,
// or with the problem that kept it from loading.
type dependency struct {
	pkg         *types.Package
	unavailable bool
	problem     string
}

// Resolve loads the packages that the rules need and the application does
// not import itself, all in one call of the go command.
func (a *App) Resolve(rules ...Rule) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.resolve(rules)
}

func (a *App) resolve(rules []Rule) {
	missing := a.unresolved(rules)
	if len(missing) == 0 {
		return
	}

	found, err := packages.Load(&packages.Config{Mode: packages.NeedName | packages.NeedTypes, Dir: a.root}, missing...)
	for _, wanted := range missing {
		a.dependencies[wanted] = dependency{problem: "was not found by the go command"}
		if err != nil {
			problem, _, _ := strings.Cut(err.Error(), "\n")
			a.dependencies[wanted] = dependency{problem: problem}
		}
	}
	for _, pkg := range found {
		if loaded, ok := a.dependencyOf(pkg); ok {
			a.dependencies[pkg.PkgPath] = loaded
		}
	}
}

// unresolved returns the packages that the rules need and that are not
// resolved yet. A package that the application imports is resolved on the
// way.
func (a *App) unresolved(rules []Rule) []string {
	var missing []string
	for i := range rules {
		for _, needed := range rules[i].Needs {
			wanted := needed.Pkg
			if _, ok := a.dependencies[wanted]; ok || wanted == "" || slices.Contains(missing, wanted) {
				continue
			}
			if pkg, ok := a.imported[wanted]; ok {
				a.dependencies[wanted] = dependency{pkg: pkg}

				continue
			}
			missing = append(missing, wanted)
		}
	}

	return missing
}

// dependencyOf describes a package that the go command loaded, and whether
// there is anything to describe.
func (a *App) dependencyOf(pkg *packages.Package) (dependency, bool) {
	switch {
	case len(pkg.Errors) == 0 && pkg.Types != nil:
		return dependency{pkg: pkg.Types}, true
	case len(pkg.Errors) == 0:
		return dependency{}, false
	case !strings.Contains(pkg.Errors[0].Msg, "no required module provides package"):
		problem, _, _ := strings.Cut(pkg.Errors[0].Msg, " (")
		problem, _, _ = strings.Cut(problem, "\n")

		return dependency{problem: strings.TrimPrefix(strings.TrimSpace(problem), "package "+pkg.PkgPath+" ")}, true
	}

	found := ""
	for _, module := range a.modules {
		if Within(pkg.PkgPath, module) && len(module) > len(found) {
			found = module
		}
	}
	if found == "" {
		return dependency{unavailable: true}, true
	}

	return dependency{problem: "is not in module " + found}, true
}

// undefined describes the symbols that do not exist in the version of their
// package that the application uses.
func (a *App) undefined(symbols []Symbol) []string {
	var problems []string
	for _, s := range symbols {
		if s.Pkg == "" {
			if types.Universe.Lookup(s.Name) == nil {
				problems = append(problems, "undefined: "+s.Name)
			}

			continue
		}

		switch loaded := a.dependencies[s.Pkg]; {
		case loaded.unavailable:
		case loaded.problem != "":
			problems = append(problems, "package "+s.Pkg+" "+loaded.problem)
		case lookup(loaded.pkg, s.Name) == nil:
			problems = append(problems, "undefined: "+s.Pkg+"."+s.Name)
		}
	}

	return problems
}

// Object returns what a symbol names in the version of its package that the
// application uses, or nil when it names nothing there. The package of the
// symbol is one that a rule needs, see [Rule.Needs].
func (a *App) Object(s Symbol) types.Object {
	if s.Pkg == "" {
		return types.Universe.Lookup(s.Name)
	}
	if loaded := a.dependencies[s.Pkg]; loaded.pkg != nil {
		return lookup(loaded.pkg, s.Name)
	}

	return nil
}

// lookup returns the object of a package with the name, a method or field
// written as Type.Name, or nil.
func lookup(pkg *types.Package, name string) types.Object {
	typeName, memberName, isMember := strings.Cut(name, ".")
	object := pkg.Scope().Lookup(typeName)
	if object == nil || !isMember {
		return object
	}
	if method := Method(object.Type(), memberName); method != nil {
		return method
	}
	if fields, ok := object.Type().Underlying().(*types.Struct); ok {
		for field := range fields.Fields() {
			if field.Name() == memberName {
				return field
			}
		}
	}

	return nil
}

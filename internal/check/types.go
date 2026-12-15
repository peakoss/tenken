package check

import (
	"go/types"
)

// NamedType returns the named type of t or of what t points to, as declared,
// or nil.
func NamedType(t types.Type) *types.Named {
	t = types.Unalias(t)
	if pointer, ok := t.(*types.Pointer); ok {
		t = types.Unalias(pointer.Elem())
	}
	if named, ok := t.(*types.Named); ok {
		return named.Origin()
	}

	return nil
}

// IsNamed reports whether t is the type name of the package pkg.
func IsNamed(t types.Type, pkg, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	object := named.Origin().Obj()

	return object.Pkg() != nil && object.Pkg().Path() == pkg && object.Name() == name
}

// IsPointerTo reports whether t is a pointer to the type name of the package
// pkg.
func IsPointerTo(t types.Type, pkg, name string) bool {
	pointer, ok := types.Unalias(t).(*types.Pointer)

	return ok && IsNamed(pointer.Elem(), pkg, name)
}

func IsContext(t types.Type) bool {
	return IsNamed(t, "context", "Context")
}

func IsError(t types.Type) bool {
	return types.Identical(t, types.Universe.Lookup("error").Type())
}

// Method returns the method of t or of a pointer to it, or nil.
func Method(t types.Type, name string) *types.Func {
	if _, pointer := types.Unalias(t).(*types.Pointer); !pointer && !types.IsInterface(t) {
		t = types.NewPointer(t)
	}
	object, _, _ := types.LookupFieldOrMethod(t, true, nil, name)
	function, _ := object.(*types.Func)

	return function
}

// TakesContext reports whether a function has the number of parameters and
// takes a context.Context first.
func TakesContext(function *types.Func, parameters int) bool {
	params := function.Signature().Params()

	return params.Len() == parameters && IsContext(params.At(0).Type())
}

// ReturnsError reports whether a function returns an error alone.
func ReturnsError(function *types.Func) bool {
	results := function.Signature().Results()

	return results.Len() == 1 && IsError(results.At(0).Type())
}

func ExportedFunctions(pkg *types.Package) []*types.Func {
	var functions []*types.Func
	scope := pkg.Scope()
	for _, name := range scope.Names() {
		if function, ok := scope.Lookup(name).(*types.Func); ok && function.Exported() {
			functions = append(functions, function)
		}
	}

	return functions
}

// TypesWhere returns the named types of a package, interfaces and aliases
// aside, that keep returns true for.
func TypesWhere(pkg *types.Package, keep func(named *types.Named) bool) []types.Object {
	var objects []types.Object
	scope := pkg.Scope()
	for _, name := range scope.Names() {
		object, ok := scope.Lookup(name).(*types.TypeName)
		if !ok || object.IsAlias() {
			continue
		}
		if named, ok := object.Type().(*types.Named); ok && !types.IsInterface(named) && keep(named) {
			objects = append(objects, object)
		}
	}

	return objects
}

// TypeString writes t with the names of its packages, as in models.Post.
func TypeString(t types.Type) string {
	return types.TypeString(t, (*types.Package).Name)
}

package check

import (
	"cmp"
	"go/types"
	"path"
	"slices"
	"strings"
	"sync"
	"unicode"
)

// A Symbol is a function, type, variable or method of a package, such as
// {"net/http", "Request.FormValue"}. A builtin, such as panic or uint, has no
// package.
type Symbol struct {
	Pkg  string
	Name string
}

// Symbols lists the names of each package as symbols, sorted.
func Symbols(byPackage map[string][]string) []Symbol {
	var list []Symbol
	for pkg, names := range byPackage {
		for _, name := range names {
			list = append(list, Symbol{Pkg: pkg, Name: name})
		}
	}
	slices.SortFunc(list, Symbol.Compare)

	return list
}

// ParseSymbol parses a symbol written as its import path and name, such as
// "time.Now" or "net/http.Request.FormValue", or as a builtin, "panic".
func ParseSymbol(text string) Symbol {
	last := text[strings.LastIndex(text, "/")+1:]
	offset := len(text) - len(last)

	for i := range len(last) - 1 {
		if last[i] == '.' && unicode.IsUpper(rune(last[i+1])) {
			return Symbol{Pkg: text[:offset+i], Name: text[offset+i+1:]}
		}
	}
	if dot := strings.Index(last, "."); dot >= 0 {
		return Symbol{Pkg: text[:offset+dot], Name: text[offset+dot+1:]}
	}

	return Symbol{Name: text}
}

// SymbolOf returns the symbol of an object declared in the scope of a
// package, a method, a builtin function or a builtin type, and false for
// anything else.
func SymbolOf(object types.Object) (Symbol, bool) {
	switch object := object.(type) {
	case *types.Builtin:
		return Symbol{Name: object.Name()}, true
	case *types.Func:
		object = object.Origin()
		if object.Pkg() == nil {
			return Symbol{}, false
		}
		receiver := object.Signature().Recv()
		if receiver == nil {
			return Symbol{Pkg: object.Pkg().Path(), Name: object.Name()}, true
		}
		if named := NamedType(receiver.Type()); named != nil {
			return Symbol{Pkg: object.Pkg().Path(), Name: named.Obj().Name() + "." + object.Name()}, true
		}
	case *types.Var, *types.TypeName, *types.Const:
		if field, ok := object.(*types.Var); ok && field.IsField() {
			if owner := fieldOwner(field.Origin()); owner != nil {
				return Symbol{Pkg: owner.Pkg().Path(), Name: owner.Name() + "." + field.Name()}, true
			}

			return Symbol{}, false
		}
		switch {
		case object.Pkg() == nil:
			if types.Universe.Lookup(object.Name()) == object {
				return Symbol{Name: object.Name()}, true
			}
		case object.Parent() == object.Pkg().Scope():
			return Symbol{Pkg: object.Pkg().Path(), Name: object.Name()}, true
		}
	}

	return Symbol{}, false
}

// String writes the symbol after the last element of its package, as in
// http.Request.FormValue.
func (s Symbol) String() string {
	if s.Pkg == "" {
		return s.Name
	}

	return path.Base(s.Pkg) + "." + s.Name
}

// Compare orders symbols by package, then by name.
func (s Symbol) Compare(other Symbol) int {
	return cmp.Or(cmp.Compare(s.Pkg, other.Pkg), cmp.Compare(s.Name, other.Name))
}

var owners sync.Map

// fieldOwner returns the type of its package that declares the field.
func fieldOwner(field *types.Var) *types.TypeName {
	if owner, ok := owners.Load(field); ok {
		typeName, _ := owner.(*types.TypeName)

		return typeName
	}
	if field.Pkg() == nil {
		return nil
	}

	var owner *types.TypeName
	scope := field.Pkg().Scope()
	for _, name := range scope.Names() {
		typeName, ok := scope.Lookup(name).(*types.TypeName)
		if !ok {
			continue
		}
		if fields, ok := typeName.Type().Underlying().(*types.Struct); ok {
			for declared := range fields.Fields() {
				if declared == field {
					owner = typeName
				}
			}
		}
	}
	owners.Store(field, owner)

	return owner
}

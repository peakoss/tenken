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

// Method returns the method of t or of a pointer to it, or nil.
func Method(t types.Type, name string) *types.Func {
	if _, pointer := types.Unalias(t).(*types.Pointer); !pointer && !types.IsInterface(t) {
		t = types.NewPointer(t)
	}
	object, _, _ := types.LookupFieldOrMethod(t, true, nil, name)
	function, _ := object.(*types.Func)

	return function
}

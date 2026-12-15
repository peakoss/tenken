package check

import (
	"go/ast"
	"go/types"
	"slices"
)

// A Call is a call of a function or a method, with the path of nodes from
// its file down to the identifier of the function.
type Call struct {
	Expr     *ast.CallExpr
	Function *types.Func
	Symbol   Symbol
	Ident    *ast.Ident
	Stack    []ast.Node
	Info     *types.Info
}

// Argument returns the argument of the first parameter with one of the
// names, and nil when there is none.
func (c Call) Argument(names ...string) ast.Expr {
	parameters := c.Function.Signature().Params()
	for i := range min(parameters.Len(), len(c.Expr.Args)) {
		if slices.Contains(names, parameters.At(i).Name()) {
			return c.Expr.Args[i]
		}
	}

	return nil
}

// String returns the argument of the first parameter with one of the names
// when it is a constant string.
func (c Call) String(names ...string) (String, bool) {
	argument := c.Argument(names...)
	if argument == nil {
		return String{}, false
	}
	value, ok := StringConstant(c.Info, argument)

	return String{Value: value, At: argument.Pos()}, ok
}

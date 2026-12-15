package check

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"
)

func ImportPath(spec *ast.ImportSpec) string {
	return strings.Trim(spec.Path.Value, "\"`")
}

// References visits every identifier under root that refers to an object,
// with the path of nodes from root down to it.
func References(info *types.Info, root ast.Node, visit func(ident *ast.Ident, object types.Object, stack []ast.Node)) {
	var stack []ast.Node
	ast.Inspect(root, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, node)

		if ident, ok := node.(*ast.Ident); ok {
			if object := info.Uses[ident]; object != nil {
				visit(ident, object, stack)
			}
		}

		return true
	})
}

// A Use is an identifier that refers to a symbol.
type Use struct {
	Ident  *ast.Ident
	Symbol Symbol
}

func Uses(info *types.Info, file *ast.File) []Use {
	var found []Use
	References(info, file, func(ident *ast.Ident, object types.Object, _ []ast.Node) {
		if s, ok := SymbolOf(object); ok {
			found = append(found, Use{Ident: ident, Symbol: s})
		}
	})

	return found
}

func RefersTo(info *types.Info, ident *ast.Ident, wanted Symbol) bool {
	s, ok := SymbolOf(info.Uses[ident])

	return ok && s == wanted
}

// CalledAt returns the call whose function is the identifier at the end of
// stack, as in f(), pkg.F(), x.M() or F[T](), and nil for any other use.
func CalledAt(stack []ast.Node) *ast.CallExpr {
	child := stack[len(stack)-1]
	for i := len(stack) - 2; i >= 0; i-- {
		switch parent := stack[i].(type) {
		case *ast.SelectorExpr:
			if parent.Sel != child {
				return nil
			}
		case *ast.IndexExpr:
			if parent.X != child {
				return nil
			}
		case *ast.IndexListExpr:
			if parent.X != child {
				return nil
			}
		case *ast.ParenExpr:
		case *ast.CallExpr:
			if parent.Fun == child {
				return parent
			}

			return nil
		default:
			return nil
		}
		child = stack[i]
	}

	return nil
}

// Conditional reports whether the node at the end of stack runs only some of
// the time: in a block of an if, switch, select or loop, in a deferred or
// spawned call, or on the right of && and ||.
func Conditional(stack []ast.Node) bool {
	for i := 1; i < len(stack); i++ {
		switch node := stack[i].(type) {
		case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause, *ast.DeferStmt, *ast.GoStmt:
			return true
		case *ast.BinaryExpr:
			if (node.Op == token.LAND || node.Op == token.LOR) && i+1 < len(stack) && stack[i+1] == node.Y {
				return true
			}
		}
	}

	return false
}

// Discarded reports whether nothing reads the results of call.
func Discarded(stack []ast.Node, call *ast.CallExpr) bool {
	at := slices.Index(stack, ast.Node(call))
	if at < 1 {
		return false
	}

	switch parent := stack[at-1].(type) {
	case *ast.ExprStmt, *ast.DeferStmt, *ast.GoStmt:
		return true
	case *ast.AssignStmt:
		return !slices.ContainsFunc(parent.Lhs, func(target ast.Expr) bool {
			ident, ok := target.(*ast.Ident)
			return !ok || ident.Name != "_"
		})
	}

	return false
}

// InLoop reports whether the node at the end of stack is in a loop.
func InLoop(stack []ast.Node) bool {
	return slices.ContainsFunc(stack, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			return true
		}

		return false
	})
}

// StringConstant returns the value of an expression that is a constant
// string.
func StringConstant(info *types.Info, expression ast.Expr) (string, bool) {
	value := info.Types[expression].Value
	if value == nil || value.Kind() != constant.String {
		return "", false
	}

	return constant.StringVal(value), true
}

// A String is a constant string and where it is written.
type String struct {
	Value string
	At    token.Pos
}

// Strings returns every constant string under root, imports aside.
func Strings(info *types.Info, root ast.Node) []String {
	var found []String
	ast.Inspect(root, func(node ast.Node) bool {
		if _, isImport := node.(*ast.ImportSpec); isImport {
			return false
		}
		expression, ok := node.(ast.Expr)
		if !ok {
			return true
		}
		value, ok := StringConstant(info, expression)
		if ok {
			found = append(found, String{Value: value, At: expression.Pos()})
		}

		return !ok
	})

	return found
}

// ReturnedString returns the constant string of a function whose body is one
// return statement, as in func (Post) TableName() string { return "posts" }.
func ReturnedString(info *types.Info, function *ast.FuncDecl) (String, bool) {
	if function.Body == nil || len(function.Body.List) != 1 {
		return String{}, false
	}
	ret, ok := function.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return String{}, false
	}
	value, ok := StringConstant(info, ret.Results[0])

	return String{Value: value, At: ret.Results[0].Pos()}, ok
}

func Vars(file *ast.File) []*ast.ValueSpec {
	var specs []*ast.ValueSpec
	for _, decl := range file.Decls {
		if general, ok := decl.(*ast.GenDecl); ok && general.Tok == token.VAR {
			for _, spec := range general.Specs {
				if values, ok := spec.(*ast.ValueSpec); ok {
					specs = append(specs, values)
				}
			}
		}
	}

	return specs
}

// AllLiteral returns the list literal of the variable All, such as
// migrations.All, and the file that declares it. The literal is nil when All
// is not a literal or there is no All.
func AllLiteral(files []*ast.File) (*ast.CompositeLit, *ast.File) {
	for _, file := range files {
		for _, values := range Vars(file) {
			for i, declared := range values.Names {
				if declared.Name == "All" && i < len(values.Values) {
					literal, _ := ast.Unparen(values.Values[i]).(*ast.CompositeLit)

					return literal, file
				}
			}
		}
	}

	return nil, nil
}

func Functions(files []*ast.File) []*ast.FuncDecl {
	var declarations []*ast.FuncDecl
	for _, file := range files {
		for _, decl := range file.Decls {
			if declaration, ok := decl.(*ast.FuncDecl); ok {
				declarations = append(declarations, declaration)
			}
		}
	}

	return declarations
}

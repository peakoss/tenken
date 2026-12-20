package laravelrules

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"go.peakoss.com/tenken/internal/check"
	"go.peakoss.com/tenken/internal/rules"
)

// RoutesNoUnknownNames reports a route name that code links to and no route
// has.
func RoutesNoUnknownNames() check.Rule {
	return check.Rule{
		Name:  "routes/no-unknown-names",
		Scope: []string{routesPattern},
		Needs: slices.Concat(routeLinkers, []check.Symbol{routeName, routerName, routerGroup, routerResource, routerSingleton}),
		Whole: func(run *check.Run) {
			declared, ok := routeNames(run)
			if !ok {
				run.Skipf("a route's name isn't a constant, so the rule can't know every name")
				return
			}
			if len(declared) == 0 {
				return
			}

			for _, pass := range run.Passes(check.Everything) {
				pass.Calls(func(c check.Call) {
					if !slices.Contains(routeLinkers, c.Symbol) {
						return
					}
					if name, ok := c.String("name"); ok && !slices.Contains(declared, name.Value) {
						pass.Reportf(name.At, "no route is named %q", name.Value)
					}
				})
			}
		},
	}
}

// RoutesOnlyImportedByBootstrap reports a package that imports the routes and
// is not bootstrap.
func RoutesOnlyImportedByBootstrap() check.Rule {
	return rules.OnlyImportedBy("routes/only-imported-by-bootstrap", []string{routesPattern}, "bootstrap", routesPattern, bootstrapPattern)
}

// routeNames returns the names of the routes, and false when a name isn't a
// constant, so the rule can't know every name.
func routeNames(run *check.Run) ([]string, bool) {
	var names []string
	known := true

	for _, pass := range run.Passes(routesPattern, bootstrapPattern) {
		routers := routersOf(pass)
		pass.Calls(func(c check.Call) {
			selector, ok := c.Expr.Fun.(*ast.SelectorExpr)
			if !ok || len(c.Expr.Args) == 0 {
				return
			}

			var declared []string
			switch c.Symbol {
			case routeName:
				declared, ok = routers.named(c.Expr, selector)
			case routerResource, routerSingleton:
				declared, ok = routers.resource(c.Expr, selector)
			default:
				return
			}
			names = append(names, declared...)
			known = known && ok
		})
	}

	return names, known
}

// routers are the routers of a package: what every variable that holds one
// holds, and the router that Group calls every function with.
type routers struct {
	info *types.Info
	held map[types.Object]ast.Expr
}

func routersOf(pass *check.Pass) routers {
	r := routers{info: pass.TypesInfo, held: map[types.Object]ast.Expr{}}
	for _, file := range pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.AssignStmt:
				r.assigned(node)
			case *ast.CallExpr:
				r.grouped(node)
			}

			return true
		})
	}

	return r
}

func (r routers) assigned(assignment *ast.AssignStmt) {
	if len(assignment.Lhs) != len(assignment.Rhs) {
		return
	}

	for i, target := range assignment.Lhs {
		if ident, ok := target.(*ast.Ident); ok && r.info.ObjectOf(ident) != nil {
			r.held[r.info.ObjectOf(ident)] = assignment.Rhs[i]
		}
	}
}

func (r routers) grouped(call *ast.CallExpr) {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || len(call.Args) != 1 || !check.RefersTo(r.info, selector.Sel, routerGroup) {
		return
	}

	group, ok := call.Args[0].(*ast.FuncLit)
	if ok && len(group.Type.Params.List) == 1 && len(group.Type.Params.List[0].Names) == 1 {
		r.held[r.info.Defs[group.Type.Params.List[0].Names[0]]] = selector.X
	}
}

// maxGroupDepth is how deep prefix follows routers into one another before it
// gives up on a router that holds itself.
const maxGroupDepth = 32

// prefix returns the prefix that the groups around a router give the names
// of its routes, and false when one isn't a constant.
func (r routers) prefix(router ast.Expr, depth int) (string, bool) {
	if depth > maxGroupDepth {
		return "", false
	}

	switch router := ast.Unparen(router).(type) {
	case *ast.Ident:
		if held, ok := r.held[r.info.ObjectOf(router)]; ok {
			return r.prefix(held, depth+1)
		}

		return "", true
	case *ast.CallExpr:
		selector, ok := router.Fun.(*ast.SelectorExpr)
		if !ok {
			return "", false
		}
		before, ok := r.prefix(selector.X, depth+1)
		if !ok || !check.RefersTo(r.info, selector.Sel, routerName) {
			return before, ok
		}
		if len(router.Args) != 1 {
			return "", false
		}
		name, ok := check.StringConstant(r.info, router.Args[0])

		return before + name, ok
	}

	return "", false
}

// named returns the name that Name gives the route it is called on.
func (r routers) named(call *ast.CallExpr, selector *ast.SelectorExpr) ([]string, bool) {
	registered, ok := ast.Unparen(selector.X).(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	registration, ok := registered.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil, false
	}

	before, ok := r.prefix(registration.X, 0)
	name, constant := check.StringConstant(r.info, call.Args[0])
	if !ok || !constant {
		return nil, false
	}

	return []string{before + name}, true
}

// resource returns the names of the routes that Resource or Singleton
// declare, one for every handler of the literal it is given.
func (r routers) resource(call *ast.CallExpr, selector *ast.SelectorExpr) ([]string, bool) {
	before, ok := r.prefix(selector.X, 0)
	name, constant := check.StringConstant(r.info, call.Args[0])
	handlers, isLiteral := ast.Unparen(call.Args[len(call.Args)-1]).(*ast.CompositeLit)
	if !ok || !constant || !isLiteral {
		return nil, false
	}

	var names []string
	for _, element := range handlers.Elts {
		if pair, ok := element.(*ast.KeyValueExpr); ok {
			if key, ok := pair.Key.(*ast.Ident); ok && key.Name != "Parameter" {
				names = append(names, before+name+"."+strings.ToLower(key.Name))
			}
		}
	}

	return names, true
}
